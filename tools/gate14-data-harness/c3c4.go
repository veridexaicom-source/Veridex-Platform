package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	natsURL       = "tls://nats.veridex-messaging.svc:4222"
	redisAddr     = "redis-cache.veridex-derived.svc:6379"
	redisSelector = "app.kubernetes.io/name=redis-cache"
	redisKeys     = 1000
	redisReady    = 120 * time.Second
)

func natsPeers() string {
	var p []string
	for i := range 3 {
		p = append(p, fmt.Sprintf("nats-%d.nats-headless.veridex-messaging.svc.cluster.local:8222", i))
	}
	return strings.Join(p, ",")
}

type namedResult struct {
	Name   string `json:"name"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail"`
}

type c3Result struct {
	TLS           tlsInfo       `json:"tls"`
	Stream        string        `json:"stream"`
	StreamDeleted bool          `json:"stream_deleted"`
	DeleteError   string        `json:"delete_error"`
	Checks        []namedResult `json:"checks"`
	Pass          bool          `json:"pass"`
}

// runC3 — "NATS redelivery". The worker carries out the whole procedure
// and judges each PASS clause; the harness checks the StatefulSet
// precondition, re-reads every clause, and refuses a result without
// verified TLS.
func (h *harness) runC3(ctx context.Context, r *report) {
	sts, err := h.k.cs.AppsV1().StatefulSets(nsMessaging).Get(ctx, "nats", metav1.GetOptions{})
	if err != nil {
		r.block("read StatefulSet nats: %v", err)
		return
	}
	want := int32(0)
	if sts.Spec.Replicas != nil {
		want = *sts.Spec.Replicas
	}
	r.logf("StatefulSet nats: replicas=%d ready=%d", want, sts.Status.ReadyReplicas)
	if want != 3 || sts.Status.ReadyReplicas != 3 {
		r.block("precondition: StatefulSet nats is not 3/3 ready")
		return
	}
	raw, err := h.runStep(ctx, r, natsTarget, "c3", "nats-c3", []string{"-url", natsURL, "-nonce", h.nonce, "-peers", natsPeers()}, 5*time.Minute)
	if err != nil {
		// The healthz precondition is enforced inside the worker.
		if strings.Contains(err.Error(), "precondition:") {
			r.block("%v", err)
		} else {
			r.fail("nats-c3: %v", err)
		}
		return
	}
	res, err := decode[c3Result](raw)
	if err != nil {
		r.fail("decode nats-c3: %v", err)
		return
	}
	if !requireTLS(r, "nats-c3", res.TLS) {
		return
	}
	if len(res.Checks) != 4 {
		r.fail("worker judged %d clauses, the spec has 4", len(res.Checks))
		return
	}
	for _, c := range res.Checks {
		r.assert(c.Name, c.Pass, "%s", c.Detail)
	}
	if res.StreamDeleted {
		r.logf("afterwards: stream %s deleted", res.Stream)
	} else {
		r.logf("afterwards: stream %s NOT deleted: %s", res.Stream, res.DeleteError)
		r.limit("stream %s was not deleted (%s)", res.Stream, res.DeleteError)
	}
	r.limit("healthz is read from the worker pod over HTTPS on 8222; the declared (not yet enforced, O10) nats-peers policy admits 8222 from the host only, so this path must move before Gate 33 enforces it")
}

type streamPrint struct {
	Name     string `json:"name"`
	Messages uint64 `json:"messages"`
	FirstSeq uint64 `json:"first_seq"`
	LastSeq  uint64 `json:"last_seq"`
}

type natsFingerprint struct {
	TLS     tlsInfo       `json:"tls"`
	Streams []streamPrint `json:"streams"`
}

type pgFingerprint struct {
	TLS         tlsInfo     `json:"tls"`
	Fingerprint fingerprint `json:"fingerprint"`
}

type redisResult struct {
	TLS      tlsInfo `json:"tls"`
	Keys     int     `json:"keys"`
	Written  int     `json:"written"`
	Existing int     `json:"existing"`
}

type durable struct {
	PG       fingerprint
	Streams  []streamPrint
	Restarts map[string]int32 // "<ns>/<pod>/<container>" -> restartCount
}

func (h *harness) durableFingerprint(ctx context.Context, r *report, when string) (durable, error) {
	var d durable
	raw, err := h.runStep(ctx, r, pgTarget(mainCluster), "c4", "pg-fingerprint:"+when, []string{"-host", pgHost(mainCluster)}, stepTimeout)
	if err != nil {
		return d, fmt.Errorf("PostgreSQL fingerprint: %w", err)
	}
	pg, err := decode[pgFingerprint](raw)
	if err != nil {
		return d, err
	}
	if !pg.TLS.Verified {
		return d, fmt.Errorf("PostgreSQL fingerprint: TLS not verified")
	}
	d.PG = pg.Fingerprint
	raw, err = h.runStep(ctx, r, natsTarget, "c4", "nats-fingerprint:"+when, []string{"-url", natsURL}, stepTimeout)
	if err != nil {
		return d, fmt.Errorf("JetStream fingerprint: %w", err)
	}
	js, err := decode[natsFingerprint](raw)
	if err != nil {
		return d, err
	}
	if !js.TLS.Verified {
		return d, fmt.Errorf("JetStream fingerprint: TLS not verified")
	}
	d.Streams = js.Streams
	d.Restarts = map[string]int32{}
	for _, ns := range []string{nsDatabase, nsMessaging} {
		pods, err := h.k.cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{})
		if err != nil {
			return d, err
		}
		for _, p := range pods.Items {
			// The check's own worker pods come and go; they are not durable.
			if p.Labels["app.kubernetes.io/name"] == workerName || p.Status.Phase == corev1.PodSucceeded {
				continue
			}
			for _, cs := range p.Status.ContainerStatuses {
				d.Restarts[ns+"/"+p.Name+"/"+cs.Name] = cs.RestartCount
			}
		}
	}
	r.logf("durable fingerprint (%s): g14_markers count=%d md5=%s; G14_* streams=%v; %d containers in %s and %s",
		when, d.PG.Count, d.PG.MD5, d.Streams, len(d.Restarts), nsDatabase, nsMessaging)
	return d, nil
}

// runC4 — "Redis loss causes no durable loss".
func (h *harness) runC4(ctx context.Context, r *report) {
	// Step 1.
	before, err := h.durableFingerprint(ctx, r, "before")
	if err != nil {
		r.block("step 1: %v", err)
		return
	}
	if !before.PG.TableExists {
		r.block("step 1: g14_markers does not exist yet; the PostgreSQL fingerprint would be empty (run C1 first)")
		return
	}
	if len(before.Streams) == 0 {
		r.limit("no G14_* JetStream stream existed (C3 deletes its stream), so the JetStream fingerprint compared two empty sets")
	}

	// Step 2.
	raw, err := h.runStep(ctx, r, redisTarget, "c4", "redis-write", []string{"-addr", redisAddr, "-nonce", h.nonce, "-n", fmt.Sprint(redisKeys)}, stepTimeout)
	if err != nil {
		r.block("step 2 (write %d keys): %v", redisKeys, err)
		return
	}
	w, err := decode[redisResult](raw)
	if err != nil {
		r.fail("decode redis-write: %v", err)
		return
	}
	if !requireTLS(r, "redis-write", w.TLS) {
		return
	}
	r.logf("step 2: wrote %d keys g14:%s:<i>; %d exist (TLS %s verified)", w.Written, h.nonce, w.Existing, w.TLS.Version)

	// Step 3.
	pods, err := h.k.cs.CoreV1().Pods(nsDerived).List(ctx, metav1.ListOptions{LabelSelector: redisSelector})
	if err != nil || len(pods.Items) != 1 {
		r.fail("step 3: expected exactly one Redis pod, found %d (%v)", len(pods.Items), err)
		return
	}
	old := pods.Items[0]
	zero := int64(0)
	deletedAt := h.now()
	if err := h.k.cs.CoreV1().Pods(nsDerived).Delete(ctx, old.Name, metav1.DeleteOptions{GracePeriodSeconds: &zero}); err != nil {
		r.fail("step 3: delete Redis pod %s: %v", old.Name, err)
		return
	}
	r.logf("step 3: deleted pod %s/%s (uid %s, node %s) with grace period 0 at %s", nsDerived, old.Name, old.UID, old.Spec.NodeName, deletedAt.UTC().Format(time.RFC3339Nano))

	// Step 4.
	var repl *corev1.Pod
	for h.now().Sub(deletedAt) < redisReady {
		pods, err := h.k.cs.CoreV1().Pods(nsDerived).List(ctx, metav1.ListOptions{LabelSelector: redisSelector})
		if err == nil {
			for i := range pods.Items {
				p := &pods.Items[i]
				if p.UID != old.UID && p.DeletionTimestamp == nil && podReady(p) {
					repl = p
				}
			}
		}
		if repl != nil {
			break
		}
		if h.sleep(ctx, 2*time.Second) != nil {
			break
		}
	}
	took := h.now().Sub(deletedAt)
	name := "<none>"
	if repl != nil {
		name = fmt.Sprintf("%s (uid %s, node %s)", repl.Name, repl.UID, repl.Spec.NodeName)
	}
	r.assert("replacement Redis pod Ready within 120 s", repl != nil, "replacement %s after %s", name, took.Round(time.Second))
	if repl == nil {
		return
	}

	raw, err = h.runStep(ctx, r, redisTarget, "c4", "redis-exists", []string{"-addr", redisAddr, "-nonce", h.nonce, "-n", fmt.Sprint(redisKeys)}, stepTimeout)
	if err != nil {
		r.fail("EXISTS after the loss: %v", err)
		return
	}
	e, err := decode[redisResult](raw)
	if err != nil {
		r.fail("decode redis-exists: %v", err)
		return
	}
	if !requireTLS(r, "redis-exists", e.TLS) {
		return
	}
	r.assert("EXISTS returns 0 for all 1000 keys", e.Keys == redisKeys && e.Existing == 0, "checked=%d existing=%d", e.Keys, e.Existing)

	after, err := h.durableFingerprint(ctx, r, "after")
	if err != nil {
		r.fail("durable fingerprint after: %v", err)
		return
	}
	r.assert("PostgreSQL fingerprint identical before and after", before.PG == after.PG,
		"before count=%d md5=%s; after count=%d md5=%s", before.PG.Count, before.PG.MD5, after.PG.Count, after.PG.MD5)
	r.assert("JetStream fingerprint identical before and after", fmt.Sprint(before.Streams) == fmt.Sprint(after.Streams),
		"before=%v after=%v", before.Streams, after.Streams)
	changed := restartDiff(before.Restarts, after.Restarts)
	r.assert("no restartCount changed in veridex-database or veridex-messaging", len(changed) == 0,
		"%d containers compared; changed or replaced: %v", len(before.Restarts), changed)
}

func podReady(p *corev1.Pod) bool {
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodReady && c.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

// restartDiff lists containers whose restartCount changed, plus any that
// appeared or disappeared: a replaced pod is a restart the counter would
// not show.
func restartDiff(before, after map[string]int32) []string {
	var out []string
	for k, v := range before {
		a, ok := after[k]
		switch {
		case !ok:
			out = append(out, k+" gone")
		case a != v:
			out = append(out, fmt.Sprintf("%s %d->%d", k, v, a))
		}
	}
	for k := range after {
		if _, ok := before[k]; !ok {
			out = append(out, k+" new")
		}
	}
	sort.Strings(out)
	return out
}
