package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"
)

const (
	testImage  = "ghcr.io/caribrefresh-source/gate14-data-worker@sha256:" + "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	testNonce  = "20260924T120000Z-0a1b2c3d"
	sentinelID = "SENTINEL-KEY-ID-must-not-appear"
	sentinelSK = "SENTINEL-SECRET-must-not-appear"
	walA       = "000000010000000000000010"
	walB       = "000000010000000000000011"
	walC1      = "00000001000000000000000F"
)

// world is a scripted cluster: every knob a test turns to break one clause.
type world struct {
	mu sync.Mutex
	t  *testing.T

	clock time.Time

	uid              string
	pgTLSVerified    bool
	archivedAfter    int // B2 polls before a switched segment appears
	neverArchive     bool
	failedCountDelta int64
	restoreHasB      bool
	restoreCount     int64
	redisSurvives    int
	redisReplace     bool
	pgMD5After       string
	bumpRestart      bool
	natsPass         bool

	// E5
	e5Lines        []string // what the followed worker log shows
	e5OldLeader    string   // the leader the worker measured
	e5Pass         bool
	e5AckedAfter   int
	e5TLS          bool
	natsNotReady   string // a NATS pod that is not Ready
	natsNoReplace  bool   // the StatefulSet does not recreate a deleted pod
	natsDeleted    []string
	natsDeleteOpts []metav1.DeleteOptions
	follows        int

	// TR
	trTLS           bool
	trNotPersisted  string // marker tag whose source rows are missing
	trClockStuck    bool
	trRestoreLacksA bool
	trRestoreHasB   bool
	trInRecovery    bool
	trSchemaDiff    bool
	walPositions    int

	// AR
	arSourceChanges bool          // the second source fingerprint differs
	arRestoreDiff   string        // table whose restored fingerprint differs
	arNoLabel       bool          // CloudNativePG did not pass the pod labels on
	arStopVerb      string        // timeline history verb (default "before")
	arStopOffset    time.Duration // stop time minus T (default 500ms)
	arHistoryRaw    string        // replaces the whole history output
	arT             time.Time     // the T clockPast was asked about
	arSourceFPs     int
	arQuotaPVCsUsed string // persistentvolumeclaims used (default "6", live 2026-10-01)
	execNS          []string
	execSQL         []string

	switches     int
	polls        map[string]int
	archived     map[string]bool
	jobsCreated  []string
	deletedPVs   []string
	deletedLH    []string
	fingerprints int

	cs  *fake.Clientset
	dyn *dynamicfake.FakeDynamicClient
}

func newWorld(t *testing.T) *world {
	return &world{
		t: t, clock: time.Date(2026, 9, 24, 12, 0, 0, 0, time.UTC),
		uid: ledgerKubeSystemUID, pgTLSVerified: true, archivedAfter: 1,
		restoreCount: 3, redisReplace: true, pgMD5After: "", natsPass: true,
		e5Lines: []string{"startup noise", "G14E5LEADER nats-1"}, e5OldLeader: "nats-1", e5Pass: true, e5AckedAfter: 1200, e5TLS: true,
		trTLS: true,
		polls: map[string]int{}, archived: map[string]bool{},
	}
}

func (w *world) now() time.Time { w.mu.Lock(); defer w.mu.Unlock(); return w.clock }
func (w *world) sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	w.mu.Lock()
	w.clock = w.clock.Add(d)
	w.mu.Unlock()
	return nil
}

func ready(name, ns, node string, uid types.UID, labels map[string]string) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns, UID: uid, Labels: labels},
		Spec:       corev1.PodSpec{NodeName: node},
		Status: corev1.PodStatus{
			Phase:             corev1.PodRunning,
			Conditions:        []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}},
			ContainerStatuses: []corev1.ContainerStatus{{Name: "main", RestartCount: 0}},
		},
	}
}

func mainClusterObj() *unstructured.Unstructured {
	u := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "postgresql.cnpg.io/v1", "kind": "Cluster",
		"metadata": map[string]any{"name": "main", "namespace": nsDatabase, "creationTimestamp": "2026-09-22T23:00:00Z"},
		"spec":     map[string]any{"instances": int64(3), "imageName": "ghcr.io/cloudnative-pg/postgresql:18.6@sha256:x"},
		"status": map[string]any{"readyInstances": int64(3), "currentPrimary": "main-1", "phase": "Cluster in healthy state",
			"conditions": []any{
				map[string]any{"type": "Ready", "status": "True"},
				map[string]any{"type": "ContinuousArchiving", "status": "True"},
			}},
	}}
	return u
}

func backupObj() *unstructured.Unstructured {
	return backupOf("main", "main-nightly-1")
}

func backupOf(cluster, name string) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "postgresql.cnpg.io/v1", "kind": "Backup",
		"metadata": map[string]any{"name": name, "namespace": nsDatabase},
		"spec":     map[string]any{"cluster": map[string]any{"name": cluster}},
		"status":   map[string]any{"phase": "completed", "startedAt": "2026-09-24T02:30:00Z", "stoppedAt": "2026-09-24T02:31:00Z"},
	}}
}

func authClusterObj() *unstructured.Unstructured {
	u := mainClusterObj()
	u.SetName("auth")
	u.SetNamespace(nsAuth)
	unstructured.SetNestedField(u.Object, "auth-1", "status", "currentPrimary")
	return u
}

// authQuota is veridex-auth's auth-baseline quota with the hard limits of
// 00-baseline.yaml and the usage read live on 2026-10-01 (read-only kubectl).
func authQuota(pvcsUsed string) *corev1.ResourceQuota {
	if pvcsUsed == "" {
		pvcsUsed = "6"
	}
	rl := func(kv ...string) corev1.ResourceList {
		l := corev1.ResourceList{}
		for i := 0; i < len(kv); i += 2 {
			l[corev1.ResourceName(kv[i])] = resource.MustParse(kv[i+1])
		}
		return l
	}
	lsl := "longhorn-strict-local.storageclass.storage.k8s.io/"
	return &corev1.ResourceQuota{
		ObjectMeta: metav1.ObjectMeta{Name: "auth-baseline", Namespace: nsAuth},
		Status: corev1.ResourceQuotaStatus{
			Hard: rl("count/pods", "16", "persistentvolumeclaims", "8", "requests.storage", "40Gi", lsl+"persistentvolumeclaims", "8",
				lsl+"requests.storage", "40Gi", "requests.cpu", "2500m", "limits.cpu", "10", "requests.memory", "4Gi", "limits.memory", "7Gi"),
			Used: rl("count/pods", "14", "persistentvolumeclaims", pvcsUsed, "requests.storage", "21Gi", lsl+"persistentvolumeclaims", pvcsUsed,
				lsl+"requests.storage", "21Gi", "requests.cpu", "1150m", "limits.cpu", "5750m", "requests.memory", "2176Mi", "limits.memory", "3520Mi"),
		},
	}
}

func authBackupObj() *unstructured.Unstructured {
	b := backupOf("auth", "auth-nightly-1")
	b.SetNamespace(nsAuth)
	return b
}

func temporalClusterObj() *unstructured.Unstructured {
	u := mainClusterObj()
	u.SetName("temporal")
	unstructured.SetNestedField(u.Object, "temporal-2", "status", "currentPrimary")
	return u
}

// build wires the fakes and returns a harness over them.
func (w *world) build() *harness {
	three := int32(3)
	w.cs = fake.NewSimpleClientset(
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "kube-system", UID: types.UID(w.uid)}},
		&appsv1.StatefulSet{ObjectMeta: metav1.ObjectMeta{Name: "nats", Namespace: nsMessaging}, Spec: appsv1.StatefulSetSpec{Replicas: &three}, Status: appsv1.StatefulSetStatus{ReadyReplicas: 3}},
		ready("main-1", nsDatabase, "veridex-agent-1", "u-main-1", nil),
		ready("temporal-2", nsDatabase, "veridex-agent-2", "u-temporal-2", nil),
		ready("auth-1", nsAuth, "veridex-agent-3", "u-auth-1", nil),
		ready("redis-cache-a", nsDerived, "veridex-agent-1", "u-redis-a", map[string]string{"app.kubernetes.io/name": "redis-cache"}),
	)
	scheme := runtime.NewScheme()
	for i := range 3 {
		name := fmt.Sprintf("nats-%d", i)
		p := ready(name, nsMessaging, fmt.Sprintf("veridex-agent-%d", i+1), types.UID("u-"+name), natsLabels())
		if name == w.natsNotReady {
			p.Status.Conditions[0].Status = corev1.ConditionFalse
		}
		w.cs.Tracker().Add(p)
	}
	w.cs.Tracker().Add(authQuota(w.arQuotaPVCsUsed))
	w.dyn = dynamicfake.NewSimpleDynamicClientWithCustomListKinds(scheme, map[schema.GroupVersionResource]string{
		gvrCluster: "ClusterList", gvrBackup: "BackupList", gvrObjectStore: "ObjectStoreList", gvrLHVolume: "VolumeList",
	}, mainClusterObj(), backupObj(), temporalClusterObj(), backupOf("temporal", "temporal-nightly-1"), authClusterObj(), authBackupObj())

	// A Job "runs" at creation: it gets a pod and a Complete condition.
	w.cs.PrependReactor("create", "jobs", func(a k8stesting.Action) (bool, runtime.Object, error) {
		j := a.(k8stesting.CreateAction).GetObject().(*batchv1.Job)
		w.mu.Lock()
		w.jobsCreated = append(w.jobsCreated, j.Name)
		w.mu.Unlock()
		phase := corev1.PodSucceeded
		if j.Labels["veridex.io/check"] == "E5" {
			// E5's worker runs until the harness has deleted the leader.
			phase = corev1.PodRunning
		} else {
			j.Status.Conditions = []batchv1.JobCondition{{Type: batchv1.JobComplete, Status: corev1.ConditionTrue}}
		}
		pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: j.Name + "-pod", Namespace: j.Namespace,
			Labels: map[string]string{"batch.kubernetes.io/job-name": j.Name, "app.kubernetes.io/name": workerName}},
			Spec:   *j.Spec.Template.Spec.DeepCopy(),
			Status: corev1.PodStatus{Phase: phase}}
		w.cs.Tracker().Add(pod)
		return false, nil, nil
	})
	// Deleting the Redis pod brings up a replacement.
	w.cs.PrependReactor("delete", "pods", func(a k8stesting.Action) (bool, runtime.Object, error) {
		d := a.(k8stesting.DeleteAction)
		if d.GetNamespace() == nsDerived && w.redisReplace {
			w.cs.Tracker().Add(ready("redis-cache-b", nsDerived, "veridex-agent-2", "u-redis-b", map[string]string{"app.kubernetes.io/name": "redis-cache"}))
		}
		if d.GetNamespace() == nsMessaging && strings.HasPrefix(d.GetName(), "nats-") {
			w.natsDeleted = append(w.natsDeleted, d.GetName())
			if da, ok := a.(k8stesting.DeleteActionImpl); ok {
				w.natsDeleteOpts = append(w.natsDeleteOpts, da.DeleteOptions)
			}
			// The StatefulSet recreates the pod under a new UID, and the
			// worker, having measured the failover, finishes.
			w.cs.Tracker().Delete(corev1.SchemeGroupVersion.WithResource("pods"), nsMessaging, d.GetName())
			if !w.natsNoReplace {
				w.cs.Tracker().Add(ready(d.GetName(), nsMessaging, "veridex-agent-2", types.UID("u2-"+d.GetName()), natsLabels()))
			}
			w.completeE5()
			return true, nil, nil
		}
		return false, nil, nil
	})
	w.cs.PrependReactor("delete", "persistentvolumes", func(a k8stesting.Action) (bool, runtime.Object, error) {
		w.deletedPVs = append(w.deletedPVs, a.(k8stesting.DeleteAction).GetName())
		return false, nil, nil
	})
	// The restore Cluster becomes Ready; it gets data and WAL PVCs, PVs and
	// Longhorn volumes, which its deletion garbage-collects (PVCs only).
	w.dyn.PrependReactor("create", "clusters", func(a k8stesting.Action) (bool, runtime.Object, error) {
		u := a.(k8stesting.CreateAction).GetObject().(*unstructured.Unstructured)
		name, ns := u.GetName(), u.GetNamespace()
		unstructured.SetNestedField(u.Object, int64(1), "status", "readyInstances")
		unstructured.SetNestedSlice(u.Object, []any{map[string]any{"type": "Ready", "status": "True"}}, "status", "conditions")
		for _, suffix := range []string{"1", "1-wal"} {
			pvc := name + "-" + suffix
			pv := "pvc-" + pvc
			w.cs.Tracker().Add(&corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Name: pvc, Namespace: ns, Labels: map[string]string{"cnpg.io/cluster": name}}, Spec: corev1.PersistentVolumeClaimSpec{VolumeName: pv}})
			w.cs.Tracker().Add(&corev1.PersistentVolume{ObjectMeta: metav1.ObjectMeta{Name: pv}, Spec: corev1.PersistentVolumeSpec{ClaimRef: &corev1.ObjectReference{Namespace: ns, Name: pvc}}})
			w.dyn.Tracker().Add(&unstructured.Unstructured{Object: map[string]any{
				"apiVersion": "longhorn.io/v1beta2", "kind": "Volume",
				"metadata": map[string]any{"name": pv, "namespace": "longhorn-system"},
				"status":   map[string]any{"kubernetesStatus": map[string]any{"namespace": ns, "pvcName": pvc}},
			}})
		}
		// The instance pod, carrying spec.inheritedMetadata.labels as
		// CloudNativePG v1.30.0 does.
		podLabels := map[string]string{"cnpg.io/cluster": name}
		inherited, _, _ := unstructured.NestedStringMap(u.Object, "spec", "inheritedMetadata", "labels")
		for k, v := range inherited {
			if !w.arNoLabel {
				podLabels[k] = v
			}
		}
		w.cs.Tracker().Add(ready(name+"-1", ns, "veridex-agent-1", types.UID("u-"+name+"-1"), podLabels))
		return false, nil, nil
	})
	w.dyn.PrependReactor("delete", "clusters", func(a k8stesting.Action) (bool, runtime.Object, error) {
		name, ns := a.(k8stesting.DeleteAction).GetName(), a.GetNamespace()
		pvcs, _ := w.cs.CoreV1().PersistentVolumeClaims(ns).List(context.Background(), metav1.ListOptions{LabelSelector: "cnpg.io/cluster=" + name})
		for _, p := range pvcs.Items {
			w.cs.Tracker().Delete(corev1.SchemeGroupVersion.WithResource("persistentvolumeclaims"), ns, p.Name)
		}
		return false, nil, nil
	})
	w.dyn.PrependReactor("delete", "volumes", func(a k8stesting.Action) (bool, runtime.Object, error) {
		w.deletedLH = append(w.deletedLH, a.(k8stesting.DeleteAction).GetName())
		return false, nil, nil
	})

	k := &kube{cs: w.cs, dyn: w.dyn, host: "https://127.0.0.1:16443"}
	k.logs = func(ctx context.Context, ns, pod string) (string, error) {
		p, err := w.cs.CoreV1().Pods(ns).Get(ctx, pod, metav1.GetOptions{})
		if err != nil {
			return "", err
		}
		return w.workerLog(p.Spec.Containers[0].Args), nil
	}
	k.follow = func(ctx context.Context, ns, pod string) (<-chan string, error) {
		w.mu.Lock()
		w.follows++
		lines := append([]string(nil), w.e5Lines...)
		w.mu.Unlock()
		ch := make(chan string, len(lines))
		named := false
		for _, l := range lines {
			ch <- l
			named = named || strings.HasPrefix(l, e5LeaderPrefix)
		}
		close(ch)
		if !named {
			// A worker that never names a leader still ends.
			w.completeE5()
		}
		return ch, nil
	}
	k.exec = func(ctx context.Context, ns, pod, container string, cmd []string) (string, string, error) {
		sql := strings.Join(cmd, " ")
		w.mu.Lock()
		defer w.mu.Unlock()
		w.execNS = append(w.execNS, ns)
		w.execSQL = append(w.execSQL, sql)
		switch {
		case strings.Contains(sql, "string_agg(t::text"):
			restored := strings.Contains(pod, "restore")
			if !restored {
				w.arSourceFPs++
			}
			var out []string
			for _, tb := range authFingerprintTables {
				if !strings.Contains(sql, "FROM "+tb+" t") {
					continue
				}
				sum := fmt.Sprintf("%032x", len(tb))
				if (restored && w.arRestoreDiff == tb) || (!restored && w.arSourceChanges && w.arSourceFPs > 1 && tb == "users") {
					sum = strings.Repeat("f", 32)
				}
				out = append(out, fmt.Sprintf("%s=%d:%s", tb, len(tb), sum))
			}
			return strings.Join(out, "\n") + "\n", "", nil
		case strings.Contains(sql, "pg_current_xact_id"):
			return "777\n", "", nil
		case strings.Contains(sql, "pg_ls_waldir"):
			if w.arHistoryRaw != "" {
				return w.arHistoryRaw, "", nil
			}
			verb, off := w.arStopVerb, w.arStopOffset
			if verb == "" {
				verb = "before"
			}
			if off == 0 {
				off = 500 * time.Millisecond
			}
			return "1\t0/3000000\tno recovery target specified\n\n2\t0/9000000\t" + verb + " " + w.arT.Add(off).Format("2006-01-02 15:04:05.000000-07") + "\n", "", nil
		case strings.Contains(sql, "pg_switch_wal"):
			w.switches++
			return "0/10000000\n0\n", "", nil
		case strings.Contains(sql, "pg_walfile_name"):
			w.walPositions++
			seg := walA
			if w.walPositions > 1 {
				seg = walB
			}
			return seg + "|" + w.clock.Format("2006-01-02T15:04:05.000000Z") + "\n", "", nil
		case strings.Contains(sql, "now() >"):
			if w.trClockStuck {
				return "f\n", "", nil
			}
			if ns == nsAuth {
				// The primary's clock is past T: move the world there.
				rest := sql[strings.Index(sql, "now() > '")+len("now() > '"):]
				w.arT, _ = time.Parse(time.RFC3339, rest[:strings.Index(rest, "'")])
				if !w.clock.After(w.arT) {
					w.clock = w.arT.Add(time.Second)
				}
			}
			return "t\n", "", nil
		case strings.Contains(sql, "current_executions"):
			tag := "A"
			if strings.Contains(sql, "-B'") {
				tag = "B"
			}
			present := true
			if strings.Contains(pod, "restore") {
				present = (tag == "A" && !w.trRestoreLacksA) || (tag == "B" && w.trRestoreHasB)
			} else if w.trNotPersisted == tag {
				present = false
			}
			if present {
				return "1|1\n", "", nil
			}
			return "0|0\n", "", nil
		case strings.Contains(sql, "schema_version"):
			v := map[string]string{"temporal": "1.18", "temporal_visibility": "1.12"}[cmd[7]]
			if w.trSchemaDiff && strings.Contains(pod, "restore") && cmd[7] == "temporal_visibility" {
				v = "1.11"
			}
			return v + "\n", "", nil
		case strings.Contains(sql, "pg_is_in_recovery"):
			if w.trInRecovery {
				return "t\n", "", nil
			}
			return "f\n", "", nil
		case strings.Contains(sql, "last_archived_wal"):
			last := walC1
			if w.archived[walB] {
				last = walB
			} else if w.archived[walA] {
				last = walA
			}
			return fmt.Sprintf("%s|%d\n", last, w.failedCountDelta), "", nil
		}
		return "", "unexpected", fmt.Errorf("unexpected exec %q", sql)
	}
	return &harness{k: k, b2: &fakeB2{w: w}, image: testImage, nonce: testNonce, now: w.now, sleep: w.sleep}
}

func natsLabels() map[string]string {
	return map[string]string{"app.kubernetes.io/name": "nats", "app.kubernetes.io/instance": "nats", "app.kubernetes.io/component": "nats"}
}

// completeE5 finishes the running E5 worker Job. It goes to the tracker
// directly: it is called from inside a reactor, where the clientset's own
// lock is held.
func (w *world) completeE5() {
	gvr := batchv1.SchemeGroupVersion.WithResource("jobs")
	obj, err := w.cs.Tracker().List(gvr, batchv1.SchemeGroupVersion.WithKind("Job"), nsMessaging)
	if err != nil {
		return
	}
	for _, j := range obj.(*batchv1.JobList).Items {
		if j.Labels["veridex.io/check"] != "E5" {
			continue
		}
		j.Status.Conditions = []batchv1.JobCondition{{Type: batchv1.JobComplete, Status: corev1.ConditionTrue}}
		w.cs.Tracker().Update(gvr, &j, nsMessaging)
	}
}

type fakeB2 struct{ w *world }

func (f *fakeB2) List(ctx context.Context, prefix string) ([]object, error) {
	w := f.w
	w.mu.Lock()
	defer w.mu.Unlock()
	if prefix == b2WALPrefix || prefix == temporalWALBase || prefix == authWALBase {
		return []object{{Key: prefix + "0000000100000000/000000010000000000000001.gz", Size: 1000}}, nil
	}
	w.polls[prefix]++
	if w.neverArchive || w.polls[prefix] <= w.archivedAfter {
		return nil, nil
	}
	seg := prefix[len(prefix)-24:]
	w.archived[seg] = true
	return []object{{Key: prefix + ".gz", Size: 16 << 10}}, nil
}

// workerLog scripts the worker's single result line for each subcommand.
func (w *world) workerLog(args []string) string {
	cmd := args[0]
	flag := func(name string) string {
		for i, a := range args {
			if a == name && i+1 < len(args) {
				return args[i+1]
			}
		}
		return ""
	}
	tls := map[string]any{"version": "TLS 1.3", "verified": w.pgTLSVerified}
	okTLS := map[string]any{"version": "TLS 1.3", "verified": true}
	var res any
	switch cmd {
	case "pg-insert":
		wal := map[string]string{"C1": walC1, "A": walA}[flag("-tag")]
		res = map[string]any{"tls": tls, "row": map[string]any{"id": 7, "marker": testNonce + "-" + flag("-tag"), "created_at": w.now().Format(time.RFC3339Nano), "walfile": wal, "lsn": "0/1"}}
	case "pg-point":
		res = map[string]any{"tls": okTLS, "t": w.now().Add(4 * time.Second).Format(time.RFC3339), "source_count_at_t": 3,
			"b": map[string]any{"id": 8, "marker": testNonce + "-B", "created_at": w.now().Add(7 * time.Second).Format(time.RFC3339Nano), "walfile": walB}}
	case "pg-restore-verify":
		res = map[string]any{"tls": okTLS, "a_present": true, "b_present": w.restoreHasB, "fingerprint": map[string]any{"table_exists": true, "count": w.restoreCount, "md5": "x"}}
	case "pg-fingerprint":
		w.fingerprints++
		md5 := "aaaa"
		if w.fingerprints > 1 && w.pgMD5After != "" {
			md5 = w.pgMD5After
		}
		res = map[string]any{"tls": okTLS, "fingerprint": map[string]any{"table_exists": true, "count": 4, "md5": md5}}
		if w.fingerprints > 1 && w.bumpRestart {
			p, _ := w.cs.CoreV1().Pods(nsDatabase).Get(context.Background(), "main-1", metav1.GetOptions{})
			p.Status.ContainerStatuses[0].RestartCount = 1
			w.cs.Tracker().Update(corev1.SchemeGroupVersion.WithResource("pods"), p, nsDatabase)
		}
	case "nats-fingerprint":
		res = map[string]any{"tls": okTLS, "streams": []any{}}
	case "nats-c3":
		checks := []any{}
		for i := range 4 {
			checks = append(checks, map[string]any{"name": fmt.Sprintf("clause %d", i+1), "pass": w.natsPass || i != 2, "detail": "d"})
		}
		res = map[string]any{"tls": okTLS, "stream": "G14_C3_x", "stream_deleted": true, "checks": checks, "pass": w.natsPass}
	case "nats-e5":
		checks := []any{}
		for i := range 4 {
			checks = append(checks, map[string]any{"name": fmt.Sprintf("clause %d", i+1), "pass": w.e5Pass || i != 1, "detail": "d"})
		}
		res = map[string]any{"tls": map[string]any{"version": "TLS 1.3", "verified": w.e5TLS}, "stream": "G14_E5_x", "old_leader": w.e5OldLeader,
			"new_leader": "nats-0", "new_leader_ms": 4000, "rejoin_ms": 60000, "acked_after_new_leader": w.e5AckedAfter,
			"stream_deleted": true, "checks": checks, "pass": w.e5Pass}
	case "marker":
		res = map[string]any{"tls": map[string]any{"version": "TLS 1.3", "verified": w.trTLS}, "workflow_id": "g14-tr-" + flag("-nonce") + "-" + flag("-tag"), "run_id": "r-" + flag("-tag")}
	case "redis-write":
		res = map[string]any{"tls": okTLS, "keys": 1000, "written": 1000, "existing": 1000}
	case "redis-exists":
		res = map[string]any{"tls": okTLS, "keys": 1000, "existing": w.redisSurvives}
	default:
		return "G14ERROR {\"error\":\"unknown\"}"
	}
	b, _ := json.Marshal(res)
	return "some startup noise\nG14RESULT " + string(b) + "\n"
}

func allow(classes ...string) map[string]bool {
	m := map[string]bool{}
	for _, c := range classes {
		m[c] = true
	}
	return m
}

var allClasses = allow("test-write", "create", "disrupt")

func results(rs []*report) map[string]string {
	m := map[string]string{}
	for _, r := range rs {
		m[r.Check] = r.Result()
	}
	return m
}

func TestHappyPathAllPass(t *testing.T) {
	t.Setenv(envB2KeyID, sentinelID)
	t.Setenv(envB2KeyBody, sentinelSK)
	w := newWorld(t)
	h := w.build()
	rs := h.runAll(context.Background(), []string{"c2", "c3", "c4"}, allClasses)
	got := results(rs)
	for _, c := range []string{"G14-C1", "G14-C2", "G14-C3", "G14-C4"} {
		if got[c] != "PASS" {
			for _, r := range rs {
				if r.Check == c {
					t.Errorf("%s = %s: %s\n%s", c, got[c], r.Reason(), strings.Join(r.Log, "\n"))
				}
			}
		}
	}
	// Cleanup removed exactly the restore Cluster's PVs and volumes, the
	// ObjectStore and the restore-key Secret.
	if len(w.deletedPVs) != 2 || len(w.deletedLH) != 2 {
		t.Errorf("deleted PVs %v, Longhorn volumes %v", w.deletedPVs, w.deletedLH)
	}
	for _, pv := range w.deletedPVs {
		if !strings.HasPrefix(pv, "pvc-main-restore-") {
			t.Errorf("deleted a PV that is not the restore's: %s", pv)
		}
	}
	if _, err := w.cs.CoreV1().Secrets(nsDatabase).Get(context.Background(), h.restoreName()+"-b2", metav1.GetOptions{}); err == nil {
		t.Error("restore-key Secret left in the cluster")
	}
	if l, _ := w.dyn.Resource(gvrObjectStore).Namespace(nsDatabase).List(context.Background(), metav1.ListOptions{}); len(l.Items) != 0 {
		t.Error("restore ObjectStore left in the cluster")
	}
	// No credential value ever reaches the evidence.
	cfg := config{kubeconfig: "/home/op/.kube/veridex-netcup-breakglass.yaml", image: testImage, outDir: "out", repoCommit: "abc", checks: []string{"c2"}, allow: allClasses}
	for _, r := range rs {
		ev := evidenceFile(cfg, r, testNonce, 0, w.now())
		if strings.Contains(ev, sentinelID) || strings.Contains(ev, sentinelSK) {
			t.Fatalf("%s evidence contains the restore key", r.Check)
		}
		for _, field := range []string{"gate: 14", "check: ", "captured_utc:", "repo_commit:", "plan_commit:", "plan_sha256:", "target_identity: kube-system namespace UID " + ledgerKubeSystemUID, "captured_by:", "command:", "exit_status:", "proof_class: live", "result: PASS", "limitations:"} {
			if !strings.Contains(ev, field) {
				t.Errorf("%s evidence lacks %q", r.Check, field)
			}
		}
		if strings.Contains(ev, "/home/op/.kube") {
			t.Errorf("%s evidence names the kubeconfig path", r.Check)
		}
	}
}

func TestWrongClusterCreatesNothing(t *testing.T) {
	w := newWorld(t)
	w.uid = "00000000-0000-0000-0000-000000000000"
	h := w.build()
	rs := h.runAll(context.Background(), []string{"c1", "c3", "c4"}, allClasses)
	for c, res := range results(rs) {
		if res != "FAIL" {
			t.Errorf("%s = %s, want FAIL (wrong cluster)", c, res)
		}
	}
	if len(w.jobsCreated) != 0 || w.switches != 0 {
		t.Fatalf("created %v / switched %d on the wrong cluster", w.jobsCreated, w.switches)
	}
}

func TestMissingAuthorizationBlocksAndCreatesNothing(t *testing.T) {
	w := newWorld(t)
	h := w.build()
	rs := h.runAll(context.Background(), []string{"c2", "c4"}, allow("test-write"))
	got := results(rs)
	if got["G14-C2"] != "BLOCKED" || got["G14-C4"] != "BLOCKED" {
		t.Fatalf("got %v", got)
	}
	for _, j := range w.jobsCreated {
		if strings.Contains(j, "-c2-") || strings.Contains(j, "-c4-") {
			t.Fatalf("unauthorized check created Job %s", j)
		}
	}
}

func TestC1SegmentNeverArchivedFails(t *testing.T) {
	t.Setenv(envB2KeyID, sentinelID)
	t.Setenv(envB2KeyBody, sentinelSK)
	w := newWorld(t)
	w.neverArchive = true
	h := w.build()
	rs := h.runAll(context.Background(), []string{"c2"}, allClasses)
	got := results(rs)
	if got["G14-C1"] != "FAIL" || got["G14-C2"] != "BLOCKED" {
		t.Fatalf("got %v", got)
	}
	if w.now().Sub(time.Date(2026, 9, 24, 12, 0, 0, 0, time.UTC)) < archiveWindow {
		t.Fatal("gave up before the 300 s window closed")
	}
}

func TestC1ArchiverFailuresFail(t *testing.T) {
	w := newWorld(t)
	w.failedCountDelta = 1
	h := w.build()
	if got := results(h.runAll(context.Background(), []string{"c1"}, allClasses)); got["G14-C1"] != "FAIL" {
		t.Fatalf("failed_count rose, got %v", got)
	}
}

func TestC1WithoutRestoreKeyBlocks(t *testing.T) {
	w := newWorld(t)
	h := w.build()
	h.b2 = nil
	if got := results(h.runAll(context.Background(), []string{"c1"}, allClasses)); got["G14-C1"] != "BLOCKED" {
		t.Fatalf("got %v", got)
	}
}

func TestUnverifiedTLSIsNeverPass(t *testing.T) {
	w := newWorld(t)
	w.pgTLSVerified = false
	h := w.build()
	if got := results(h.runAll(context.Background(), []string{"c1"}, allClasses)); got["G14-C1"] != "FAIL" {
		t.Fatalf("got %v", got)
	}
}

func TestC2RestoreIgnoringTargetFailsAndCleansUp(t *testing.T) {
	t.Setenv(envB2KeyID, sentinelID)
	t.Setenv(envB2KeyBody, sentinelSK)
	for name, mutate := range map[string]func(*world){
		"marker B restored": func(w *world) { w.restoreHasB = true },
		"row count differs": func(w *world) { w.restoreCount = 4 },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			mutate(w)
			h := w.build()
			got := results(h.runAll(context.Background(), []string{"c2"}, allClasses))
			if got["G14-C2"] != "FAIL" {
				t.Fatalf("got %v", got)
			}
			if len(w.deletedPVs) != 2 {
				t.Fatalf("a failed restore must still be cleaned up; deleted PVs %v", w.deletedPVs)
			}
		})
	}
}

func TestCleanupLeavesUnmatchedPVAlone(t *testing.T) {
	t.Setenv(envB2KeyID, sentinelID)
	t.Setenv(envB2KeyBody, sentinelSK)
	w := newWorld(t)
	h := w.build()
	// Re-point one restore PV at a production claim as soon as it exists.
	w.dyn.PrependReactor("delete", "clusters", func(a k8stesting.Action) (bool, runtime.Object, error) {
		name := a.(k8stesting.DeleteAction).GetName()
		pv, err := w.cs.CoreV1().PersistentVolumes().Get(context.Background(), "pvc-"+name+"-1", metav1.GetOptions{})
		if err == nil {
			pv.Spec.ClaimRef.Name = "main-1"
			w.cs.Tracker().Update(corev1.SchemeGroupVersion.WithResource("persistentvolumes"), pv, "")
		}
		return false, nil, nil
	})
	rs := h.runAll(context.Background(), []string{"c2"}, allClasses)
	for _, pv := range w.deletedPVs {
		if pv == "pvc-"+h.restoreName()+"-1" {
			t.Fatal("deleted a PV bound to a claim that is not the restore's")
		}
	}
	for _, r := range rs {
		if r.Check == "G14-C2" && !strings.Contains(strings.Join(r.Limitations, ";"), "not matched") {
			t.Errorf("the skipped PV must be disclosed as a limitation: %v", r.Limitations)
		}
	}
}

func TestC3WorkerClauseFailureFails(t *testing.T) {
	w := newWorld(t)
	w.natsPass = false
	h := w.build()
	if got := results(h.runAll(context.Background(), []string{"c3"}, allClasses)); got["G14-C3"] != "FAIL" {
		t.Fatalf("got %v", got)
	}
}

func TestC4Failures(t *testing.T) {
	for name, mutate := range map[string]func(*world){
		"keys survived":          func(w *world) { w.redisSurvives = 3 },
		"no replacement pod":     func(w *world) { w.redisReplace = false },
		"postgres changed":       func(w *world) { w.pgMD5After = "bbbb" },
		"database pod restarted": func(w *world) { w.bumpRestart = true },
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			mutate(w)
			h := w.build()
			if got := results(h.runAll(context.Background(), []string{"c4"}, allClasses)); got["G14-C4"] != "FAIL" {
				t.Fatalf("got %v", got)
			}
		})
	}
}

func TestWorkerJobShape(t *testing.T) {
	j := workerJob(pgTarget("main"), testImage, "c1", "pg-insert:c1", testNonce, []string{"-host", "h"}, time.Minute)
	spec := j.Spec.Template.Spec
	if spec.ServiceAccountName != workerSA || spec.AutomountServiceAccountToken == nil || *spec.AutomountServiceAccountToken {
		t.Error("must run as the dedicated SA without a token")
	}
	if len(j.Name) > 63 || j.Name != strings.ToLower(j.Name) {
		t.Errorf("Job name %q is not a valid object name", j.Name)
	}
	if v := spec.Volumes[0].Secret; v.SecretName != "main-ca" || len(v.Items) != 1 || v.Items[0].Key != "ca.crt" {
		t.Errorf("CA volume must expose ca.crt only: %+v", v)
	}
	c := spec.Containers[0]
	if c.Image != testImage || c.Args[0] != "pg-insert" {
		t.Errorf("image %s args %v", c.Image, c.Args)
	}
	for _, e := range c.Env {
		if e.Value != "" || e.ValueFrom == nil || e.ValueFrom.SecretKeyRef == nil {
			t.Errorf("env %s must come from a Secret, never a literal", e.Name)
		}
	}
	if *j.Spec.BackoffLimit != 0 || c.SecurityContext.ReadOnlyRootFilesystem == nil || !*c.SecurityContext.ReadOnlyRootFilesystem {
		t.Error("one attempt, read-only root")
	}
	if j.Spec.Template.Labels["veridex.io/db-client"] != "main" {
		t.Error("database client label missing")
	}
	for _, v := range j.Labels {
		if strings.Contains(v, ":") {
			t.Errorf("label value %q is invalid", v)
		}
	}
}

func TestParseWorkerLog(t *testing.T) {
	cases := map[string]bool{
		"G14RESULT {\"a\":1}\n":                      true,
		"noise\nG14RESULT {\"a\":1}\nmore":           true,
		"G14ERROR {\"error\":\"x\"}":                 false,
		"G14RESULT {\"a\":1}\nG14RESULT {\"a\":2}\n": false,
		"":                   false,
		"G14RESULT not json": false,
		"G14RESULT {\"a\":1}\nG14ERROR {\"error\":\"late\"}": false,
	}
	for log, ok := range cases {
		if _, err := parseWorkerLog(log); (err == nil) != ok {
			t.Errorf("%q: err=%v, want ok=%t", log, err, ok)
		}
	}
}

func TestReportResult(t *testing.T) {
	now := func() time.Time { return time.Time{} }
	r := newReport("X", "", nil, now)
	if r.Result() != "BLOCKED" {
		t.Error("no assertions is not PASS")
	}
	r.assert("a", true, "")
	if r.Result() != "PASS" {
		t.Error("one passing assertion")
	}
	r.block("later")
	if r.Result() != "BLOCKED" {
		t.Error("block after passing assertions")
	}
	r.assert("b", false, "")
	if r.Result() != "FAIL" {
		t.Error("FAIL outranks BLOCKED")
	}
}

func TestParseFlags(t *testing.T) {
	base := []string{"-kubeconfig", "k", "-out", "o", "-repo-commit", "c", "-checks", "c1"}
	if _, err := parseFlags(append(base, "-image", "ghcr.io/x/gate14-data-worker:latest")); err == nil {
		t.Error("a tag must be refused")
	}
	if _, err := parseFlags(append(base, "-image", testImage, "-checks", "c9")); err == nil {
		t.Error("unknown check must be refused")
	}
	cfg, err := parseFlags(append(base, "-image", testImage))
	if err != nil || cfg.allow["test-write"] || cfg.allow["create"] || cfg.allow["disrupt"] {
		t.Errorf("no class may be enabled by default: %v %v", cfg.allow, err)
	}
}

func TestSegmentAtLeast(t *testing.T) {
	if !segmentAtLeast(walB, walA) || segmentAtLeast(walA, walB) || !segmentAtLeast(walA+".partial", walA) || segmentAtLeast("", walA) {
		t.Error("segment ordering")
	}
}
