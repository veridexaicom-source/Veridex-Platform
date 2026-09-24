package main

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

const (
	natsSelector   = "app.kubernetes.io/name=nats,app.kubernetes.io/instance=nats,app.kubernetes.io/component=nats"
	e5LeaderPrefix = "G14E5LEADER "
	// Longest the worker can take: 30 s to form, 10 s warm-up, 5 min from
	// the leader line for rejoin, 90 s to read back and clean up.
	e5StepTimeout = 9 * time.Minute
)

// NATS server_name is the pod name (nats.yaml: SERVER_NAME=$(POD_NAME)).
var natsPodRE = regexp.MustCompile(`^nats-[0-9]+$`)

// prerequisites of G14-E5, in the order the spec lists them.
var e5Prereqs = []string{"G14-C2", "G14-C4", "G14-C5"}

type e5Result struct {
	TLS                 tlsInfo       `json:"tls"`
	Stream              string        `json:"stream"`
	OldLeader           string        `json:"old_leader"`
	AnnouncedUTC        string        `json:"announced_utc"`
	NewLeader           string        `json:"new_leader"`
	NewLeaderMS         int64         `json:"new_leader_ms"`
	RejoinMS            int64         `json:"rejoin_ms"`
	AckedAfterNewLeader int           `json:"acked_after_new_leader"`
	StreamDeleted       bool          `json:"stream_deleted"`
	DeleteError         string        `json:"delete_error"`
	Checks              []namedResult `json:"checks"`
}

// e5Deletion is what the harness did to the leader, once.
type e5Deletion struct {
	attempted bool
	pod       string
	uid       types.UID
	node      string
	lineAt    time.Time // harness clock: leader line read
	deletedAt time.Time // harness clock: delete accepted
}

// runE5 — "recovery tests". The three prerequisite checks are judged from
// their evidence files; the NATS recovery test runs live.
func (h *harness) runE5(ctx context.Context, r *report) {
	// Prerequisites first: nothing is disrupted for a gate check that
	// cannot pass anyway.
	ok := true
	for _, c := range e5Prereqs {
		path := h.prereqEvidence[c]
		pass, detail, err := prereqPassed(path, c)
		if err != nil {
			r.block("%s evidence: %v", c, err)
			return
		}
		r.assert(c+" passed", pass, "%s", detail)
		ok = ok && pass
	}
	if !ok {
		r.logf("a prerequisite did not pass; the NATS recovery test was not run and no pod was deleted")
		return
	}

	sts, err := h.k.cs.AppsV1().StatefulSets(nsMessaging).Get(ctx, "nats", metav1.GetOptions{})
	if err != nil {
		r.block("read StatefulSet nats: %v", err)
		return
	}
	if want := replicas(sts.Spec.Replicas); want != 3 || sts.Status.ReadyReplicas != 3 {
		r.block("precondition: StatefulSet nats is not 3/3 ready (replicas=%d ready=%d)", want, sts.Status.ReadyReplicas)
		return
	}
	before, err := h.natsPods(ctx)
	if err != nil {
		r.block("list NATS pods: %v", err)
		return
	}
	r.logf("NATS pods before: %s", describePods(before))

	var del e5Deletion
	onLine := func(line string) {
		name, found := strings.CutPrefix(strings.TrimSpace(line), e5LeaderPrefix)
		if !found || del.attempted {
			return
		}
		del.attempted = true
		del.lineAt = h.now()
		h.deleteLeader(ctx, r, name, &del)
	}
	raw, err := h.runStepFollow(ctx, r, natsTarget, "e5", "nats-e5",
		[]string{"-url", natsURL, "-nonce", h.nonce, "-peers", natsPeers()}, e5StepTimeout, onLine)
	if err != nil {
		switch {
		case !del.attempted && strings.Contains(err.Error(), "precondition:"):
			r.block("%v", err)
		default:
			r.fail("nats-e5: %v", err)
		}
		return
	}
	if !del.attempted {
		r.fail("the worker finished without naming a leader; nothing was deleted")
		return
	}
	res, err := decode[e5Result](raw)
	if err != nil {
		r.fail("decode nats-e5: %v", err)
		return
	}
	if !requireTLS(r, "nats-e5", res.TLS) {
		return
	}
	if del.pod == "" {
		// deleteLeader refused and recorded why.
		return
	}
	// The pod deleted must be the one the worker measured as leader.
	if res.OldLeader != del.pod {
		r.fail("worker measured leader %q, harness deleted %q", res.OldLeader, del.pod)
		return
	}
	if len(res.Checks) != 4 {
		r.fail("worker judged %d NATS clauses, the spec has 4", len(res.Checks))
		return
	}
	for _, c := range res.Checks {
		r.assert("NATS "+c.Name, c.Pass, "%s", c.Detail)
	}
	// Step 3 says keep publishing through the failover; a run in which
	// nothing was acknowledged after it did not test that.
	if res.AckedAfterNewLeader == 0 {
		r.fail("no publish was acknowledged after the new leader; step 3 was not carried out")
	}

	// The worker's rejoin clause reads NATS's own view. Independently of
	// it, the deleted pod must be back as a new, Ready pod.
	after, err := h.natsPods(ctx)
	if err != nil {
		r.fail("list NATS pods after the test: %v", err)
		return
	}
	r.logf("NATS pods after: %s", describePods(after))
	replaced := false
	for i := range after {
		p := &after[i]
		if p.Name == del.pod && p.UID != del.uid && p.DeletionTimestamp == nil && podReady(p) {
			replaced = true
		}
	}
	if !replaced {
		r.fail("pod %s was not replaced by a new Ready pod (deleted UID %s)", del.pod, del.uid)
	}
	if res.StreamDeleted {
		r.logf("afterwards: stream %s deleted", res.Stream)
	} else {
		r.logf("afterwards: stream %s NOT deleted: %s", res.Stream, res.DeleteError)
		r.limit("stream %s was not deleted (%s)", res.Stream, res.DeleteError)
	}
	r.limit("leadership and rejoin times are measured on the worker's clock from the leader line, which precedes the deletion by the harness's reaction time (here %s from reading the line to the delete being accepted, plus log delivery); the measured times are therefore upper bounds",
		del.deletedAt.Sub(del.lineAt).Round(time.Millisecond))
	r.limit("healthz is read from the worker pod over HTTPS on 8222; the declared (not yet enforced, O10) nats-peers policy admits 8222 from the host only, so this path must move before Gate 33 enforces it")
	r.limit("this tests R3 failover only; JetStream has no backup (acceptance spec G14-E4 open question)")
}

// deleteLeader deletes the named NATS pod with grace period 0, and only
// when it is one of exactly three Ready NATS pods: taking out a second
// peer would cost quorum, which is not what this test is for.
func (h *harness) deleteLeader(ctx context.Context, r *report, name string, del *e5Deletion) {
	r.logf("worker named stream leader %q", name)
	if !natsPodRE.MatchString(name) {
		r.fail("refused to delete: %q is not a NATS pod name", name)
		return
	}
	sts, err := h.k.cs.AppsV1().StatefulSets(nsMessaging).Get(ctx, "nats", metav1.GetOptions{})
	if err != nil {
		r.fail("refused to delete: read StatefulSet nats: %v", err)
		return
	}
	if replicas(sts.Spec.Replicas) != 3 || sts.Status.ReadyReplicas != 3 {
		r.fail("refused to delete: StatefulSet nats is not 3/3 ready at the moment of deletion")
		return
	}
	pods, err := h.natsPods(ctx)
	if err != nil {
		r.fail("refused to delete: list NATS pods: %v", err)
		return
	}
	var target *corev1.Pod
	readyCount := 0
	for i := range pods {
		p := &pods[i]
		if p.DeletionTimestamp == nil && podReady(p) {
			readyCount++
		}
		if p.Name == name {
			target = p
		}
	}
	if readyCount != 3 || target == nil || target.DeletionTimestamp != nil || !podReady(target) {
		r.fail("refused to delete %s: want it among exactly 3 Ready NATS pods, have %s", name, describePods(pods))
		return
	}
	zero := int64(0)
	uid := target.UID
	err = h.k.cs.CoreV1().Pods(nsMessaging).Delete(ctx, name, metav1.DeleteOptions{
		GracePeriodSeconds: &zero,
		Preconditions:      &metav1.Preconditions{UID: &uid},
	})
	if err != nil {
		r.fail("delete pod %s/%s: %v", nsMessaging, name, err)
		return
	}
	del.pod, del.uid, del.node, del.deletedAt = name, uid, target.Spec.NodeName, h.now()
	r.logf("deleted pod %s/%s (uid %s, node %s) with grace period 0 at %s, %s after reading the leader line",
		nsMessaging, name, uid, del.node, del.deletedAt.UTC().Format(time.RFC3339Nano), del.deletedAt.Sub(del.lineAt).Round(time.Millisecond))
}

func (h *harness) natsPods(ctx context.Context) ([]corev1.Pod, error) {
	l, err := h.k.cs.CoreV1().Pods(nsMessaging).List(ctx, metav1.ListOptions{LabelSelector: natsSelector})
	if err != nil {
		return nil, err
	}
	return l.Items, nil
}

func describePods(ps []corev1.Pod) string {
	var parts []string
	for _, p := range ps {
		s := fmt.Sprintf("%s(uid %s, node %s, ready=%v", p.Name, p.UID, p.Spec.NodeName, podReady(&p))
		if p.DeletionTimestamp != nil {
			s += ", terminating"
		}
		parts = append(parts, s+")")
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

func replicas(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}

// prereqPassed reads a check's evidence file header. It counts as passed
// only if it is a live Gate 14 result for that check, PASS, against the
// ledger's cluster. An unreadable file is an error, not a FAIL.
func prereqPassed(path, check string) (bool, string, error) {
	if path == "" {
		return false, "", fmt.Errorf("no evidence file given")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return false, "", err
	}
	hdr := map[string]string{}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		if strings.TrimSpace(l) == "" {
			break
		}
		if k, v, ok := strings.Cut(l, ": "); ok {
			hdr[k] = strings.TrimSpace(v)
		}
	}
	var why []string
	if hdr["gate"] != "14" {
		why = append(why, "gate is not 14")
	}
	if hdr["check"] != check {
		why = append(why, fmt.Sprintf("check is %q", hdr["check"]))
	}
	if hdr["proof_class"] != "live" {
		why = append(why, "proof_class is not live")
	}
	if !strings.Contains(hdr["target_identity"], ledgerKubeSystemUID) {
		why = append(why, "target is not the ledger's cluster")
	}
	if hdr["result"] != "PASS" {
		why = append(why, fmt.Sprintf("result is %q", hdr["result"]))
	}
	detail := fmt.Sprintf("%s: check=%s result=%s captured_utc=%s repo_commit=%s run_nonce=%s",
		path, orUnknown(hdr["check"]), orUnknown(hdr["result"]), orUnknown(hdr["captured_utc"]), orUnknown(hdr["repo_commit"]), orUnknown(hdr["run_nonce"]))
	if len(why) > 0 {
		detail += "; not accepted: " + strings.Join(why, ", ")
	}
	return len(why) == 0, detail, nil
}
