package main

import (
	"context"
	"strings"
	"testing"

	batchv1 "k8s.io/api/batch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	k8stesting "k8s.io/client-go/testing"
)

const testTemporalImage = "ghcr.io/caribrefresh-source/gate14-temporal-worker@sha256:" + "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"

func runTRWorld(t *testing.T, w *world, classes map[string]bool) (*harness, *report) {
	t.Helper()
	t.Setenv(envB2KeyID, sentinelID)
	t.Setenv(envB2KeyBody, sentinelSK)
	h := w.build()
	h.temporalImage = testTemporalImage
	rs := h.runAll(context.Background(), []string{"tr"}, classes)
	if len(rs) != 1 || rs[0].Check != "G14-TR" {
		t.Fatalf("reports %v", results(rs))
	}
	return h, rs[0]
}

// createdClusters returns the Cluster objects the harness created.
func createdClusters(w *world) []*unstructured.Unstructured {
	var out []*unstructured.Unstructured
	for _, a := range w.dyn.Actions() {
		if c, ok := a.(k8stesting.CreateAction); ok && a.GetResource().Resource == "clusters" {
			out = append(out, c.GetObject().(*unstructured.Unstructured))
		}
	}
	return out
}

func TestTRHappyPath(t *testing.T) {
	w := newWorld(t)
	h, r := runTRWorld(t, w, allClasses)
	if r.Result() != "PASS" {
		t.Fatalf("G14-TR = %s: %s\n%s", r.Result(), r.Reason(), strings.Join(r.Log, "\n"))
	}

	// The restore Cluster is the temporal archive's, to T, at the temporal
	// Cluster's sizes and owner.
	cls := createdClusters(w)
	if len(cls) != 1 {
		t.Fatalf("created %d Clusters", len(cls))
	}
	cl := cls[0]
	if cl.GetName() != h.temporalRestoreName() || !strings.HasPrefix(cl.GetName(), "temporal-restore-") {
		t.Errorf("restore Cluster named %s", cl.GetName())
	}
	// CloudNativePG v1.30.0's webhook refuses Cluster names over 50
	// characters or that are not DNS-1035 labels (validateName).
	if n := cl.GetName(); len(n) > 50 || strings.ToLower(n) != n {
		t.Errorf("restore Cluster name %q (%d chars) would be refused by CloudNativePG", n, len(n))
	}
	for path, want := range map[string]string{
		"spec.bootstrap.recovery.database":                           "temporal",
		"spec.bootstrap.recovery.owner":                              "temporal",
		"spec.bootstrap.recovery.secret.name":                        "temporal-credentials",
		"spec.storage.size":                                          "10Gi",
		"spec.walStorage.size":                                       "2Gi",
		"spec.externalClusters.0.plugin.parameters.serverName":       "temporal",
		"spec.externalClusters.0.plugin.parameters.barmanObjectName": h.temporalRestoreName() + "-source",
		"spec.bootstrap.recovery.recoveryTarget.targetTime":          "2026-09-24T12:00:03Z",
		"spec.imageName":                                             "ghcr.io/cloudnative-pg/postgresql:18.6@sha256:x",
		"metadata.labels.veridex\\.io/check":                         "G14-TR",
	} {
		if got := nested(cl.Object, path); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	if _, has := cl.Object["spec"].(map[string]any)["plugins"]; has {
		t.Error("restore Cluster archives WAL somewhere (spec.plugins set)")
	}

	// Both marker Jobs ran the Temporal worker as its own identity in
	// veridex-messaging, with only the Temporal CA mounted.
	jobs, _ := w.cs.BatchV1().Jobs(nsMessaging).List(context.Background(), metav1.ListOptions{})
	markerJobs := 0
	for _, a := range w.cs.Actions() {
		c, ok := a.(k8stesting.CreateAction)
		if !ok || a.GetResource().Resource != "jobs" {
			continue
		}
		j := c.GetObject().(*batchv1.Job)
		if j.Labels["veridex.io/check"] != "TR" {
			t.Errorf("unexpected Job %s", j.Name)
			continue
		}
		markerJobs++
		ps := j.Spec.Template.Spec
		if j.Namespace != nsMessaging || ps.ServiceAccountName != "gate14-temporal-verify" || *ps.AutomountServiceAccountToken ||
			ps.Containers[0].Image != testTemporalImage || ps.Volumes[0].Secret.SecretName != "temporal-frontend-tls" ||
			len(ps.Volumes[0].Secret.Items) != 1 || ps.Volumes[0].Secret.Items[0].Key != "ca.crt" || ps.Containers[0].Args[0] != "marker" {
			t.Errorf("marker Job %s has the wrong shape: ns=%s sa=%s image=%s args=%v", j.Name, j.Namespace, ps.ServiceAccountName, ps.Containers[0].Image, ps.Containers[0].Args)
		}
	}
	if markerJobs != 2 {
		t.Errorf("%d marker Jobs, want 2", markerJobs)
	}
	if len(jobs.Items) != 0 {
		t.Errorf("marker Jobs left behind: %d", len(jobs.Items))
	}

	// Cleanup removed exactly the restore's PVs, volumes, store and key.
	if len(w.deletedPVs) != 2 || len(w.deletedLH) != 2 {
		t.Errorf("deleted PVs %v, Longhorn volumes %v", w.deletedPVs, w.deletedLH)
	}
	for _, pv := range w.deletedPVs {
		if !strings.HasPrefix(pv, "pvc-temporal-restore-") {
			t.Errorf("deleted a PV that is not the restore's: %s", pv)
		}
	}
	if _, err := w.cs.CoreV1().Secrets(nsDatabase).Get(context.Background(), h.temporalRestoreName()+"-b2", metav1.GetOptions{}); err == nil {
		t.Error("restore-key Secret left in the cluster")
	}
	if l, _ := w.dyn.Resource(gvrObjectStore).Namespace(nsDatabase).List(context.Background(), metav1.ListOptions{}); len(l.Items) != 0 {
		t.Error("restore ObjectStore left in the cluster")
	}

	cfg := config{kubeconfig: "/home/op/.kube/veridex-netcup-breakglass.yaml", temporalImage: testTemporalImage, outDir: "out", repoCommit: "abc", checks: []string{"tr"}, allow: allClasses}
	ev := evidenceFile(cfg, r, testNonce, 0, w.now())
	if strings.Contains(ev, sentinelID) || strings.Contains(ev, sentinelSK) {
		t.Fatal("evidence contains the restore key")
	}
	for _, want := range []string{"check: G14-TR", "result: PASS", "-temporal-image " + testTemporalImage, "Temporal Server was pointed", "same target time"} {
		if !strings.Contains(ev, want) {
			t.Errorf("evidence lacks %q", want)
		}
	}
	if strings.Contains(ev, " -image ") {
		t.Error("evidence names a data-worker image that was not used")
	}
}

func nested(obj map[string]any, path string) string {
	parts := strings.Split(strings.ReplaceAll(path, "\\.", "\x00"), ".")
	var cur any = obj
	for _, p := range parts {
		p = strings.ReplaceAll(p, "\x00", ".")
		switch c := cur.(type) {
		case map[string]any:
			cur = c[p]
		case []any:
			if p != "0" || len(c) == 0 {
				return ""
			}
			cur = c[0]
		default:
			return ""
		}
	}
	s, _ := cur.(string)
	return s
}

func TestTRFailsEachClause(t *testing.T) {
	for name, tc := range map[string]struct {
		set           func(w *world)
		want          string
		restoreMade   bool
		reasonContain string
	}{
		"B in the restore (target ignored)":   {func(w *world) { w.trRestoreHasB = true }, "FAIL", true, "marker B absent"},
		"A missing from the restore":          {func(w *world) { w.trRestoreLacksA = true }, "FAIL", true, "marker A present"},
		"restored instance still recovering":  {func(w *world) { w.trInRecovery = true }, "FAIL", true, "promoted"},
		"visibility schema differs":           {func(w *world) { w.trSchemaDiff = true }, "FAIL", true, "temporal_visibility"},
		"marker over unverified TLS":          {func(w *world) { w.trTLS = false }, "FAIL", false, "TLS"},
		"marker A not persisted on source":    {func(w *world) { w.trNotPersisted = "A" }, "FAIL", false, "marker A persisted"},
		"marker B not persisted on source":    {func(w *world) { w.trNotPersisted = "B" }, "FAIL", false, "marker B persisted"},
		"primary clock never passes T":        {func(w *world) { w.trClockStuck = true }, "FAIL", false, "clock"},
		"marker A's segment never archived":   {func(w *world) { w.neverArchive = true }, "FAIL", false, "archived"},
		"archiver failures during the switch": {func(w *world) { w.failedCountDelta = 1 }, "FAIL", false, "failed_count"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			tc.set(w)
			_, r := runTRWorld(t, w, allClasses)
			// The clause that broke is either the reason or a failed assertion.
			named := strings.Contains(r.Reason(), tc.reasonContain)
			for _, a := range r.Assertions {
				named = named || (!a.Pass && strings.Contains(a.Name, tc.reasonContain))
			}
			if r.Result() != tc.want || !named {
				t.Errorf("result %s (%s), want %s naming %q", r.Result(), r.Reason(), tc.want, tc.reasonContain)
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

func TestTRBlocksWithoutAuthorizationOrImage(t *testing.T) {
	w := newWorld(t)
	_, r := runTRWorld(t, w, allow("test-write"))
	if r.Result() != "BLOCKED" || len(w.jobsCreated) != 0 || len(createdClusters(w)) != 0 {
		t.Errorf("without create: %s, jobs %v", r.Result(), w.jobsCreated)
	}

	w = newWorld(t)
	h := w.build()
	rs := h.runAll(context.Background(), []string{"tr"}, allClasses) // no temporal image
	if rs[0].Result() != "BLOCKED" || len(w.jobsCreated) != 0 {
		t.Errorf("without -temporal-image: %s, jobs %v", rs[0].Result(), w.jobsCreated)
	}

	w = newWorld(t)
	w.uid = "00000000-0000-0000-0000-000000000000"
	_, r = runTRWorld(t, w, allClasses)
	if r.Result() != "FAIL" || len(w.jobsCreated) != 0 || len(createdClusters(w)) != 0 {
		t.Errorf("wrong cluster: %s, jobs %v", r.Result(), w.jobsCreated)
	}
}

func TestTRFlags(t *testing.T) {
	base := []string{"-kubeconfig", "k", "-out", "o", "-repo-commit", "c", "-checks", "tr"}
	cfg, err := parseFlags(append(base, "-temporal-image", testTemporalImage))
	if err != nil {
		t.Fatalf("tr alone without -image refused: %v", err)
	}
	if cfg.temporalImage != testTemporalImage || len(cfg.checks) != 1 {
		t.Errorf("cfg %+v", cfg)
	}
	for name, args := range map[string][]string{
		"tr without -temporal-image": base,
		"temporal image by tag":      append(append([]string{}, base...), "-temporal-image", "ghcr.io/x/gate14-temporal-worker:latest"),
		"data image as temporal":     append(append([]string{}, base...), "-temporal-image", testImage),
		"c1 without -image":          {"-kubeconfig", "k", "-out", "o", "-repo-commit", "c", "-checks", "c1,tr", "-temporal-image", testTemporalImage},
	} {
		if _, err := parseFlags(args); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
