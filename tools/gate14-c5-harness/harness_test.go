package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/validation"
)

const (
	testNonce = "20260923T150405Z-0a1b2c3d"
	testImage = "ghcr.io/caribrefresh-source/gate14-temporal-worker@sha256:" + "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

func init() {
	pollEvery = time.Millisecond
	timerWait = 200 * time.Millisecond
	readyWait = 200 * time.Millisecond
	jobFinishWait = 200 * time.Millisecond
}

func realTemplate(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("../gate14-temporal-worker/job.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// fakeCluster simulates the Temporal Deployments (a deleted pod is replaced
// at once by a Ready pod with a new UID) and the worker Job, whose log gains
// TIMER_STARTED on creation and the evidence line once all three components
// have been disrupted.
type fakeCluster struct {
	mu          sync.Mutex
	uid         string
	job         *batchv1.Job
	jobDeleted  bool
	pods        map[string][]corev1.Pod
	deleted     []string // components, in deletion order
	serial      int
	timerStart  time.Time
	evidence    func(f *fakeCluster) string // worker's evidence line; "" = none
	noTimer     bool
	deleteTimes []time.Time
}

func newFake(evidence func(f *fakeCluster) string) *fakeCluster {
	f := &fakeCluster{uid: expectedClusterUID, pods: map[string][]corev1.Pod{}, evidence: evidence}
	for _, c := range disruptionOrder {
		f.pods[c] = []corev1.Pod{f.newPod(c)}
	}
	return f
}

func (f *fakeCluster) newPod(comp string) corev1.Pod {
	f.serial++
	return corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("temporal-%s-%d", comp, f.serial), UID: types.UID(fmt.Sprintf("uid-%d", f.serial))},
		Status:     corev1.PodStatus{Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}},
	}
}

func (f *fakeCluster) APIHost() string { return "https://10.2.0.100:6443" }
func (f *fakeCluster) KubeSystemUID(context.Context) (string, error) {
	return f.uid, nil
}
func (f *fakeCluster) CreateJob(_ context.Context, j *batchv1.Job) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.job = j
	f.timerStart = time.Now()
	return nil
}
func (f *fakeCluster) DeleteJob(context.Context, string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.jobDeleted = true
	return nil
}
func (f *fakeCluster) JobPod(context.Context, string) (*corev1.Pod, error) {
	return &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "worker-pod"}}, nil
}
func (f *fakeCluster) done() bool { return len(f.deleted) == len(disruptionOrder) }
func (f *fakeCluster) PodLogs(context.Context, string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var b strings.Builder
	b.WriteString(`{"time":"x","level":"INFO","msg":"WORKFLOW_STARTED"}` + "\n")
	if !f.noTimer {
		fmt.Fprintf(&b, `{"time":"x","level":"INFO","msg":"TIMER_STARTED","at":%q,"fires_at":%q}`+"\n",
			f.timerStart.Format(time.RFC3339Nano), f.timerStart.Add(120*time.Second).Format(time.RFC3339Nano))
	}
	if f.done() {
		if line := f.evidence(f); line != "" {
			b.WriteString(line + "\n")
		}
	}
	return b.String(), nil
}
func (f *fakeCluster) JobFinished(context.Context, string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.done(), nil
}
func (f *fakeCluster) ComponentPods(_ context.Context, comp string) ([]corev1.Pod, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]corev1.Pod(nil), f.pods[comp]...), nil
}
func (f *fakeCluster) DeletePod(_ context.Context, name string) (deleteTime, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for comp, pods := range f.pods {
		for _, p := range pods {
			if p.Name == name {
				f.pods[comp] = []corev1.Pod{f.newPod(comp)}
				f.deleted = append(f.deleted, comp)
				// The fake API server's clock: 10 s per deletion after the
				// timer started, so ordering never depends on this host's
				// clock resolution.
				at := f.timerStart.Add(time.Duration(len(f.deleted)) * 10 * time.Second)
				f.deleteTimes = append(f.deleteTimes, at)
				return deleteTime{At: at, ServerClock: true}, nil
			}
		}
	}
	return deleteTime{}, fmt.Errorf("no pod %s", name)
}

// workerLine builds the worker's evidence line with a timer window.
func workerLine(verdict string, timerStart, timerFired time.Time, failures ...string) string {
	ev := map[string]any{
		"check": "G14-C5", "verdict": verdict, "failures": append([]string{}, failures...), "tls": "plaintext",
		"history": map[string]any{"timer_started": timerStart, "timer_fired": timerFired},
	}
	b, _ := json.Marshal(ev)
	return string(b)
}

// pendingThroughout: the timer's recorded window encloses every deletion.
func pendingThroughout(verdict string) func(f *fakeCluster) string {
	return func(f *fakeCluster) string {
		return workerLine(verdict, f.timerStart.Add(-time.Second), f.timerStart.Add(time.Minute))
	}
}

func TestPassNeedsWorkerPassAndInOrderDeletionsWhilePending(t *testing.T) {
	f := newFake(pendingThroughout("PASS"))
	o := runC5(context.Background(), f, realTemplate(t), testNonce, testImage, true)
	if o.Result != "PASS" {
		t.Fatalf("result %s, want PASS; log:\n%s", o.Result, strings.Join(o.Log, "\n"))
	}
	if got := strings.Join(f.deleted, ","); got != "history,matching,frontend" {
		t.Errorf("deletion order %s", got)
	}
	if !f.jobDeleted {
		t.Error("Job not deleted after the run")
	}
	if f.job.Name != "g14-c5-"+strings.ToLower(testNonce) {
		t.Errorf("job name %s", f.job.Name)
	}
}

func TestWrongClusterCreatesNothing(t *testing.T) {
	f := newFake(pendingThroughout("PASS"))
	f.uid = "00000000-0000-0000-0000-000000000000"
	o := runC5(context.Background(), f, realTemplate(t), testNonce, testImage, true)
	if o.Result != "FAIL" || !strings.Contains(strings.Join(o.Log, "\n"), "wrong cluster") {
		t.Errorf("result %s, want FAIL wrong cluster", o.Result)
	}
	if f.job != nil || len(f.deleted) != 0 {
		t.Error("something was created or deleted on the wrong cluster")
	}
}

func TestNoAuthorizationCreatesNothing(t *testing.T) {
	f := newFake(pendingThroughout("PASS"))
	o := runC5(context.Background(), f, realTemplate(t), testNonce, testImage, false)
	if o.Result != "BLOCKED" || f.job != nil || len(f.deleted) != 0 {
		t.Errorf("result %s, job %v, deleted %v; want BLOCKED and nothing touched", o.Result, f.job != nil, f.deleted)
	}
}

func TestTagImageIsRefused(t *testing.T) {
	f := newFake(pendingThroughout("PASS"))
	o := runC5(context.Background(), f, realTemplate(t), testNonce, "ghcr.io/caribrefresh-source/gate14-temporal-worker:sha-abc", true)
	if o.Result != "BLOCKED" || f.job != nil {
		t.Errorf("result %s, job created %v; want BLOCKED, no Job", o.Result, f.job != nil)
	}
}

func TestPlaintextWorkerIsNeverPass(t *testing.T) {
	f := newFake(pendingThroughout("NOT_EVIDENCE"))
	o := runC5(context.Background(), f, realTemplate(t), testNonce, testImage, true)
	if o.Result != "BLOCKED" || !strings.Contains(strings.Join(o.Limitations, ";"), "TLS") {
		t.Errorf("result %s, limitations %v; want BLOCKED naming TLS", o.Result, o.Limitations)
	}
}

func TestWorkerFailIsFail(t *testing.T) {
	f := newFake(pendingThroughout("FAIL"))
	if o := runC5(context.Background(), f, realTemplate(t), testNonce, testImage, true); o.Result != "FAIL" {
		t.Errorf("result %s, want FAIL", o.Result)
	}
}

// A timer that fired before the deletions means the disruption did not
// happen while it was pending: the run proves nothing and must not PASS.
func TestDeletionsAfterTimerFiredAreBlocked(t *testing.T) {
	f := newFake(func(f *fakeCluster) string {
		return workerLine("PASS", f.timerStart.Add(-2*time.Second), f.timerStart.Add(-time.Second))
	})
	o := runC5(context.Background(), f, realTemplate(t), testNonce, testImage, true)
	if o.Result != "BLOCKED" || !strings.Contains(strings.Join(o.Limitations, ";"), "procedure not met") {
		t.Errorf("result %s, limitations %v; want BLOCKED procedure not met", o.Result, o.Limitations)
	}
}

// Only the last deletion falls outside the window.
func TestFrontendDeletedAfterTimerFiredIsBlocked(t *testing.T) {
	f := newFake(func(f *fakeCluster) string {
		// Fired between the matching and frontend deletions.
		return workerLine("PASS", f.timerStart.Add(-time.Second), f.deleteTimes[1].Add(time.Nanosecond))
	})
	if o := runC5(context.Background(), f, realTemplate(t), testNonce, testImage, true); o.Result != "BLOCKED" {
		t.Errorf("result %s, want BLOCKED", o.Result)
	}
}

func TestNoEvidenceLineAfterTimerStartedIsFail(t *testing.T) {
	f := newFake(func(*fakeCluster) string { return "" })
	if o := runC5(context.Background(), f, realTemplate(t), testNonce, testImage, true); o.Result != "FAIL" {
		t.Errorf("result %s, want FAIL", o.Result)
	}
}

func TestTimerNeverStartsIsBlockedAndJobStillDeleted(t *testing.T) {
	f := newFake(pendingThroughout("PASS"))
	f.noTimer = true
	o := runC5(context.Background(), f, realTemplate(t), testNonce, testImage, true)
	if o.Result != "BLOCKED" || len(f.deleted) != 0 || !f.jobDeleted {
		t.Errorf("result %s, deleted %v, job deleted %v; want BLOCKED, no pod deleted, Job removed", o.Result, f.deleted, f.jobDeleted)
	}
}

// --- pieces ---

// The committed template must render a Job the API server accepts: this
// caught the upper-case T/Z nonce in metadata.name.
func TestRealTemplateRendersValidJob(t *testing.T) {
	job, err := renderJob(realTemplate(t), testNonce, testImage)
	if err != nil {
		t.Fatal(err)
	}
	if errs := validation.IsDNS1123Subdomain(job.Name); len(errs) > 0 {
		t.Errorf("job name %q invalid: %v", job.Name, errs)
	}
	spec := job.Spec.Template.Spec
	if spec.ServiceAccountName != "gate14-temporal-verify" || spec.AutomountServiceAccountToken == nil || *spec.AutomountServiceAccountToken {
		t.Error("job must run as gate14-temporal-verify without a token")
	}
	if spec.Containers[0].Image != testImage {
		t.Errorf("image %s", spec.Containers[0].Image)
	}
	if !strings.Contains(strings.Join(spec.Containers[0].Args, " "), "-nonce="+testNonce) {
		t.Error("worker not given the run nonce")
	}

	// Verified TLS: the CA, and only the CA, of the frontend certificate.
	for _, a := range spec.Containers[0].Args {
		if a == "-allow-plaintext" {
			t.Error("job still runs the worker in plaintext")
		}
	}
	var caFile string
	for _, e := range spec.Containers[0].Env {
		if e.Name == "TEMPORAL_TLS_CA_FILE" {
			caFile = e.Value
		}
	}
	if caFile != "/etc/temporal/tls/ca/ca.crt" {
		t.Errorf("TEMPORAL_TLS_CA_FILE = %q", caFile)
	}
	if len(spec.Volumes) != 1 || spec.Volumes[0].Secret == nil || spec.Volumes[0].Secret.SecretName != "temporal-frontend-tls" ||
		len(spec.Volumes[0].Secret.Items) != 1 || spec.Volumes[0].Secret.Items[0].Key != "ca.crt" {
		t.Errorf("job must mount only ca.crt of temporal-frontend-tls, got %+v", spec.Volumes)
	}
}

func TestRenderRejectsBadInput(t *testing.T) {
	tmpl := realTemplate(t)
	if _, err := renderJob(tmpl, "bad", testImage); err == nil {
		t.Error("bad nonce accepted")
	}
	if _, err := renderJob(append(tmpl, []byte("\n# ${EXTRA}\n")...), testNonce, testImage); err == nil {
		t.Error("unknown placeholder accepted")
	}
	if _, err := renderJob([]byte(strings.ReplaceAll(string(tmpl), "veridex-messaging", "default")), testNonce, testImage); err == nil {
		t.Error("Job outside veridex-messaging accepted")
	}
}

func TestReplacedAndReadyIgnoresTerminatingOldPods(t *testing.T) {
	now := metav1.Now()
	ready := corev1.PodStatus{Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}}
	old := corev1.Pod{ObjectMeta: metav1.ObjectMeta{UID: "old", DeletionTimestamp: &now}, Status: ready}
	fresh := corev1.Pod{ObjectMeta: metav1.ObjectMeta{UID: "new"}, Status: ready}
	if replacedAndReady([]corev1.Pod{old, fresh}, map[string]bool{"old": true}, 1) {
		t.Error("counted as replaced while the old pod still exists")
	}
	if !replacedAndReady([]corev1.Pod{fresh}, map[string]bool{"old": true}, 1) {
		t.Error("not replaced once only the new Ready pod remains")
	}
	notReady := corev1.Pod{ObjectMeta: metav1.ObjectMeta{UID: "new"}}
	if replacedAndReady([]corev1.Pod{notReady}, map[string]bool{"old": true}, 1) {
		t.Error("a pod that is not Ready counted")
	}
}

func TestParseWorkerEvidenceNeedsExactlyOneLine(t *testing.T) {
	line := workerLine("PASS", time.Now(), time.Now())
	if _, err := parseWorkerEvidence("noise\n" + line + "\n"); err != nil {
		t.Error(err)
	}
	if _, err := parseWorkerEvidence(line + "\n" + line + "\n"); err == nil {
		t.Error("two evidence lines accepted")
	}
	if _, err := parseWorkerEvidence(`{"msg":"x"}`); err == nil {
		t.Error("no evidence line accepted")
	}
}

func TestEvidenceFileHasSkillHeaderAndNoKubeconfigPath(t *testing.T) {
	cfg := config{kubeconfig: "/home/op/.kube/veridex-netcup-breakglass.yaml", image: testImage, template: "t.yaml", outDir: "out", repoCommit: "abc", capturedBy: "agent", allowDisruption: true}
	o := outcome{Result: "BLOCKED", Identity: "kube-system namespace UID x; API y", Limitations: []string{"l1"}}
	s := evidenceFile(cfg, o, testNonce, 2, time.Now())
	for _, k := range []string{"gate: 14\n", "check: G14-C5\n", "captured_utc: ", "repo_commit: abc\n", "plan_commit: UNKNOWN\n", "plan_sha256: UNKNOWN\n", "target_identity: kube-system", "captured_by: agent\n", "command: ", "exit_status: 2\n", "proof_class: live\n", "result: BLOCKED\n", "limitations: l1\n"} {
		if !strings.Contains(s, k) {
			t.Errorf("evidence lacks %q", k)
		}
	}
	if strings.Contains(s, "/home/op") {
		t.Error("evidence contains the kubeconfig path")
	}
}
