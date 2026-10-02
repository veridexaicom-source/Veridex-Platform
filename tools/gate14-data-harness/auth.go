package main

// G14-AR — "auth database restore" (unit 51 exit gate). The G14-TR method
// applied to the `auth` Cluster in veridex-auth, except that NO marker row
// is written to production authdb:
//
//  1. Preconditions: auth Ready with 3 instances, ContinuousArchiving, the
//     archive layout listed with the read-only restore key, a completed base
//     backup.
//  2. F1: per-table count and md5 of the identity tables, read on the
//     primary as postgres over the local socket (RLS does not apply).
//  3. T: the first whole second at least 3 s after a primary now() read;
//     wait until the primary's now() is past T.
//  4. One empty transaction (pg_current_xact_id(): an XID, a commit record,
//     no row). PostgreSQL ends a targetTime recovery that finds no commit
//     after T with FATAL "recovery ended before configured recovery target
//     was reached" (xlogrecovery.c, REL_18_STABLE, VERIFIED), so this commit
//     is what lets recovery stop AT T rather than fail.
//  5. F2 = F1 again. Equal means no fingerprinted table changed across T;
//     unequal BLOCKS (rerun at a quieter moment), it is not a restore fault.
//  6. pg_switch_wal and wait for that segment in B2 (archiveAndCheckNS).
//  7. A one-instance Cluster restores the archive to targetTime T through
//     the restore key only, its pods labelled for the restore-drill policy
//     (kubernetes/cluster/auth-safeguards/40-netpol-auth-restore-drill.yaml).
//     On it: promoted, every table's fingerprint equals F1, and the newest
//     timeline history records "before <time>" with T < time <= the read
//     after step 4's commit: recovery stopped at the target, not at the end
//     of the archive (timeline.c / getRecoveryStopReason, VERIFIED).
//  8. Everything the run created is deleted (cleanupRestore).

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	nsAuth       = "veridex-auth"
	authCluster  = "auth"
	authDB       = "authdb"
	authWALBase  = "auth/auth/wals/"
	authDestPath = "s3://veridex-cnpg-backup/auth"
	// restoreDrillLabel selects the restore-drill CiliumNetworkPolicy.
	restoreDrillLabel = "veridex.io/restore-drill"
)

var authWALKeyRE = regexp.MustCompile(`^auth/auth/wals/[0-9A-F]{16}/[0-9A-F]{24}(\.gz)?$`)

// authRestore copies the auth Cluster's bootstrap owner and volume sizes
// (kubernetes/platform/databases/auth/10-cluster.yaml).
var authRestore = restoreSource{
	ns: nsAuth, serverName: authCluster, database: authDB, owner: "authuser", secret: "auth-db-owner-credentials",
	dataSize: "5Gi", walSize: "2Gi", podLabels: map[string]string{restoreDrillLabel: "true"},
}

// authFingerprintTables is the identity and access state a restore must
// bring back. Session, token, idempotency, job and audit tables change on
// every request and are left out; `users` can change on a login, which
// BLOCKS the run (step 5) rather than passing it wrongly.
var authFingerprintTables = []string{
	"api_keys", "group_members", "group_roles", "groups", "permissions", "rbac_generation",
	"role_permissions", "roles", "schema_migrations", "tenants", "user_mfa", "user_permissions",
	"user_roles", "users", "webauthn_credentials",
}

var fingerprintLineRE = regexp.MustCompile(`^([a-z_]+)=([0-9]+):([0-9a-f]{32}|-)$`)

// authFingerprint returns "count:md5" per table. Only counts and digests
// leave the pod; no row content is printed or recorded.
func (h *harness) authFingerprint(ctx context.Context, r *report, ns, pod string) (map[string]string, error) {
	var sql []string
	for _, t := range authFingerprintTables {
		sql = append(sql, fmt.Sprintf("SELECT '%s=' || count(*) || ':' || coalesce(md5(string_agg(t::text, E'\\n' ORDER BY t::text)), '-') FROM %s t", t, t))
	}
	lines, err := h.psqlIn(ctx, r, ns, pod, authDB, sql...)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, l := range lines {
		m := fingerprintLineRE.FindStringSubmatch(l)
		if m == nil {
			return nil, fmt.Errorf("fingerprint: unexpected output %q", l)
		}
		out[m[1]] = m[2] + ":" + m[3]
	}
	for _, t := range authFingerprintTables {
		if _, ok := out[t]; !ok {
			return nil, fmt.Errorf("fingerprint: no result for table %s", t)
		}
	}
	if len(out) != len(authFingerprintTables) {
		return nil, fmt.Errorf("fingerprint: %d results for %d tables", len(out), len(authFingerprintTables))
	}
	return out, nil
}

// fingerprintDiff lists the tables whose fingerprints differ.
func fingerprintDiff(a, b map[string]string) []string {
	var diff []string
	for _, t := range authFingerprintTables {
		if a[t] != b[t] {
			diff = append(diff, t)
		}
	}
	return diff
}

// recoveryStop parses the newest line of a timeline history file:
// "<parent tli>\t<switch LSN>\t<reason>", the reason for a targetTime
// recovery being "before|after <timestamptz>".
func recoveryStop(lines []string) (string, time.Time, error) {
	if len(lines) == 0 {
		return "", time.Time{}, fmt.Errorf("timeline history: empty")
	}
	f := strings.SplitN(lines[len(lines)-1], "\t", 3)
	if len(f) != 3 {
		return "", time.Time{}, fmt.Errorf("timeline history: unexpected line %q", lines[len(lines)-1])
	}
	verb, ts, ok := strings.Cut(f[2], " ")
	if !ok || (verb != "before" && verb != "after") {
		return "", time.Time{}, fmt.Errorf("timeline history: reason %q is not a targetTime stop", f[2])
	}
	for _, layout := range []string{"2006-01-02 15:04:05Z07", "2006-01-02 15:04:05Z07:00"} {
		if t, err := time.Parse(layout, ts); err == nil {
			return verb, t, nil
		}
	}
	return "", time.Time{}, fmt.Errorf("timeline history: cannot parse stop time %q", ts)
}

// authQuotaNeed is what one restore adds to veridex-auth's quota at a time
// (00-baseline.yaml budgets it): the recovery Job's pod, then the instance
// pod, and their data and WAL PVCs. Without the room the restore would sit
// Pending until the 30-minute window closed and fail for the wrong reason.
var authQuotaNeed = map[corev1.ResourceName]string{
	"count/pods": "1", "persistentvolumeclaims": "2", "requests.storage": "7Gi",
	"longhorn-strict-local.storageclass.storage.k8s.io/persistentvolumeclaims": "2",
	"longhorn-strict-local.storageclass.storage.k8s.io/requests.storage":       "7Gi",
	"requests.memory": "576Mi", "limits.memory": "768Mi", "requests.cpu": "300m", "limits.cpu": "750m",
}

// authQuotaHeadroom blocks unless the auth-baseline quota has room for the
// restore.
func (h *harness) authQuotaHeadroom(ctx context.Context, r *report) bool {
	q, err := h.k.cs.CoreV1().ResourceQuotas(nsAuth).Get(ctx, "auth-baseline", metav1.GetOptions{})
	if err != nil {
		r.block("precondition: read ResourceQuota %s/auth-baseline: %v", nsAuth, err)
		return false
	}
	names := make([]string, 0, len(authQuotaNeed))
	for n := range authQuotaNeed {
		names = append(names, string(n))
	}
	sort.Strings(names)
	var short []string
	for _, n := range names {
		need := resource.MustParse(authQuotaNeed[corev1.ResourceName(n)])
		hard, ok := q.Status.Hard[corev1.ResourceName(n)]
		if !ok {
			continue // not limited
		}
		used := q.Status.Used[corev1.ResourceName(n)]
		free := hard.DeepCopy()
		free.Sub(used)
		if free.Cmp(need) < 0 {
			short = append(short, fmt.Sprintf("%s (free %s, need %s)", n, free.String(), need.String()))
		}
	}
	if len(short) > 0 {
		r.block("precondition: quota %s/auth-baseline has no room for the restore: %s", nsAuth, strings.Join(short, ", "))
		return false
	}
	r.logf("precondition: quota %s/auth-baseline has room for one restore instance", nsAuth)
	return true
}

// runAR — "auth database restore".
func (h *harness) runAR(ctx context.Context, r *report) {
	st, ok := h.clusterPreconditionsIn(ctx, r, nsAuth, authCluster, authWALBase, authWALKeyRE)
	if !ok {
		return
	}
	backup, ok := h.latestBackupIn(ctx, r, nsAuth, authCluster, st.Created)
	if !ok {
		return
	}
	if !h.authQuotaHeadroom(ctx, r) {
		return
	}

	// Step 2.
	f1, err := h.authFingerprint(ctx, r, nsAuth, st.Primary)
	if err != nil {
		r.block("precondition: fingerprint the source: %v", err)
		return
	}
	r.logf("step 2: F1 on %s: %v", st.Primary, f1)

	// Step 3.
	pos0, err := h.walPosition(ctx, r, nsAuth, st.Primary)
	if err != nil {
		r.fail("step 3: read the primary's clock: %v", err)
		return
	}
	if !pos0.Now.After(backup) {
		r.fail("step 3: the primary's clock (%s) is not after the base backup's stoppedAt (%s)", pos0.Now.Format(time.RFC3339Nano), backup.Format(time.RFC3339))
		return
	}
	T := pos0.Now.Add(3 * time.Second).Truncate(time.Second)
	if T.Before(pos0.Now.Add(3 * time.Second)) {
		T = T.Add(time.Second)
	}
	if !h.clockPast(ctx, r, nsAuth, st.Primary, T) {
		r.fail("step 3: the primary's clock did not pass T=%s within %s", T.Format(time.RFC3339), clockWait)
		return
	}
	r.logf("step 3: T=%s; the primary's clock is past T", T.Format(time.RFC3339))

	// Step 4.
	xid, err := h.psqlIn(ctx, r, nsAuth, st.Primary, authDB, "SELECT pg_current_xact_id()")
	if err != nil || len(xid) != 1 {
		r.fail("step 4: commit an empty transaction after T: %v %q", err, xid)
		return
	}
	r.logf("step 4: empty transaction %s committed after T (no row written)", xid[0])

	// Step 5.
	f2, err := h.authFingerprint(ctx, r, nsAuth, st.Primary)
	if err != nil {
		r.fail("step 5: fingerprint the source again: %v", err)
		return
	}
	if d := fingerprintDiff(f1, f2); len(d) > 0 {
		r.block("auth data changed across T in %v, so the state at T is not known; rerun when auth is quiet", d)
		return
	}
	r.logf("step 5: F2 equals F1; no fingerprinted table changed across T")

	// Step 6.
	pos1, err := h.walPosition(ctx, r, nsAuth, st.Primary)
	if err != nil {
		r.fail("step 6: read WAL position: %v", err)
		return
	}
	if !h.archiveAndCheckNS(ctx, r, nsAuth, authWALBase, st.Primary, "AR post-T commit archived", pos1.Segment) {
		r.fail("step 6: the segment holding the post-T commit was not archived")
		return
	}

	// Steps 7-8.
	h.restoreAuth(ctx, r, st, T, pos1.Now, f1)
	r.limit("%s", "authdb is restored and read with SQL over the restored pod's local socket as postgres; auth-service was not pointed at the restore, so this does not prove logins work on it. "+
		"The fingerprint covers "+strings.Join(authFingerprintTables, ", ")+"; session, token, idempotency, job and audit tables are not compared. "+
		"Does not prove a restore to a rebuilt cluster (Gate 16/29) or the DR runbook order (not written). "+
		"The source received two WAL switches and one empty transaction; no row was written to production authdb")
}

func (h *harness) authRestoreName() string { return "auth-restore-" + strings.ToLower(h.nonce) }

func (h *harness) restoreAuth(ctx context.Context, r *report, src clusterState, T, after time.Time, want map[string]string) {
	name := h.authRestoreName()
	store := name + "-source"
	secret := name + "-b2"
	id, key, err := restoreKey()
	if err != nil {
		r.block("%v", err)
		return
	}
	labels := map[string]string{"veridex.io/check": "G14-AR", "veridex.io/run-nonce": h.nonce}

	defer h.cleanupRestore(context.WithoutCancel(ctx), r, nsAuth, name, store, secret)

	sec := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: secret, Namespace: nsAuth, Labels: labels},
		Type:       corev1.SecretTypeOpaque,
		StringData: map[string]string{"ACCESS_KEY_ID": id, "ACCESS_SECRET_KEY": key},
	}
	if _, err := h.k.cs.CoreV1().Secrets(nsAuth).Create(ctx, sec, metav1.CreateOptions{}); err != nil {
		r.fail("create restore-key Secret: %v", err)
		return
	}
	r.logf("created Secret %s/%s holding the read-only restore key (values not recorded)", nsAuth, secret)
	if _, err := h.k.dyn.Resource(gvrObjectStore).Namespace(nsAuth).Create(ctx, restoreObjectStore(nsAuth, store, secret, authDestPath, labels), metav1.CreateOptions{}); err != nil {
		r.fail("create restore ObjectStore: %v", err)
		return
	}
	r.logf("created ObjectStore %s/%s -> %s (restore key only)", nsAuth, store, authDestPath)

	target := T.UTC().Format(time.RFC3339)
	created := h.now()
	if _, err := h.k.dyn.Resource(gvrCluster).Namespace(nsAuth).Create(ctx, restoreCluster(name, store, src.Image, target, labels, authRestore), metav1.CreateOptions{}); err != nil {
		r.fail("create restore Cluster: %v", err)
		return
	}
	r.logf("created Cluster %s/%s: bootstrap.recovery from %s, serverName %s, targetTime %s, pods labelled %s=true", nsAuth, name, store, authCluster, target, restoreDrillLabel)

	var st clusterState
	ready := false
	for h.now().Sub(created) < restoreWindow {
		st, err = h.readClusterIn(ctx, nsAuth, name)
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

	p, err := h.k.cs.CoreV1().Pods(nsAuth).Get(ctx, pod, metav1.GetOptions{})
	if err != nil {
		r.fail("read restored instance pod: %v", err)
		return
	}
	r.assert("restored instance pod carries the restore-drill label", p.Labels[restoreDrillLabel] == "true", "%s=%q", restoreDrillLabel, p.Labels[restoreDrillLabel])

	lines, err := h.psqlIn(ctx, r, nsAuth, pod, "postgres", "SELECT pg_is_in_recovery()")
	if err != nil {
		r.fail("read restored instance state: %v", err)
		return
	}
	r.assert("restored instance promoted (not in recovery)", len(lines) == 1 && lines[0] == "f", "pg_is_in_recovery=%v", lines)

	got, err := h.authFingerprint(ctx, r, nsAuth, pod)
	if err != nil {
		r.fail("fingerprint the restore: %v", err)
		return
	}
	tables := append([]string(nil), authFingerprintTables...)
	sort.Strings(tables)
	for _, t := range tables {
		r.assert("restored "+t+" equals the source at T", got[t] == want[t], "restored=%s source=%s", got[t], want[t])
	}

	hist, err := h.psqlIn(ctx, r, nsAuth, pod, "postgres",
		`SELECT pg_read_file('pg_wal/' || name) FROM pg_ls_waldir() WHERE name ~ '^[0-9A-F]{8}\.history$' ORDER BY name DESC LIMIT 1`)
	if err != nil {
		r.fail("read the restored timeline history: %v", err)
		return
	}
	verb, stop, err := recoveryStop(hist)
	if err != nil {
		r.fail("%v", err)
		return
	}
	r.assert("recovery stopped at the target time, not at the end of the archive", verb == "before" && stop.After(T) && !stop.After(after),
		"history: %s %s; want before a commit in (T=%s, %s]", verb, stop.UTC().Format(time.RFC3339Nano), T.UTC().Format(time.RFC3339), after.UTC().Format(time.RFC3339Nano))
	h.assertRestoreKeyOnly(ctx, r, nsAuth, name, store, secret)
}
