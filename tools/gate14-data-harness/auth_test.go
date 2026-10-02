package main

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func runARWorld(t *testing.T, w *world, classes map[string]bool) (*harness, *report) {
	t.Helper()
	t.Setenv(envB2KeyID, sentinelID)
	t.Setenv(envB2KeyBody, sentinelSK)
	h := w.build()
	h.image = "" // ar runs no worker
	rs := h.runAll(context.Background(), []string{"ar"}, classes)
	if len(rs) != 1 || rs[0].Check != "G14-AR" {
		t.Fatalf("reports %v", results(rs))
	}
	return h, rs[0]
}

// A statement that could change data in authdb: anything but the reads,
// pg_switch_wal and the one empty transaction.
var writeSQLRE = regexp.MustCompile(`(?i)\b(insert|update|delete|truncate|alter|drop|create|grant|revoke|copy|nextval|setval)\b`)

func TestARHappyPath(t *testing.T) {
	w := newWorld(t)
	h, r := runARWorld(t, w, allow("test-write", "create"))
	if r.Result() != "PASS" {
		t.Fatalf("G14-AR = %s: %s\n%s", r.Result(), r.Reason(), strings.Join(r.Log, "\n"))
	}

	cls := createdClusters(w)
	if len(cls) != 1 {
		t.Fatalf("created %d Clusters", len(cls))
	}
	cl := cls[0]
	if n := cl.GetName(); n != h.authRestoreName() || len(n) > 50 || strings.ToLower(n) != n {
		t.Errorf("restore Cluster named %q (%d chars)", n, len(n))
	}
	if cl.GetNamespace() != nsAuth {
		t.Errorf("restore Cluster in %s, want %s", cl.GetNamespace(), nsAuth)
	}
	for path, want := range map[string]string{
		"spec.bootstrap.recovery.database":                                    "authdb",
		"spec.bootstrap.recovery.owner":                                       "authuser",
		"spec.bootstrap.recovery.secret.name":                                 "auth-db-owner-credentials",
		"spec.storage.size":                                                   "5Gi",
		"spec.walStorage.size":                                                "2Gi",
		"spec.storage.storageClass":                                           "longhorn-strict-local",
		"spec.externalClusters.0.plugin.parameters.serverName":                "auth",
		"spec.externalClusters.0.plugin.parameters.barmanObjectName":          h.authRestoreName() + "-source",
		"spec.bootstrap.recovery.recoveryTarget.targetTime":                   "2026-09-24T12:00:03Z",
		"spec.inheritedMetadata.labels.veridex\\.io/restore-drill":            "true",
		"metadata.labels.veridex\\.io/check":                                  "G14-AR",
		"metadata.namespace":                                                  nsAuth,
		"spec.imageName":                                                      "ghcr.io/cloudnative-pg/postgresql:18.6@sha256:x",
		"spec.postgresql.pg_hba.0":                                            "hostnossl all all all reject",
		"spec.externalClusters.0.plugin.name":                                 "barman-cloud.cloudnative-pg.io",
		"spec.bootstrap.recovery.source":                                      "origin",
		"spec.affinity.nodeSelector.node\\.longhorn\\.io/create-default-disk": "true",
	} {
		if got := nested(cl.Object, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	if _, has := cl.Object["spec"].(map[string]any)["plugins"]; has {
		t.Error("restore Cluster archives WAL somewhere (spec.plugins set)")
	}

	// The ObjectStore reads the auth archive with the restore key.
	for _, a := range w.dyn.Actions() {
		if a.GetVerb() == "create" && a.GetResource().Resource == "objectstores" {
			if a.GetNamespace() != nsAuth {
				t.Errorf("ObjectStore created in %s", a.GetNamespace())
			}
		}
	}

	// No worker Job, and every exec was in veridex-auth.
	if len(w.jobsCreated) != 0 {
		t.Errorf("worker Jobs created: %v", w.jobsCreated)
	}
	for i, ns := range w.execNS {
		if ns != nsAuth {
			t.Errorf("exec in %s: %s", ns, w.execSQL[i])
		}
	}
	// Nothing but reads, pg_switch_wal and the empty transaction ran on
	// the source primary.
	commits := 0
	for _, sql := range w.execSQL {
		if writeSQLRE.MatchString(sql) {
			t.Errorf("a writing statement was run: %s", sql)
		}
		if strings.Contains(sql, "pg_current_xact_id") {
			commits++
		}
	}
	if commits != 1 {
		t.Errorf("%d empty transactions, want exactly 1", commits)
	}

	// Cleanup removed exactly the restore's PVs, volumes, store and key,
	// in veridex-auth; nothing in veridex-database was touched.
	if len(w.deletedPVs) != 2 || len(w.deletedLH) != 2 {
		t.Errorf("deleted PVs %v, Longhorn volumes %v", w.deletedPVs, w.deletedLH)
	}
	for _, pv := range w.deletedPVs {
		if !strings.HasPrefix(pv, "pvc-auth-restore-") {
			t.Errorf("deleted a PV that is not the restore's: %s", pv)
		}
	}
	ctx := context.Background()
	if _, err := w.cs.CoreV1().Secrets(nsAuth).Get(ctx, h.authRestoreName()+"-b2", metav1.GetOptions{}); err == nil {
		t.Error("restore-key Secret left in the cluster")
	}
	if l, _ := w.dyn.Resource(gvrObjectStore).Namespace(nsAuth).List(ctx, metav1.ListOptions{}); len(l.Items) != 0 {
		t.Error("restore ObjectStore left in the cluster")
	}
	if _, err := w.dyn.Resource(gvrCluster).Namespace(nsAuth).Get(ctx, h.authRestoreName(), metav1.GetOptions{}); err == nil {
		t.Error("restore Cluster left in the cluster")
	}
	if _, err := w.dyn.Resource(gvrCluster).Namespace(nsAuth).Get(ctx, "auth", metav1.GetOptions{}); err != nil {
		t.Errorf("the live auth Cluster is gone: %v", err)
	}
	for _, a := range append(w.dyn.Actions(), w.cs.Actions()...) {
		if a.GetVerb() == "delete" && a.GetNamespace() == nsDatabase {
			t.Errorf("deleted something in %s: %v", nsDatabase, a)
		}
	}

	cfg := config{kubeconfig: "/home/op/.kube/veridex-netcup-breakglass.yaml", outDir: "out", repoCommit: "abc", checks: []string{"ar"}, allow: allClasses}
	ev := evidenceFile(cfg, r, testNonce, 0, w.now())
	if strings.Contains(ev, sentinelID) || strings.Contains(ev, sentinelSK) {
		t.Fatal("evidence contains the restore key")
	}
	for _, want := range []string{"check: G14-AR", "result: PASS", "no row was written", "recovery stopped at the target time"} {
		if !strings.Contains(ev, want) {
			t.Errorf("evidence lacks %q", want)
		}
	}
}

func TestARFailsEachClause(t *testing.T) {
	for name, tc := range map[string]struct {
		set           func(w *world)
		want          string
		restoreMade   bool
		reasonContain string
	}{
		"a restored table differs":               {func(w *world) { w.arRestoreDiff = "role_permissions" }, "FAIL", true, "restored role_permissions"},
		"rbac_generation differs":                {func(w *world) { w.arRestoreDiff = "rbac_generation" }, "FAIL", true, "restored rbac_generation"},
		"recovery ran to the end of the archive": {func(w *world) { w.arHistoryRaw = "1\t0/3000000\tno recovery target specified\n" }, "FAIL", true, "targetTime stop"},
		"stop after T's commit (target ignored)": {func(w *world) { w.arStopOffset = time.Hour }, "FAIL", true, "recovery stopped at the target"},
		"stop at or before T":                    {func(w *world) { w.arStopOffset = -time.Second }, "FAIL", true, "recovery stopped at the target"},
		"stop verb after":                        {func(w *world) { w.arStopVerb = "after" }, "FAIL", true, "recovery stopped at the target"},
		"no history file":                        {func(w *world) { w.arHistoryRaw = "\n" }, "FAIL", true, "empty"},
		"restored instance still recovering":     {func(w *world) { w.trInRecovery = true }, "FAIL", true, "promoted"},
		"pods without the restore-drill label":   {func(w *world) { w.arNoLabel = true }, "FAIL", true, "restore-drill label"},
		"primary clock never passes T":           {func(w *world) { w.trClockStuck = true }, "FAIL", false, "clock"},
		"post-T segment never archived":          {func(w *world) { w.neverArchive = true }, "FAIL", false, "archived"},
		"archiver failures during the switch":    {func(w *world) { w.failedCountDelta = 1 }, "FAIL", false, "failed_count"},
		"auth data changed across T":             {func(w *world) { w.arSourceChanges = true }, "BLOCKED", false, "changed across T"},
		"no quota room for the restore PVCs":     {func(w *world) { w.arQuotaPVCsUsed = "7" }, "BLOCKED", false, "persistentvolumeclaims (free 1, need 2)"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			tc.set(w)
			_, r := runARWorld(t, w, allow("test-write", "create"))
			named := strings.Contains(r.Reason(), tc.reasonContain)
			for _, a := range r.Assertions {
				named = named || (!a.Pass && strings.Contains(a.Name, tc.reasonContain))
			}
			if r.Result() != tc.want || !named {
				t.Errorf("result %s (%s), want %s naming %q\n%s", r.Result(), r.Reason(), tc.want, tc.reasonContain, strings.Join(r.Log, "\n"))
			}
			if made := len(createdClusters(w)) > 0; made != tc.restoreMade {
				t.Errorf("restore Cluster created = %t, want %t", made, tc.restoreMade)
			}
			if tc.restoreMade && len(w.deletedPVs) != 2 {
				t.Errorf("a failed restore was not cleaned up: deleted PVs %v", w.deletedPVs)
			}
		})
	}
}

func TestARBlocksWithoutAuthorizationKeyOrRightCluster(t *testing.T) {
	for _, classes := range []map[string]bool{allow("test-write"), allow("create")} {
		w := newWorld(t)
		_, r := runARWorld(t, w, classes)
		if r.Result() != "BLOCKED" || len(createdClusters(w)) != 0 || len(w.execSQL) != 0 {
			t.Errorf("classes %v: %s, clusters %d, execs %v", classes, r.Result(), len(createdClusters(w)), w.execSQL)
		}
	}

	w := newWorld(t)
	h := w.build()
	h.b2 = nil // no restore key in the environment
	rs := h.runAll(context.Background(), []string{"ar"}, allClasses)
	if rs[0].Result() != "BLOCKED" || len(createdClusters(w)) != 0 || len(w.execSQL) != 0 {
		t.Errorf("without the restore key: %s", rs[0].Result())
	}

	w = newWorld(t)
	w.uid = "00000000-0000-0000-0000-000000000000"
	_, r := runARWorld(t, w, allClasses)
	if r.Result() != "FAIL" || len(createdClusters(w)) != 0 || len(w.execSQL) != 0 {
		t.Errorf("wrong cluster: %s", r.Result())
	}
}

func TestARFlags(t *testing.T) {
	cfg, err := parseFlags([]string{"-kubeconfig", "k", "-out", "o", "-repo-commit", "c", "-checks", "ar"})
	if err != nil {
		t.Fatalf("ar alone without -image refused: %v", err)
	}
	if len(cfg.checks) != 1 || cfg.checks[0] != "ar" || !needsB2(cfg.checks) {
		t.Errorf("cfg %+v", cfg)
	}
	if _, err := parseFlags([]string{"-kubeconfig", "k", "-out", "o", "-repo-commit", "c", "-checks", "ar,c1"}); err == nil {
		t.Error("c1 without -image accepted")
	}
}

func TestRecoveryStop(t *testing.T) {
	for in, want := range map[string]string{
		"2\t0/9000000\tbefore 2026-10-01 18:00:05.123456+00": "before 2026-10-01T18:00:05.123456Z",
		"2\t0/9000000\tbefore 2026-10-01 18:00:05+00":        "before 2026-10-01T18:00:05Z",
		"2\t0/9000000\tbefore 2026-10-01 23:30:05.5+05:30":   "before 2026-10-01T18:00:05.5Z",
		"3\t1/A000000\tafter 2026-10-01 18:00:05.000001+00":  "after 2026-10-01T18:00:05.000001Z",
		"2\t0/9000000\tno recovery target specified":         "",
		"2\t0/9000000\tbefore LSN 0/9000000":                 "",
		"2\t0/9000000\tbefore transaction 777":               "",
		"garbage":                                            "",
		"2\t0/9000000\tat restore point \"x\"":               "",
	} {
		verb, ts, err := recoveryStop([]string{"1\t0/3000000\tno recovery target specified", in})
		got := ""
		if err == nil {
			got = verb + " " + ts.UTC().Format(time.RFC3339Nano)
		}
		if got != want {
			t.Errorf("%q: got %q (%v), want %q", in, got, err, want)
		}
	}
	if _, _, err := recoveryStop(nil); err == nil {
		t.Error("empty history accepted")
	}
}
