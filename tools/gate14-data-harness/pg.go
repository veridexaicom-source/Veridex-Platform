package main

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

const (
	mainCluster = "main"
	// CloudNativePG's own archive_timeout (VERIFIED in its v1.30.0 source
	// when the spec was fixed): the C1 window.
	archiveWindow = 300 * time.Second
	restoreWindow = 30 * time.Minute // CLAUDE.md RTO target, the C2 limit
	stepTimeout   = 3 * time.Minute
	pollB2        = 10 * time.Second
)

var walNameRE = regexp.MustCompile(`^[0-9A-F]{24}$`)
var walKeyRE = regexp.MustCompile(`^main/main/wals/[0-9A-F]{16}/[0-9A-F]{24}(\.gz)?$`)

type markerRow struct {
	ID        int64  `json:"id"`
	Marker    string `json:"marker"`
	CreatedAt string `json:"created_at"`
	WALFile   string `json:"walfile"`
	LSN       string `json:"lsn"`
}

type insertResult struct {
	TLS    tlsInfo   `json:"tls"`
	Server string    `json:"server_version"`
	Row    markerRow `json:"row"`
}

type pointResult struct {
	TLS            tlsInfo   `json:"tls"`
	T              string    `json:"t"`
	SourceCountAtT int64     `json:"source_count_at_t"`
	B              markerRow `json:"b"`
}

type fingerprint struct {
	TableExists bool   `json:"table_exists"`
	Count       int64  `json:"count"`
	MD5         string `json:"md5"`
}

type restoreVerify struct {
	TLS         tlsInfo     `json:"tls"`
	InRecovery  bool        `json:"in_recovery"`
	APresent    bool        `json:"a_present"`
	BPresent    bool        `json:"b_present"`
	Fingerprint fingerprint `json:"fingerprint"`
}

// clusterState is what the checks read from a CloudNativePG Cluster.
type clusterState struct {
	Instances, Ready int64
	Primary          string
	Phase            string
	Conditions       map[string]string
	Image            string
	Created          time.Time
}

func (h *harness) readCluster(ctx context.Context, name string) (clusterState, error) {
	return h.readClusterIn(ctx, nsDatabase, name)
}

// readClusterIn is readCluster for a Cluster in namespace ns.
func (h *harness) readClusterIn(ctx context.Context, ns, name string) (clusterState, error) {
	u, err := h.k.dyn.Resource(gvrCluster).Namespace(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return clusterState{}, err
	}
	s := clusterState{Conditions: map[string]string{}, Created: u.GetCreationTimestamp().Time}
	s.Instances, _, _ = unstructured.NestedInt64(u.Object, "spec", "instances")
	s.Ready, _, _ = unstructured.NestedInt64(u.Object, "status", "readyInstances")
	s.Primary, _, _ = unstructured.NestedString(u.Object, "status", "currentPrimary")
	s.Phase, _, _ = unstructured.NestedString(u.Object, "status", "phase")
	s.Image, _, _ = unstructured.NestedString(u.Object, "spec", "imageName")
	conds, _, _ := unstructured.NestedSlice(u.Object, "status", "conditions")
	for _, c := range conds {
		m, _ := c.(map[string]any)
		t, _ := m["type"].(string)
		st, _ := m["status"].(string)
		s.Conditions[t] = st
	}
	return s, nil
}

// psql runs SQL on the primary as the postgres superuser over the local
// socket. It is used only for what the gate14 role cannot do:
// pg_switch_wal() and reading pg_stat_archiver.
func (h *harness) psql(ctx context.Context, r *report, pod string, sql ...string) ([]string, error) {
	return h.psqlDB(ctx, r, pod, "postgres", sql...)
}

// psqlDB is psql against database db.
func (h *harness) psqlDB(ctx context.Context, r *report, pod, db string, sql ...string) ([]string, error) {
	return h.psqlIn(ctx, r, nsDatabase, pod, db, sql...)
}

// psqlIn is psqlDB for a pod in namespace ns.
func (h *harness) psqlIn(ctx context.Context, r *report, ns, pod, db string, sql ...string) ([]string, error) {
	cmd := []string{"psql", "-X", "-A", "-t", "-v", "ON_ERROR_STOP=1", "-d", db}
	for _, s := range sql {
		cmd = append(cmd, "-c", s)
	}
	out, errOut, err := h.k.exec(ctx, ns, pod, "postgres", cmd)
	r.raw(fmt.Sprintf("exec %s/%s %s: %s", ns, pod, db, strings.Join(sql, "; ")), "stdout:\n"+out+"\nstderr:\n"+errOut)
	if err != nil {
		return nil, fmt.Errorf("exec psql on %s: %w", pod, err)
	}
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return lines, nil
}

type archiver struct {
	LastArchived string
	FailedCount  int64
}

// switchWAL calls pg_switch_wal() on the primary and returns
// pg_stat_archiver.failed_count read in the same session (F0).
func (h *harness) switchWAL(ctx context.Context, r *report, ns, primary string) (time.Time, int64, error) {
	at := h.now()
	lines, err := h.psqlIn(ctx, r, ns, primary, "postgres", "SELECT pg_switch_wal()", "SELECT failed_count FROM pg_stat_archiver")
	if err != nil {
		return at, 0, err
	}
	if len(lines) != 2 {
		return at, 0, fmt.Errorf("pg_switch_wal: unexpected output %q", lines)
	}
	f0, err := strconv.ParseInt(lines[1], 10, 64)
	return at, f0, err
}

func (h *harness) readArchiver(ctx context.Context, r *report, ns, primary string) (archiver, error) {
	lines, err := h.psqlIn(ctx, r, ns, primary, "postgres", "SELECT coalesce(last_archived_wal, '') || '|' || failed_count FROM pg_stat_archiver")
	if err != nil {
		return archiver{}, err
	}
	if len(lines) != 1 {
		return archiver{}, fmt.Errorf("pg_stat_archiver: unexpected output %q", lines)
	}
	parts := strings.SplitN(lines[0], "|", 2)
	if len(parts) != 2 {
		return archiver{}, fmt.Errorf("pg_stat_archiver: unexpected output %q", lines[0])
	}
	f, err := strconv.ParseInt(parts[1], 10, 64)
	return archiver{LastArchived: parts[0], FailedCount: f}, err
}

// segmentAtLeast compares WAL segment names; history and partial suffixes
// are ignored. Same-timeline names order lexically.
func segmentAtLeast(last, w string) bool {
	if len(last) < 24 {
		return false
	}
	return last[:24] >= w
}

// waitArchived polls the bucket with the restore key until segment w is
// there with a non-zero size, or the window from `since` closes.
func (h *harness) waitArchived(ctx context.Context, r *report, walBase, w string, since time.Time) (object, time.Duration, bool) {
	prefix := walKeyPrefixIn(walBase, w)
	for {
		objs, err := h.b2.List(ctx, prefix)
		if err != nil {
			r.logf("B2 list %s: %v", prefix, err)
		}
		for _, o := range objs {
			if o.Size > 0 {
				el := h.now().Sub(since)
				r.logf("B2 (restore key): %s size %d, %s after the switch", o.Key, o.Size, el.Round(time.Millisecond))
				return o, el, true
			}
			r.logf("B2 (restore key): %s has size %d", o.Key, o.Size)
		}
		if h.now().Sub(since) >= archiveWindow {
			return object{}, h.now().Sub(since), false
		}
		if err := h.sleep(ctx, pollB2); err != nil {
			return object{}, h.now().Sub(since), false
		}
	}
}

func decode[T any](raw json.RawMessage) (T, error) {
	var v T
	err := json.Unmarshal(raw, &v)
	return v, err
}

// mainPreconditions: Cluster main Ready with 3 ready instances and
// ContinuousArchiving True; the B2 layout is what walKeyPrefix assumes.
func (h *harness) mainPreconditions(ctx context.Context, r *report) (clusterState, bool) {
	return h.clusterPreconditions(ctx, r, mainCluster, b2WALPrefix, walKeyRE)
}

// clusterPreconditions is mainPreconditions for any 3-instance Cluster
// whose WAL is archived under walBase in the layout keyRE matches.
func (h *harness) clusterPreconditions(ctx context.Context, r *report, cluster, walBase string, keyRE *regexp.Regexp) (clusterState, bool) {
	return h.clusterPreconditionsIn(ctx, r, nsDatabase, cluster, walBase, keyRE)
}

// clusterPreconditionsIn is clusterPreconditions for a Cluster in ns.
func (h *harness) clusterPreconditionsIn(ctx context.Context, r *report, ns, cluster, walBase string, keyRE *regexp.Regexp) (clusterState, bool) {
	st, err := h.readClusterIn(ctx, ns, cluster)
	if err != nil {
		r.block("read Cluster %s: %v", cluster, err)
		return st, false
	}
	r.logf("Cluster %s: instances=%d ready=%d primary=%s phase=%q conditions=%v", cluster, st.Instances, st.Ready, st.Primary, st.Phase, st.Conditions)
	if st.Ready != 3 || st.Conditions["Ready"] != "True" {
		r.block("precondition: Cluster %s is not Ready with 3 ready instances", cluster)
		return st, false
	}
	if st.Conditions["ContinuousArchiving"] != "True" {
		r.block("precondition: ContinuousArchiving is not True")
		return st, false
	}
	if h.b2 == nil {
		r.block("precondition: the read-only restore key is not in the harness environment (%s, %s)", envB2KeyID, envB2KeyBody)
		return st, false
	}
	objs, err := h.b2.List(ctx, walBase)
	if err != nil {
		r.block("precondition: list %s with the restore key: %v", walBase, err)
		return st, false
	}
	matching := 0
	for _, o := range objs {
		if keyRE.MatchString(o.Key) {
			matching++
		}
	}
	r.logf("B2 (restore key): %d objects under %s, %d in the <16 hex>/<24 hex>[.gz] layout", len(objs), walBase, matching)
	if matching == 0 {
		r.block("precondition: no archived segment under %s in the expected layout; the search path is unverified", walBase)
		return st, false
	}
	return st, true
}

// archiveAndCheck is the C1 method for one marker: switch, wait for the
// marker's segment in B2 with the restore key, then compare
// pg_stat_archiver. It returns whether every clause held.
func (h *harness) archiveAndCheck(ctx context.Context, r *report, primary, label, w string) bool {
	return h.archiveAndCheckIn(ctx, r, b2WALPrefix, primary, label, w)
}

// archiveAndCheckIn is archiveAndCheck for the cluster whose WAL is
// archived under walBase.
func (h *harness) archiveAndCheckIn(ctx context.Context, r *report, walBase, primary, label, w string) bool {
	return h.archiveAndCheckNS(ctx, r, nsDatabase, walBase, primary, label, w)
}

// archiveAndCheckNS is archiveAndCheckIn for a primary in namespace ns.
func (h *harness) archiveAndCheckNS(ctx context.Context, r *report, ns, walBase, primary, label, w string) bool {
	if !walNameRE.MatchString(w) {
		r.fail("%s: WAL file name %q is not a segment name", label, w)
		return false
	}
	at, f0, err := h.switchWAL(ctx, r, ns, primary)
	if err != nil {
		r.fail("%s: pg_switch_wal: %v", label, err)
		return false
	}
	r.logf("%s: pg_switch_wal() on %s at %s; W=%s F0=%d", label, primary, at.UTC().Format(time.RFC3339Nano), w, f0)
	obj, el, found := h.waitArchived(ctx, r, walBase, w, at)
	r.assert(label+": segment W listed with the read-only key within 300 s", found, "W=%s key=%s after=%s", w, obj.Key, el.Round(time.Second))
	if !found {
		return false
	}
	r.assert(label+": segment size > 0", obj.Size > 0, "size=%d", obj.Size)

	// pg_stat_archiver trails the upload by at most the plugin's
	// bookkeeping; give it the rest of the 300 s window.
	var a archiver
	for {
		if a, err = h.readArchiver(ctx, r, ns, primary); err != nil {
			r.fail("%s: read pg_stat_archiver: %v", label, err)
			return false
		}
		if segmentAtLeast(a.LastArchived, w) || h.now().Sub(at) >= archiveWindow {
			break
		}
		if h.sleep(ctx, 5*time.Second) != nil {
			break
		}
	}
	r.assert(label+": pg_stat_archiver.last_archived_wal >= W", segmentAtLeast(a.LastArchived, w), "last_archived_wal=%s W=%s", a.LastArchived, w)
	r.assert(label+": pg_stat_archiver.failed_count = F0", a.FailedCount == f0, "failed_count=%d F0=%d", a.FailedCount, f0)
	return segmentAtLeast(a.LastArchived, w) && a.FailedCount == f0
}

// runC1 — "WAL reaches external backup".
func (h *harness) runC1(ctx context.Context, r *report) {
	st, ok := h.mainPreconditions(ctx, r)
	if !ok {
		return
	}
	raw, err := h.runStep(ctx, r, pgTarget(mainCluster), "c1", "pg-insert:c1",
		[]string{"-host", pgHost(mainCluster), "-nonce", h.nonce, "-tag", "C1"}, stepTimeout)
	if err != nil {
		r.fail("step 1 (insert marker as gate14 over TLS): %v", err)
		return
	}
	ins, err := decode[insertResult](raw)
	if err != nil || !requireTLS(r, "pg-insert", ins.TLS) {
		if err != nil {
			r.fail("decode pg-insert: %v", err)
		}
		return
	}
	r.logf("step 1: marker %s id=%d created_at=%s, TLS %s verified; step 2: W=%s (lsn %s)", ins.Row.Marker, ins.Row.ID, ins.Row.CreatedAt, ins.TLS.Version, ins.Row.WALFile, ins.Row.LSN)
	h.archiveAndCheck(ctx, r, st.Primary, "C1", ins.Row.WALFile)
	r.limit("proves archiving of one segment; that it restores is G14-C2")
}

// runC2 — "database restore".
func (h *harness) runC2(ctx context.Context, r *report) {
	if !h.c1Passed {
		r.block("precondition: G14-C1 did not pass in this run")
		return
	}
	st, ok := h.mainPreconditions(ctx, r)
	if !ok {
		return
	}
	backup, ok := h.latestBackup(ctx, r, mainCluster, st.Created)
	if !ok {
		return
	}
	pg := pgTarget(mainCluster)
	host := pgHost(mainCluster)

	// Step 1: marker A, after the latest completed base backup.
	raw, err := h.runStep(ctx, r, pg, "c2", "pg-insert:a", []string{"-host", host, "-nonce", h.nonce, "-tag", "A"}, stepTimeout)
	if err != nil {
		r.fail("step 1 (marker A): %v", err)
		return
	}
	a, err := decode[insertResult](raw)
	if err != nil {
		r.fail("decode marker A: %v", err)
		return
	}
	if !requireTLS(r, "marker A", a.TLS) {
		return
	}
	aAt, _ := time.Parse(time.RFC3339Nano, a.Row.CreatedAt)
	if !aAt.After(backup) {
		r.fail("marker A (%s) is not after the base backup's stoppedAt (%s)", a.Row.CreatedAt, backup.Format(time.RFC3339))
		return
	}
	r.logf("step 1: marker A %s id=%d created_at=%s W=%s", a.Row.Marker, a.Row.ID, a.Row.CreatedAt, a.Row.WALFile)

	// Step 2.
	if !h.archiveAndCheck(ctx, r, st.Primary, "C2 marker A archived", a.Row.WALFile) {
		r.fail("step 2: marker A's segment was not archived")
		return
	}

	// Steps 3-4: T, then marker B.
	raw, err = h.runStep(ctx, r, pg, "c2", "pg-point", []string{"-host", host, "-nonce", h.nonce, "-after", a.Row.CreatedAt}, stepTimeout)
	if err != nil {
		r.fail("steps 3-4 (T and marker B): %v", err)
		return
	}
	pt, err := decode[pointResult](raw)
	if err != nil {
		r.fail("decode pg-point: %v", err)
		return
	}
	if !requireTLS(r, "pg-point", pt.TLS) {
		return
	}
	r.logf("step 3: T=%s (source rows with created_at <= T: %d); step 4: marker B %s created_at=%s W=%s", pt.T, pt.SourceCountAtT, pt.B.Marker, pt.B.CreatedAt, pt.B.WALFile)
	if !h.archiveAndCheck(ctx, r, st.Primary, "C2 marker B archived", pt.B.WALFile) {
		r.fail("step 4: marker B's segment was not archived, so a restore ignoring T could not be detected")
		return
	}

	// Step 5: the restore.
	h.restoreAndVerify(ctx, r, st, pt)
	r.limit("does not prove a restore without the production cluster (Gate 29) or to a rebuilt cluster (Gate 16/29); " +
		"'rows committed at or before T' is counted as rows whose created_at (the inserting statement's now()) is <= T, " +
		"exact here because each marker commits in its own statement and the only rows near T are this run's markers seconds apart; " +
		"T is the first whole second at least 3 s after marker A's created_at, because CloudNativePG's targetTime is given in RFC 3339")
}

// latestBackup returns the stoppedAt of the latest completed Backup of
// `cluster` taken after the cluster was created.
func (h *harness) latestBackup(ctx context.Context, r *report, cluster string, created time.Time) (time.Time, bool) {
	return h.latestBackupIn(ctx, r, nsDatabase, cluster, created)
}

// latestBackupIn is latestBackup for a Cluster in namespace ns.
func (h *harness) latestBackupIn(ctx context.Context, r *report, ns, cluster string, created time.Time) (time.Time, bool) {
	list, err := h.k.dyn.Resource(gvrBackup).Namespace(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		r.block("list Backups: %v", err)
		return time.Time{}, false
	}
	var best time.Time
	var name string
	for _, b := range list.Items {
		cl, _, _ := unstructured.NestedString(b.Object, "spec", "cluster", "name")
		phase, _, _ := unstructured.NestedString(b.Object, "status", "phase")
		stopped, _, _ := unstructured.NestedString(b.Object, "status", "stoppedAt")
		started, _, _ := unstructured.NestedString(b.Object, "status", "startedAt")
		if cl != cluster || phase != "completed" {
			continue
		}
		s, err1 := time.Parse(time.RFC3339, stopped)
		st, err2 := time.Parse(time.RFC3339, started)
		if err1 != nil || err2 != nil || !st.After(created) {
			continue
		}
		if s.After(best) {
			best, name = s, b.GetName()
		}
	}
	if name == "" {
		r.block("precondition: no completed Backup of %s taken after the cluster's creation (%s)", cluster, created.Format(time.RFC3339))
		return best, false
	}
	r.logf("precondition: latest completed base backup %s stoppedAt %s", name, best.Format(time.RFC3339))
	return best, true
}

func (h *harness) restoreName() string { return "main-restore-" + strings.ToLower(h.nonce) }

// restoreAndVerify creates the restore Cluster (step 5), judges it, and
// removes it and everything it created.
func (h *harness) restoreAndVerify(ctx context.Context, r *report, src clusterState, pt pointResult) {
	name := h.restoreName()
	store := name + "-source"
	secret := name + "-b2"
	id, key, err := restoreKey()
	if err != nil {
		r.block("%v", err)
		return
	}
	labels := map[string]string{"veridex.io/check": "G14-C2", "veridex.io/run-nonce": h.nonce}

	defer h.cleanupRestore(context.WithoutCancel(ctx), r, nsDatabase, name, store, secret)

	sec := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: secret, Namespace: nsDatabase, Labels: labels},
		Type:       corev1.SecretTypeOpaque,
		StringData: map[string]string{"ACCESS_KEY_ID": id, "ACCESS_SECRET_KEY": key},
	}
	if _, err := h.k.cs.CoreV1().Secrets(nsDatabase).Create(ctx, sec, metav1.CreateOptions{}); err != nil {
		r.fail("create restore-key Secret: %v", err)
		return
	}
	r.logf("created Secret %s/%s holding the read-only restore key (values not recorded)", nsDatabase, secret)

	if _, err := h.k.dyn.Resource(gvrObjectStore).Namespace(nsDatabase).Create(ctx, restoreObjectStore(nsDatabase, store, secret, b2DestPath, labels), metav1.CreateOptions{}); err != nil {
		r.fail("create restore ObjectStore: %v", err)
		return
	}
	r.logf("created ObjectStore %s/%s -> %s (restore key only)", nsDatabase, store, b2DestPath)

	cl := restoreCluster(name, store, src.Image, pt.T, labels, mainRestore)
	created := h.now()
	if _, err := h.k.dyn.Resource(gvrCluster).Namespace(nsDatabase).Create(ctx, cl, metav1.CreateOptions{}); err != nil {
		r.fail("create restore Cluster: %v", err)
		return
	}
	r.logf("created Cluster %s/%s: bootstrap.recovery from %s, serverName main, targetTime %s", nsDatabase, name, store, pt.T)

	var st clusterState
	ready := false
	for h.now().Sub(created) < restoreWindow {
		st, err = h.readCluster(ctx, name)
		if err == nil && st.Ready == 1 && st.Conditions["Ready"] == "True" {
			ready = true
			break
		}
		if err == nil {
			r.logf("restore Cluster: ready=%d phase=%q", st.Ready, st.Phase)
		}
		if h.sleep(ctx, 15*time.Second) != nil {
			break
		}
	}
	took := h.now().Sub(created)
	r.logf("G14-M2 measurement: Cluster %s creation to Ready: %s", name, took.Round(time.Second))
	r.assert("restore Cluster Ready within 30 min", ready, "took %s, phase %q", took.Round(time.Second), st.Phase)
	if !ready {
		return
	}

	raw, err := h.runStep(ctx, r, pgTarget(name), "c2", "pg-restore-verify", []string{"-host", pgHost(name), "-nonce", h.nonce}, stepTimeout)
	if err != nil {
		r.fail("verify restored markers: %v", err)
		return
	}
	v, err := decode[restoreVerify](raw)
	if err != nil {
		r.fail("decode pg-restore-verify: %v", err)
		return
	}
	if !requireTLS(r, "pg-restore-verify", v.TLS) {
		return
	}
	r.assert("marker A present with the exact nonce", v.APresent, "marker %s-A present=%t", h.nonce, v.APresent)
	r.assert("marker B absent", !v.BPresent, "marker %s-B present=%t", h.nonce, v.BPresent)
	r.assert("restored g14_markers count = source rows committed at or before T", v.Fingerprint.TableExists && v.Fingerprint.Count == pt.SourceCountAtT,
		"restored=%d source_at_T=%d", v.Fingerprint.Count, pt.SourceCountAtT)
	h.assertRestoreKeyOnly(ctx, r, nsDatabase, name, store, secret)
}

// assertRestoreKeyOnly reads the live restore Cluster and ObjectStore back:
// the Cluster's only recovery source is our ObjectStore, it archives
// nowhere, and both of that store's credentials name our restore-key
// Secret.
func (h *harness) assertRestoreKeyOnly(ctx context.Context, r *report, ns, name, store, secret string) {
	cl, err1 := h.k.dyn.Resource(gvrCluster).Namespace(ns).Get(ctx, name, metav1.GetOptions{})
	obs, err2 := h.k.dyn.Resource(gvrObjectStore).Namespace(ns).Get(ctx, store, metav1.GetOptions{})
	if err1 != nil || err2 != nil {
		r.fail("read back restore Cluster/ObjectStore: %v %v", err1, err2)
		return
	}
	ext, _, _ := unstructured.NestedSlice(cl.Object, "spec", "externalClusters")
	plugins, _, _ := unstructured.NestedSlice(cl.Object, "spec", "plugins")
	var stores []string
	for _, e := range ext {
		m, _ := e.(map[string]any)
		bn, _, _ := unstructured.NestedString(m, "plugin", "parameters", "barmanObjectName")
		stores = append(stores, bn)
	}
	idRef, _, _ := unstructured.NestedString(obs.Object, "spec", "configuration", "s3Credentials", "accessKeyId", "name")
	keyRef, _, _ := unstructured.NestedString(obs.Object, "spec", "configuration", "s3Credentials", "secretAccessKey", "name")
	ok := len(stores) == 1 && stores[0] == store && len(plugins) == 0 && idRef == secret && keyRef == secret
	r.assert("restore Cluster used only the restore key", ok,
		"externalClusters barmanObjectName=%v, plugins (WAL archiver)=%d, ObjectStore %s credentials -> %s/%s", stores, len(plugins), store, idRef, keyRef)
}

func restoreObjectStore(ns, name, secret, destPath string, labels map[string]string) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "barmancloud.cnpg.io/v1",
		"kind":       "ObjectStore",
		"metadata":   map[string]any{"name": name, "namespace": ns, "labels": toAny(labels)},
		"spec": map[string]any{
			"configuration": map[string]any{
				"destinationPath": destPath,
				"endpointURL":     "https://" + b2Endpoint,
				"s3Credentials": map[string]any{
					"accessKeyId":     map[string]any{"name": secret, "key": "ACCESS_KEY_ID"},
					"secretAccessKey": map[string]any{"name": secret, "key": "ACCESS_SECRET_KEY"},
				},
				"wal":  map[string]any{"compression": "gzip"},
				"data": map[string]any{"compression": "gzip"},
			},
			"instanceSidecarConfiguration": map[string]any{
				"resources": map[string]any{
					"requests": map[string]any{"cpu": "50m", "memory": "64Mi"},
					"limits":   map[string]any{"cpu": "250m", "memory": "256Mi"},
				},
			},
		},
	}}
}

// restoreSource is what differs between restoring `main` (C2), `temporal`
// (TR) and `auth` (AR): the namespace, the source server, the owner
// database and its Secret, and the volume sizes, each copied from that
// Cluster's manifest. podLabels, when set, go to spec.inheritedMetadata so
// that the recovery Job's pod and the instance pod carry them (CloudNativePG
// v1.30.0 inheritJobMetadata and instance metadata, VERIFIED in its source);
// in an enforced namespace they select the restore-drill network policy.
type restoreSource struct {
	ns                                  string
	serverName, database, owner, secret string
	dataSize, walSize                   string
	podLabels                           map[string]string
}

var mainRestore = restoreSource{ns: nsDatabase, serverName: mainCluster, database: "gate14", owner: "gate14", secret: "main-gate14-credentials", dataSize: "20Gi", walSize: "5Gi"}

// restoreCluster is a one-instance Cluster bootstrapped by point-in-time
// recovery from the source's archive. It has no `plugins`, so it archives
// WAL nowhere, and it gets new PVCs: no existing CNPG PVC is touched by a
// second mechanism (CLAUDE.md §9). Connection rules match the source's.
func restoreCluster(name, store, image, target string, labels map[string]string, src restoreSource) *unstructured.Unstructured {
	u := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "postgresql.cnpg.io/v1",
		"kind":       "Cluster",
		"metadata":   map[string]any{"name": name, "namespace": src.ns, "labels": toAny(labels)},
		"spec": map[string]any{
			"instances":             int64(1),
			"imageName":             image,
			"enableSuperuserAccess": false,
			"bootstrap": map[string]any{
				"recovery": map[string]any{
					"source":         "origin",
					"database":       src.database,
					"owner":          src.owner,
					"secret":         map[string]any{"name": src.secret},
					"recoveryTarget": map[string]any{"targetTime": target},
				},
			},
			"externalClusters": []any{map[string]any{
				"name": "origin",
				"plugin": map[string]any{
					"name":       "barman-cloud.cloudnative-pg.io",
					"parameters": map[string]any{"barmanObjectName": store, "serverName": src.serverName},
				},
			}},
			"postgresql": map[string]any{
				"parameters": map[string]any{"password_encryption": "scram-sha-256"},
				"pg_hba":     []any{"hostnossl all all all reject", "hostssl all all all scram-sha-256"},
			},
			"storage":    map[string]any{"storageClass": "longhorn-strict-local", "size": src.dataSize},
			"walStorage": map[string]any{"storageClass": "longhorn-strict-local", "size": src.walSize},
			"resources": map[string]any{
				"requests": map[string]any{"cpu": "250m", "memory": "512Mi"},
				"limits":   map[string]any{"cpu": "500m", "memory": "512Mi"},
			},
			"affinity": map[string]any{
				"nodeSelector": map[string]any{"node.longhorn.io/create-default-disk": "true"},
				"tolerations":  []any{map[string]any{"key": "node-role.kubernetes.io/control-plane", "operator": "Exists"}},
			},
		},
	}}
	if len(src.podLabels) > 0 {
		unstructured.SetNestedMap(u.Object, map[string]any{"labels": toAny(src.podLabels)}, "spec", "inheritedMetadata")
	}
	return u
}

func toAny(m map[string]string) map[string]any {
	out := map[string]any{}
	for k, v := range m {
		out[k] = v
	}
	return out
}

// cleanupRestore deletes the restore Cluster, then the Released PVs its
// PVCs left behind (longhorn-strict-local is Retain) and their Longhorn
// volumes, then the ObjectStore and the restore-key Secret. Every PV and
// volume is matched to a PVC of THIS restore Cluster before it is deleted;
// nothing else is ever deleted here.
func (h *harness) cleanupRestore(ctx context.Context, r *report, ns, name, store, secret string) {
	if h.keepRestore {
		r.logf("cleanup skipped (-keep-restore): Cluster %s, ObjectStore %s, Secret %s remain", name, store, secret)
		r.limit("restore Cluster left in place by -keep-restore; its removal is not in this evidence")
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	sel := "cnpg.io/cluster=" + name
	pvcs, err := h.k.cs.CoreV1().PersistentVolumeClaims(ns).List(ctx, metav1.ListOptions{LabelSelector: sel})
	if err != nil {
		r.logf("cleanup: list PVCs: %v", err)
	}
	type claim struct{ pvc, pv string }
	var claims []claim
	if pvcs != nil {
		for _, p := range pvcs.Items {
			if !strings.HasPrefix(p.Name, name) {
				continue
			}
			claims = append(claims, claim{p.Name, p.Spec.VolumeName})
		}
	}
	sort.Slice(claims, func(i, j int) bool { return claims[i].pvc < claims[j].pvc })
	r.logf("cleanup: restore PVCs %v", claims)

	if err := h.k.dyn.Resource(gvrCluster).Namespace(ns).Delete(ctx, name, metav1.DeleteOptions{}); err != nil && !apierrors.IsNotFound(err) {
		r.logf("cleanup: delete Cluster %s: %v", name, err)
	} else {
		r.logf("cleanup: Cluster %s deleted", name)
	}
	// The Cluster owns its PVCs; wait for garbage collection.
	for {
		left, err := h.k.cs.CoreV1().PersistentVolumeClaims(ns).List(ctx, metav1.ListOptions{LabelSelector: sel})
		if err == nil && len(left.Items) == 0 {
			r.logf("cleanup: restore PVCs gone")
			break
		}
		if h.sleep(ctx, 5*time.Second) != nil {
			r.logf("cleanup: PVCs still present; PVs and Longhorn volumes NOT deleted")
			r.limit("cleanup incomplete: restore PVCs %v still present", claims)
			return
		}
	}
	for _, c := range claims {
		if c.pv == "" {
			continue
		}
		pv, err := h.k.cs.CoreV1().PersistentVolumes().Get(ctx, c.pv, metav1.GetOptions{})
		if apierrors.IsNotFound(err) {
			r.logf("cleanup: PV %s already gone", c.pv)
		} else if err != nil {
			r.logf("cleanup: get PV %s: %v", c.pv, err)
			r.limit("cleanup incomplete: PV %s", c.pv)
			continue
		} else if pv.Spec.ClaimRef == nil || pv.Spec.ClaimRef.Namespace != ns || pv.Spec.ClaimRef.Name != c.pvc {
			r.logf("cleanup: PV %s is not bound to %s/%s; left alone", c.pv, ns, c.pvc)
			r.limit("cleanup incomplete: PV %s not matched", c.pv)
			continue
		} else if err := h.k.cs.CoreV1().PersistentVolumes().Delete(ctx, c.pv, metav1.DeleteOptions{}); err != nil {
			r.logf("cleanup: delete PV %s: %v", c.pv, err)
			r.limit("cleanup incomplete: PV %s", c.pv)
			continue
		} else {
			r.logf("cleanup: PV %s (claim %s/%s) deleted", c.pv, ns, c.pvc)
		}
		vol, err := h.k.dyn.Resource(gvrLHVolume).Namespace("longhorn-system").Get(ctx, c.pv, metav1.GetOptions{})
		if apierrors.IsNotFound(err) {
			r.logf("cleanup: Longhorn volume %s already gone", c.pv)
			continue
		} else if err != nil {
			r.logf("cleanup: get Longhorn volume %s: %v", c.pv, err)
			r.limit("cleanup incomplete: Longhorn volume %s", c.pv)
			continue
		}
		ns, _, _ := unstructured.NestedString(vol.Object, "status", "kubernetesStatus", "namespace")
		pvc, _, _ := unstructured.NestedString(vol.Object, "status", "kubernetesStatus", "pvcName")
		if ns != ns || pvc != c.pvc {
			r.logf("cleanup: Longhorn volume %s records claim %s/%s, not %s/%s; left alone", c.pv, ns, pvc, ns, c.pvc)
			r.limit("cleanup incomplete: Longhorn volume %s not matched", c.pv)
			continue
		}
		if err := h.k.dyn.Resource(gvrLHVolume).Namespace("longhorn-system").Delete(ctx, c.pv, metav1.DeleteOptions{}); err != nil {
			r.logf("cleanup: delete Longhorn volume %s: %v", c.pv, err)
			r.limit("cleanup incomplete: Longhorn volume %s", c.pv)
		} else {
			r.logf("cleanup: Longhorn volume longhorn-system/%s deleted", c.pv)
		}
	}
	if err := h.k.dyn.Resource(gvrObjectStore).Namespace(ns).Delete(ctx, store, metav1.DeleteOptions{}); err != nil && !apierrors.IsNotFound(err) {
		r.logf("cleanup: delete ObjectStore %s: %v", store, err)
		r.limit("cleanup incomplete: ObjectStore %s", store)
	} else {
		r.logf("cleanup: ObjectStore %s deleted", store)
	}
	if err := h.k.cs.CoreV1().Secrets(ns).Delete(ctx, secret, metav1.DeleteOptions{}); err != nil && !apierrors.IsNotFound(err) {
		r.logf("cleanup: delete Secret %s: %v", secret, err)
		r.limit("cleanup incomplete: restore-key Secret %s still in the cluster", secret)
	} else {
		r.logf("cleanup: Secret %s deleted", secret)
	}
}
