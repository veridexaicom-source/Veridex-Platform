package main

// G14-TR — "Temporal database restore": the C2 method applied to the
// dedicated `temporal` CloudNativePG Cluster (gate ledger O12), with
// Temporal's own persistence as the marker instead of a test table.
// It is not a numbered Gate 14 criterion: the acceptance spec (G14-E4) says
// that Cluster's backup exists and "its restore is not yet tested"; the
// method is written down in docs/evidence/gates/gate-14/temporal-restore-method.md.
//
//  1. Preconditions: Cluster temporal Ready 3/3 with ContinuousArchiving,
//     WAL listed under temporal/temporal/wals/ with the read-only key, a
//     completed base backup, and Temporal's schema versions recorded.
//  2. Marker A: a gate14-temporal-worker Job (`marker`, verified TLS to the
//     frontend) starts workflow g14-tr-<nonce>-A. Its rows must then exist
//     in `current_executions` and `executions` on the primary.
//  3. The primary's current WAL segment and now() are read; that segment is
//     switched and must reach B2 (the C1 method), so A's commit is archived.
//  4. T is the first whole second at least 3 s after that now(); the
//     harness waits until the primary's clock is past T, then starts marker
//     B, checks its rows, and archives its segment the same way.
//  5. A one-instance Cluster restores the archive to targetTime T, reading
//     B2 only through the restore key. On it: A present, B absent, the
//     instance promoted, and both databases at the source's schema version.
//  6. Everything the run created is deleted (cleanupRestore).

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	temporalCluster  = "temporal"
	temporalWALBase  = "temporal/temporal/wals/"
	temporalDestPath = "s3://veridex-cnpg-backup/temporal"
	// The databases of kubernetes/platform/databases/temporal/.
	temporalDB           = "temporal"
	temporalVisibilityDB = "temporal_visibility"
	// How long to wait for the primary's clock to pass T.
	clockWait = 60 * time.Second
)

var temporalWALKeyRE = regexp.MustCompile(`^temporal/temporal/wals/[0-9A-F]{16}/[0-9A-F]{24}(\.gz)?$`)

// The restore copies the temporal Cluster's bootstrap owner and its volume
// sizes (10-cluster.yaml).
var temporalRestore = restoreSource{ns: nsDatabase, serverName: temporalCluster, database: temporalDB, owner: "temporal", secret: "temporal-credentials", dataSize: "10Gi", walSize: "2Gi"}

var markerIDRE = regexp.MustCompile(`^g14-tr-[0-9]{8}T[0-9]{6}Z-[0-9a-f]{8}-[AB]$`)

var temporalImageRE = regexp.MustCompile(`^ghcr\.io/[a-z0-9-]+/gate14-temporal-worker@sha256:[0-9a-f]{64}$`)

// temporalMarkerTarget is the G14-C5 worker's Job shape (job.yaml): its
// tokenless ServiceAccount in veridex-messaging and the Temporal CA, ca.crt
// only, from the frontend certificate's Secret.
func (h *harness) temporalMarkerTarget() target {
	return target{
		ns:       nsMessaging,
		caSecret: "temporal-frontend-tls",
		image:    h.temporalImage,
		sa:       "gate14-temporal-verify",
		app:      "gate14-temporal-worker",
	}
}

type markerResult struct {
	TLS        tlsInfo `json:"tls"`
	WorkflowID string  `json:"workflow_id"`
	RunID      string  `json:"run_id"`
}

func (h *harness) trMarkerID(tag string) string { return "g14-tr-" + h.nonce + "-" + tag }

// markerRows counts the marker's rows in current_executions and executions.
func (h *harness) markerRows(ctx context.Context, r *report, pod, id string) (int64, int64, error) {
	if !markerIDRE.MatchString(id) {
		return 0, 0, fmt.Errorf("marker id %q is not g14-tr-<nonce>-<A|B>", id)
	}
	lines, err := h.psqlDB(ctx, r, pod, temporalDB, fmt.Sprintf(
		"SELECT (SELECT count(*) FROM current_executions WHERE workflow_id = '%s') || '|' || (SELECT count(*) FROM executions WHERE workflow_id = '%s')", id, id))
	if err != nil {
		return 0, 0, err
	}
	var cur, all int64
	if len(lines) != 1 {
		return 0, 0, fmt.Errorf("marker rows: unexpected output %q", lines)
	}
	if _, err := fmt.Sscanf(lines[0], "%d|%d", &cur, &all); err != nil {
		return 0, 0, fmt.Errorf("marker rows: unexpected output %q", lines[0])
	}
	return cur, all, nil
}

// schemaVersions reads Temporal's schema_version in both databases.
func (h *harness) schemaVersions(ctx context.Context, r *report, pod string) (map[string]string, error) {
	out := map[string]string{}
	for _, db := range []string{temporalDB, temporalVisibilityDB} {
		lines, err := h.psqlDB(ctx, r, pod, db, fmt.Sprintf("SELECT curr_version FROM schema_version WHERE version_partition = 0 AND db_name = '%s'", db))
		if err != nil {
			return nil, err
		}
		if len(lines) != 1 {
			return nil, fmt.Errorf("schema_version in %s: unexpected output %q", db, lines)
		}
		out[db] = lines[0]
	}
	return out, nil
}

type walPosition struct {
	Segment string
	Now     time.Time
}

// walPosition reads the primary's current WAL segment and clock together.
// Everything committed before the call is in that segment or an earlier one.
func (h *harness) walPosition(ctx context.Context, r *report, ns, primary string) (walPosition, error) {
	lines, err := h.psqlIn(ctx, r, ns, primary, "postgres", `SELECT pg_walfile_name(pg_current_wal_lsn()) || '|' || to_char(now() AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"')`)
	if err != nil {
		return walPosition{}, err
	}
	if len(lines) != 1 {
		return walPosition{}, fmt.Errorf("wal position: unexpected output %q", lines)
	}
	parts := strings.SplitN(lines[0], "|", 2)
	if len(parts) != 2 {
		return walPosition{}, fmt.Errorf("wal position: unexpected output %q", lines[0])
	}
	t, err := time.Parse(time.RFC3339Nano, parts[1])
	return walPosition{Segment: parts[0], Now: t}, err
}

// clockPast waits until the primary's now() is after t.
func (h *harness) clockPast(ctx context.Context, r *report, ns, primary string, t time.Time) bool {
	start := h.now()
	for {
		lines, err := h.psqlIn(ctx, r, ns, primary, "postgres", fmt.Sprintf("SELECT now() > '%s'::timestamptz", t.UTC().Format(time.RFC3339)))
		if err == nil && len(lines) == 1 && lines[0] == "t" {
			return true
		}
		if h.now().Sub(start) >= clockWait || h.sleep(ctx, time.Second) != nil {
			return false
		}
	}
}

// startMarker runs the marker Job and checks the marker's rows on the
// source primary.
func (h *harness) startMarker(ctx context.Context, r *report, primary, tag string) bool {
	raw, err := h.runStep(ctx, r, h.temporalMarkerTarget(), "tr", "marker:"+strings.ToLower(tag), []string{"-nonce", h.nonce, "-tag", tag}, stepTimeout)
	if err != nil {
		r.fail("marker %s: %v", tag, err)
		return false
	}
	m, err := decode[markerResult](raw)
	if err != nil {
		r.fail("decode marker %s: %v", tag, err)
		return false
	}
	if !requireTLS(r, "marker "+tag, m.TLS) {
		return false
	}
	if m.WorkflowID != h.trMarkerID(tag) {
		r.fail("marker %s: worker started %q, want %q", tag, m.WorkflowID, h.trMarkerID(tag))
		return false
	}
	r.logf("marker %s: workflow %s run %s started over TLS %s", tag, m.WorkflowID, m.RunID, m.TLS.Version)
	cur, all, err := h.markerRows(ctx, r, primary, m.WorkflowID)
	if err != nil {
		r.fail("marker %s: read source rows: %v", tag, err)
		return false
	}
	ok := cur == 1 && all >= 1
	r.assert("source: marker "+tag+" persisted in current_executions and executions", ok, "current_executions=%d executions=%d", cur, all)
	return ok
}

// runTR — "Temporal database restore".
func (h *harness) runTR(ctx context.Context, r *report) {
	if h.temporalImage == "" {
		r.block("no -temporal-image given")
		return
	}
	st, ok := h.clusterPreconditions(ctx, r, temporalCluster, temporalWALBase, temporalWALKeyRE)
	if !ok {
		return
	}
	backup, ok := h.latestBackup(ctx, r, temporalCluster, st.Created)
	if !ok {
		return
	}
	srcVersions, err := h.schemaVersions(ctx, r, st.Primary)
	if err != nil {
		r.block("precondition: read Temporal schema versions: %v", err)
		return
	}
	r.logf("precondition: Temporal schema versions on %s: %v", st.Primary, srcVersions)

	// Steps 2-3: marker A, then archive the segment that holds it.
	if !h.startMarker(ctx, r, st.Primary, "A") {
		return
	}
	posA, err := h.walPosition(ctx, r, nsDatabase, st.Primary)
	if err != nil {
		r.fail("step 3: read WAL position after marker A: %v", err)
		return
	}
	if !posA.Now.After(backup) {
		r.fail("marker A (before %s) is not after the base backup's stoppedAt (%s)", posA.Now.Format(time.RFC3339Nano), backup.Format(time.RFC3339))
		return
	}
	r.logf("step 3: after marker A the primary is in segment %s at %s", posA.Segment, posA.Now.Format(time.RFC3339Nano))
	if !h.archiveAndCheckIn(ctx, r, temporalWALBase, st.Primary, "TR marker A archived", posA.Segment) {
		r.fail("step 3: marker A's segment was not archived")
		return
	}

	// Step 4: T, then marker B strictly after it on the primary's clock.
	T := posA.Now.Add(3 * time.Second).Truncate(time.Second)
	if T.Before(posA.Now.Add(3 * time.Second)) {
		T = T.Add(time.Second)
	}
	if !h.clockPast(ctx, r, nsDatabase, st.Primary, T) {
		r.fail("step 4: the primary's clock did not pass T=%s within %s", T.Format(time.RFC3339), clockWait)
		return
	}
	r.logf("step 4: T=%s; the primary's clock is past T", T.Format(time.RFC3339))
	if !h.startMarker(ctx, r, st.Primary, "B") {
		return
	}
	posB, err := h.walPosition(ctx, r, nsDatabase, st.Primary)
	if err != nil {
		r.fail("step 4: read WAL position after marker B: %v", err)
		return
	}
	if !h.archiveAndCheckIn(ctx, r, temporalWALBase, st.Primary, "TR marker B archived", posB.Segment) {
		r.fail("step 4: marker B's segment was not archived, so a restore ignoring T could not be detected")
		return
	}

	// Steps 5-6.
	h.restoreTemporal(ctx, r, st, T, srcVersions)
	r.limit("Temporal's persistence is restored and read with SQL; no Temporal Server was pointed at the restored Cluster, so this does not prove the server resumes on it. " +
		"The markers are read over the restored pod's local socket as postgres, not over TLS as the temporal user; the markers were written over verified TLS through the frontend. " +
		"It restores `temporal` alone: O12 requires `main` and `temporal` to be restored to the same target time in a disaster, which needs the DR runbook (not written) and is not tested here. " +
		"Does not prove a restore to a rebuilt cluster (Gate 16/29). " +
		"T is the first whole second at least 3 s after a primary now() read after marker A was acknowledged; marker B was started only once the primary's now() was past T")
}

func (h *harness) temporalRestoreName() string { return "temporal-restore-" + strings.ToLower(h.nonce) }

func (h *harness) restoreTemporal(ctx context.Context, r *report, src clusterState, T time.Time, srcVersions map[string]string) {
	name := h.temporalRestoreName()
	store := name + "-source"
	secret := name + "-b2"
	id, key, err := restoreKey()
	if err != nil {
		r.block("%v", err)
		return
	}
	labels := map[string]string{"veridex.io/check": "G14-TR", "veridex.io/run-nonce": h.nonce}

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
	if _, err := h.k.dyn.Resource(gvrObjectStore).Namespace(nsDatabase).Create(ctx, restoreObjectStore(nsDatabase, store, secret, temporalDestPath, labels), metav1.CreateOptions{}); err != nil {
		r.fail("create restore ObjectStore: %v", err)
		return
	}
	r.logf("created ObjectStore %s/%s -> %s (restore key only)", nsDatabase, store, temporalDestPath)

	target := T.UTC().Format(time.RFC3339)
	created := h.now()
	if _, err := h.k.dyn.Resource(gvrCluster).Namespace(nsDatabase).Create(ctx, restoreCluster(name, store, src.Image, target, labels, temporalRestore), metav1.CreateOptions{}); err != nil {
		r.fail("create restore Cluster: %v", err)
		return
	}
	r.logf("created Cluster %s/%s: bootstrap.recovery from %s, serverName %s, targetTime %s", nsDatabase, name, store, temporalCluster, target)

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
	r.logf("measurement: Cluster %s creation to Ready: %s", name, took.Round(time.Second))
	r.assert("restore Cluster Ready within 30 min", ready, "took %s, phase %q", took.Round(time.Second), st.Phase)
	if !ready {
		return
	}
	pod := orDefault(st.Primary, name+"-1")

	lines, err := h.psql(ctx, r, pod, "SELECT pg_is_in_recovery()")
	if err != nil {
		r.fail("read restored instance state: %v", err)
		return
	}
	r.assert("restored instance promoted (not in recovery)", len(lines) == 1 && lines[0] == "f", "pg_is_in_recovery=%v", lines)

	aCur, aAll, errA := h.markerRows(ctx, r, pod, h.trMarkerID("A"))
	bCur, bAll, errB := h.markerRows(ctx, r, pod, h.trMarkerID("B"))
	if errA != nil || errB != nil {
		r.fail("read restored markers: %v %v", errA, errB)
		return
	}
	r.assert("marker A present in the restore", aCur == 1 && aAll >= 1, "%s: current_executions=%d executions=%d", h.trMarkerID("A"), aCur, aAll)
	r.assert("marker B absent from the restore", bCur == 0 && bAll == 0, "%s: current_executions=%d executions=%d", h.trMarkerID("B"), bCur, bAll)

	got, err := h.schemaVersions(ctx, r, pod)
	if err != nil {
		r.fail("read restored schema versions: %v", err)
		return
	}
	for _, db := range []string{temporalDB, temporalVisibilityDB} {
		r.assert("restored "+db+" at the source's schema version", got[db] != "" && got[db] == srcVersions[db], "restored=%q source=%q", got[db], srcVersions[db])
	}
	h.assertRestoreKeyOnly(ctx, r, nsDatabase, name, store, secret)
}
