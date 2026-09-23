package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/yaml"
)

// expectedClusterUID is the kube-system namespace UID the gate ledger records
// for the netcup cluster (acceptance spec, "Target identity").
const expectedClusterUID = "d7d8a462-c503-49ed-a1e0-899f372f9465"

// disruptionOrder is the spec's order: history, then matching, then frontend,
// each Ready before the next.
var disruptionOrder = []string{"history", "matching", "frontend"}

var (
	nonceRE       = regexp.MustCompile(`^[0-9]{8}T[0-9]{6}Z-[0-9a-f]{8}$`)
	digestImageRE = regexp.MustCompile(`^[a-z0-9][a-z0-9./_-]*(:[A-Za-z0-9._-]+)?@sha256:[0-9a-f]{64}$`)
)

// timeouts; variables so tests can shrink them.
var (
	pollEvery     = 2 * time.Second
	timerWait     = 5 * time.Minute  // Job creation to TIMER_STARTED (image pull, start-up)
	readyWait     = 5 * time.Minute  // one component back to Ready
	jobFinishWait = 20 * time.Minute // the Job's own activeDeadlineSeconds
)

// outcome is the check's result and everything the evidence file records.
type outcome struct {
	Result      string // PASS | FAIL | BLOCKED
	Identity    string
	Limitations []string
	Log         []string // the harness's own observations, in order
	WorkerLog   string   // the worker pod's log, unedited
}

func (o *outcome) logf(format string, args ...any) {
	line := time.Now().UTC().Format(time.RFC3339) + " " + fmt.Sprintf(format, args...)
	o.Log = append(o.Log, line)
	fmt.Fprintln(os.Stderr, line)
}

// step is one component's disruption.
type step struct {
	Component string
	Pods      []string
	Issued    deleteTime
	Ready     time.Time
}

// workerEvidence is the subset of the worker's JSON evidence line the
// harness judges. The worker's own verdict is authoritative for C5's PASS
// criteria; the harness adds only what the worker cannot see.
type workerEvidence struct {
	Check    string   `json:"check"`
	Verdict  string   `json:"verdict"`
	Failures []string `json:"failures"`
	TLS      string   `json:"tls"`
	History  struct {
		TimerStarted time.Time `json:"timer_started"`
		TimerFired   time.Time `json:"timer_fired"`
	} `json:"history"`
}

// renderJob fills the job.yaml template. The image must be a digest
// reference: a tag can move between the run and the evidence.
func renderJob(template []byte, nonce, image string) (*batchv1.Job, error) {
	if !nonceRE.MatchString(nonce) {
		return nil, fmt.Errorf("nonce %q is malformed", nonce)
	}
	if !digestImageRE.MatchString(image) {
		return nil, fmt.Errorf("image %q is not a digest reference (…@sha256:<64 hex>)", image)
	}
	s := string(template)
	for _, ph := range []string{"${NONCE}", "${NONCE_LC}", "${IMAGE}"} {
		if !strings.Contains(s, ph) {
			return nil, fmt.Errorf("template lacks placeholder %s", ph)
		}
	}
	s = strings.NewReplacer("${NONCE_LC}", strings.ToLower(nonce), "${NONCE}", nonce, "${IMAGE}", image).Replace(s)
	if strings.Contains(s, "${") {
		return nil, errors.New("template has an unknown placeholder left after substitution")
	}
	var job batchv1.Job
	if err := yaml.UnmarshalStrict([]byte(s), &job); err != nil {
		return nil, fmt.Errorf("decode job template: %w", err)
	}
	if job.Kind != "Job" || job.Namespace != "veridex-messaging" || job.Name != "g14-c5-"+strings.ToLower(nonce) {
		return nil, fmt.Errorf("template renders %s %s/%s, want Job veridex-messaging/g14-c5-<nonce>", job.Kind, job.Namespace, job.Name)
	}
	return &job, nil
}

// runC5 is the whole check. The caller always gets an outcome; the Job is
// removed afterwards whatever happened (cleanup uses its own context so an
// interrupt still cleans up).
func runC5(ctx context.Context, c cluster, template []byte, nonce, image string, allowDisruption bool) outcome {
	o := outcome{Result: "BLOCKED"}

	uid, err := c.KubeSystemUID(ctx)
	if err != nil {
		o.logf("cannot read kube-system UID: %v", err)
		o.Limitations = append(o.Limitations, "target unreachable")
		return o
	}
	o.Identity = fmt.Sprintf("kube-system namespace UID %s; API %s", uid, c.APIHost())
	o.logf("target identity: %s", o.Identity)
	if uid != expectedClusterUID {
		o.Result = "FAIL"
		o.logf("FAIL: wrong cluster (expected kube-system UID %s); nothing was created", expectedClusterUID)
		return o
	}
	if !allowDisruption {
		o.Limitations = append(o.Limitations, "disruption not authorized: rerun with -allow-disruption once the owner has approved this run (skill section 6)")
		o.logf("BLOCKED: -allow-disruption not given; nothing was created")
		return o
	}

	job, err := renderJob(template, nonce, image)
	if err != nil {
		o.logf("BLOCKED: %v", err)
		return o
	}
	if err := c.CreateJob(ctx, job); err != nil {
		o.logf("BLOCKED: create Job %s: %v", job.Name, err)
		return o
	}
	o.logf("created Job veridex-messaging/%s (workflow g14-c5-%s, image %s)", job.Name, nonce, image)
	defer func() {
		cctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := c.DeleteJob(cctx, job.Name); err != nil {
			o.logf("WARNING: delete Job %s: %v -- remove it by hand", job.Name, err)
		} else {
			o.logf("deleted Job %s", job.Name)
		}
	}()

	pod, firesAt, err := waitTimerStarted(ctx, c, job.Name, &o)
	if err != nil {
		o.logf("BLOCKED: %v", err)
		captureWorkerLog(c, pod, &o)
		return o
	}
	o.logf("timer pending; fires at %s (%s from now)", firesAt.Format(time.RFC3339), time.Until(firesAt).Round(time.Second))

	steps, derr := disrupt(ctx, c, &o)

	if err := waitJobFinished(ctx, c, job.Name); err != nil {
		o.logf("worker did not finish: %v", err)
	}
	captureWorkerLog(c, pod, &o)
	ev, perr := parseWorkerEvidence(o.WorkerLog)

	switch {
	case derr != nil:
		o.logf("BLOCKED: disruption procedure incomplete: %v", derr)
	case perr != nil:
		// The workflow started (TIMER_STARTED was seen) but the worker never
		// reported: it did not close within its deadline, which is C5's
		// first criterion.
		o.Result = "FAIL"
		o.logf("FAIL: no evidence line from the worker: %v", perr)
	default:
		o.Result = judge(ev, steps, &o)
	}
	return o
}

func waitTimerStarted(ctx context.Context, c cluster, jobName string, o *outcome) (string, time.Time, error) {
	deadline := time.Now().Add(timerWait)
	var podName string
	for time.Now().Before(deadline) {
		if podName == "" {
			if p, err := c.JobPod(ctx, jobName); err == nil && p != nil {
				podName = p.Name
				o.logf("worker pod %s", podName)
			}
		}
		if podName != "" {
			if logs, err := c.PodLogs(ctx, podName); err == nil {
				if at, ok := findTimerStarted(logs); ok {
					return podName, at, nil
				}
			}
			if finished, _ := c.JobFinished(ctx, jobName); finished {
				return podName, time.Time{}, errors.New("worker finished before its timer started")
			}
		}
		if err := sleep(ctx, pollEvery); err != nil {
			return podName, time.Time{}, err
		}
	}
	return podName, time.Time{}, fmt.Errorf("no TIMER_STARTED from the worker within %s", timerWait)
}

// findTimerStarted scans the worker's JSON log lines for TIMER_STARTED and
// returns its fires_at.
func findTimerStarted(logs string) (time.Time, bool) {
	sc := bufio.NewScanner(strings.NewReader(logs))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var l struct {
			Msg     string    `json:"msg"`
			FiresAt time.Time `json:"fires_at"`
		}
		if json.Unmarshal(sc.Bytes(), &l) == nil && l.Msg == "TIMER_STARTED" && !l.FiresAt.IsZero() {
			return l.FiresAt, true
		}
	}
	return time.Time{}, false
}

// disrupt deletes each component's pods in the spec's order and waits for
// replacements (different UIDs) to be Ready before moving on.
func disrupt(ctx context.Context, c cluster, o *outcome) ([]step, error) {
	var steps []step
	for _, comp := range disruptionOrder {
		old, err := c.ComponentPods(ctx, comp)
		if err != nil {
			return steps, fmt.Errorf("list %s pods: %w", comp, err)
		}
		if len(old) == 0 {
			return steps, fmt.Errorf("no %s pods to delete", comp)
		}
		s := step{Component: comp}
		oldUIDs := map[string]bool{}
		for _, p := range old {
			oldUIDs[string(p.UID)] = true
			s.Pods = append(s.Pods, p.Name)
		}
		for i, p := range old {
			dt, err := c.DeletePod(ctx, p.Name)
			if err != nil {
				return steps, fmt.Errorf("delete %s: %w", p.Name, err)
			}
			if i == 0 {
				s.Issued = dt
			}
		}
		o.logf("deleted %s pods %v (issued %s, %s clock)", comp, s.Pods, s.Issued.At.UTC().Format(time.RFC3339Nano), clockName(s.Issued.ServerClock))

		ready, err := waitReplaced(ctx, c, comp, oldUIDs, len(old))
		if err != nil {
			return steps, err
		}
		s.Ready = ready
		o.logf("%s Ready again at %s", comp, ready.UTC().Format(time.RFC3339))
		steps = append(steps, s)
	}
	return steps, nil
}

func clockName(server bool) string {
	if server {
		return "API server"
	}
	return "harness"
}

func waitReplaced(ctx context.Context, c cluster, comp string, oldUIDs map[string]bool, want int) (time.Time, error) {
	deadline := time.Now().Add(readyWait)
	for time.Now().Before(deadline) {
		pods, err := c.ComponentPods(ctx, comp)
		if err == nil && replacedAndReady(pods, oldUIDs, want) {
			return time.Now(), nil
		}
		if err := sleep(ctx, pollEvery); err != nil {
			return time.Time{}, err
		}
	}
	return time.Time{}, fmt.Errorf("%s not replaced and Ready within %s", comp, readyWait)
}

// replacedAndReady: no old pod remains (not even terminating), and at least
// `want` new pods are Ready.
func replacedAndReady(pods []corev1.Pod, oldUIDs map[string]bool, want int) bool {
	ready := 0
	for _, p := range pods {
		if oldUIDs[string(p.UID)] {
			return false
		}
		if p.DeletionTimestamp == nil && podReady(p) {
			ready++
		}
	}
	return ready >= want
}

func podReady(p corev1.Pod) bool {
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

func waitJobFinished(ctx context.Context, c cluster, name string) error {
	deadline := time.Now().Add(jobFinishWait)
	for time.Now().Before(deadline) {
		if done, err := c.JobFinished(ctx, name); err == nil && done {
			return nil
		}
		if err := sleep(ctx, pollEvery); err != nil {
			return err
		}
	}
	return fmt.Errorf("Job %s not finished within %s", name, jobFinishWait)
}

func captureWorkerLog(c cluster, pod string, o *outcome) {
	if pod == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	logs, err := c.PodLogs(ctx, pod)
	if err != nil {
		o.logf("could not read worker log: %v", err)
		return
	}
	o.WorkerLog = logs
}

// parseWorkerEvidence finds the worker's single G14-C5 evidence line.
func parseWorkerEvidence(logs string) (workerEvidence, error) {
	var found []workerEvidence
	sc := bufio.NewScanner(strings.NewReader(logs))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var ev workerEvidence
		if json.Unmarshal(sc.Bytes(), &ev) == nil && ev.Check == "G14-C5" {
			found = append(found, ev)
		}
	}
	switch len(found) {
	case 0:
		return workerEvidence{}, errors.New("worker log has no G14-C5 evidence line")
	case 1:
		return found[0], nil
	default:
		return workerEvidence{}, fmt.Errorf("worker log has %d evidence lines, want 1", len(found))
	}
}

// judge combines the worker's verdict with what only the harness saw: that
// every deletion was issued while the timer was pending, in order. A run
// whose procedure was not followed proves nothing either way, so it is
// BLOCKED, never FAIL (a FAIL would be a claim about Temporal).
func judge(ev workerEvidence, steps []step, o *outcome) string {
	o.logf("worker verdict %s, tls %s, failures %v", ev.Verdict, ev.TLS, ev.Failures)
	if ev.Verdict == "FAIL" {
		return "FAIL"
	}

	procedureOK := len(steps) == len(disruptionOrder)
	for i, s := range steps {
		if s.Component != disruptionOrder[i] {
			procedureOK = false
		}
		if !s.Issued.ServerClock {
			o.Limitations = append(o.Limitations, s.Component+" deletion time is from the harness clock, not the API server's")
		}
		pending := s.Issued.At.After(ev.History.TimerStarted) && s.Issued.At.Before(ev.History.TimerFired)
		o.logf("%s deletion issued %s: timer pending = %t (started %s, fired %s)", s.Component,
			s.Issued.At.UTC().Format(time.RFC3339Nano), pending,
			ev.History.TimerStarted.UTC().Format(time.RFC3339Nano), ev.History.TimerFired.UTC().Format(time.RFC3339Nano))
		if !pending {
			procedureOK = false
		}
	}
	if !procedureOK {
		o.Limitations = append(o.Limitations, "procedure not met: every deletion must be issued, in order, while the timer is pending; rerun")
		return "BLOCKED"
	}
	o.Limitations = append(o.Limitations, "deletion and timer times come from different cluster nodes' clocks; their agreement is assumed, not measured")

	switch ev.Verdict {
	case "PASS":
		return "PASS"
	case "NOT_EVIDENCE":
		o.Limitations = append(o.Limitations, "the worker's connection to the frontend did not verify TLS ("+ev.TLS+"): not evidence (spec common rules)")
		return "BLOCKED"
	default:
		o.Limitations = append(o.Limitations, "unknown worker verdict "+ev.Verdict)
		return "BLOCKED"
	}
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}
