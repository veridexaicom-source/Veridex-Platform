package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	nsDatabase  = "veridex-database"
	nsMessaging = "veridex-messaging"
	nsDerived   = "veridex-derived"
	// The worker's dedicated, tokenless identity in each of the three
	// namespaces (O10: never `default`).
	workerSA   = "gate14-data-verify"
	workerName = "gate14-data-worker"
	caMount    = "/etc/g14/ca"
)

// target is one service a worker step talks to: its namespace, the Secret
// that holds the gate14 credential, and the Secret whose ca.crt signed the
// server certificate. Only the named keys are exposed to the pod.
type target struct {
	ns        string
	env       []corev1.EnvVar
	caSecret  string
	netLabels map[string]string
	// A different worker than the data worker: its image, tokenless
	// ServiceAccount and app name. Empty means the data worker.
	image, sa, app string
}

func secretEnv(name, secret, key string) corev1.EnvVar {
	return corev1.EnvVar{Name: name, ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: secret}, Key: key,
	}}}
}

// pgTarget is CloudNativePG cluster `cluster` in veridex-database. The CA
// is CloudNativePG's own <cluster>-ca; only its ca.crt is mounted.
func pgTarget(cluster string) target {
	return target{
		ns: nsDatabase,
		env: []corev1.EnvVar{
			secretEnv("G14_PG_USER", "main-gate14-credentials", "username"),
			secretEnv("G14_PG_PASSWORD", "main-gate14-credentials", "password"),
		},
		caSecret:  cluster + "-ca",
		netLabels: map[string]string{"veridex.io/db-client": "main"},
	}
}

func pgHost(cluster string) string { return cluster + "-rw." + nsDatabase + ".svc" }

var natsTarget = target{
	ns:        nsMessaging,
	env:       []corev1.EnvVar{secretEnv("G14_NATS_PASSWORD", "nats-users", "gate14-password")},
	caSecret:  "nats-tls",
	netLabels: map[string]string{"veridex.io/nats-client": "true"},
}

var redisTarget = target{
	ns:        nsDerived,
	env:       []corev1.EnvVar{secretEnv("G14_REDIS_PASSWORD", "redis-cache-users", "gate14-password")},
	caSecret:  "redis-cache-tls",
	netLabels: map[string]string{"veridex.io/redis-client": "true"},
}

// workerJob builds the one-shot Job for a step. Same shape as the G14-C5
// worker Job: Pod Security `restricted`, a dedicated tokenless
// ServiceAccount, one attempt, requests/limits inside every namespace's
// wave6-baseline LimitRange.
func workerJob(t target, image, check, step, nonce string, args []string, deadline time.Duration) *batchv1.Job {
	labels := map[string]string{
		"app.kubernetes.io/name": orDefault(t.app, workerName),
		"veridex.io/check":       strings.ToUpper(check),
		"veridex.io/run-nonce":   nonce,
		"veridex.io/step":        strings.ReplaceAll(step, ":", "."),
	}
	podLabels := map[string]string{}
	for k, v := range labels {
		podLabels[k] = v
	}
	for k, v := range t.netLabels {
		podLabels[k] = v
	}
	no, yes := false, true
	uid := int64(65532)
	dl := int64(deadline / time.Second)
	backoff := int32(0)
	ttl := int32(3600)
	return &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      jobName(check, step, nonce),
			Namespace: t.ns,
			Labels:    labels,
		},
		Spec: batchv1.JobSpec{
			BackoffLimit:            &backoff,
			ActiveDeadlineSeconds:   &dl,
			TTLSecondsAfterFinished: &ttl,
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: podLabels},
				Spec: corev1.PodSpec{
					ServiceAccountName:           orDefault(t.sa, workerSA),
					AutomountServiceAccountToken: &no,
					RestartPolicy:                corev1.RestartPolicyNever,
					SecurityContext: &corev1.PodSecurityContext{
						RunAsNonRoot:   &yes,
						RunAsUser:      &uid,
						RunAsGroup:     &uid,
						SeccompProfile: &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
					},
					Containers: []corev1.Container{{
						Name:  "worker",
						Image: orDefault(t.image, image),
						Args:  append([]string{step2cmd(step)}, args...),
						Env:   t.env,
						VolumeMounts: []corev1.VolumeMount{{
							Name: "ca", MountPath: caMount, ReadOnly: true,
						}},
						Resources: corev1.ResourceRequirements{
							Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("50m"), corev1.ResourceMemory: resource.MustParse("64Mi")},
							Limits:   corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("200m"), corev1.ResourceMemory: resource.MustParse("128Mi")},
						},
						SecurityContext: &corev1.SecurityContext{
							AllowPrivilegeEscalation: &no,
							ReadOnlyRootFilesystem:   &yes,
							Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
						},
					}},
					Volumes: []corev1.Volume{{
						Name: "ca",
						VolumeSource: corev1.VolumeSource{Secret: &corev1.SecretVolumeSource{
							SecretName: t.caSecret,
							// ca.crt only: the same Secret may also hold a
							// private key, which must never reach this pod.
							Items: []corev1.KeyToPath{{Key: "ca.crt", Path: "ca.crt"}},
						}},
					}},
				},
			},
		},
	}
}

func orDefault(v, def string) string {
	if v != "" {
		return v
	}
	return def
}

// Step names are "<subcommand>" or "<subcommand>:<qualifier>", so one check
// can run the same subcommand twice under distinct Job names.
func step2cmd(step string) string {
	if i := strings.Index(step, ":"); i >= 0 {
		return step[:i]
	}
	return step
}

func jobName(check, step, nonce string) string {
	s := strings.NewReplacer(":", "-").Replace(step)
	return strings.ToLower(fmt.Sprintf("g14-%s-%s-%s", check, s, nonce))
}

// runStep creates the step's Job, waits for it, keeps its unedited log as
// evidence, deletes it, and returns the worker's result JSON.
func (h *harness) runStep(ctx context.Context, r *report, t target, check, step string, args []string, timeout time.Duration) (json.RawMessage, error) {
	return h.runStepFollow(ctx, r, t, check, step, args, timeout, nil)
}

// runStepFollow is runStep that, while the Job runs, also hands each line
// of the worker's log to onLine as it appears (E5 acts on one mid-run).
// onLine runs on this goroutine and never after the Job has finished. A
// broken log stream is reopened; it then replays from the start, so onLine
// must ignore lines it has already handled.
func (h *harness) runStepFollow(ctx context.Context, r *report, t target, check, step string, args []string, timeout time.Duration, onLine func(string)) (json.RawMessage, error) {
	job := workerJob(t, h.image, check, step, h.nonce, append(args, "-ca", caMount+"/ca.crt"), timeout+30*time.Second)
	name := job.Name
	r.logf("step %s: create Job %s/%s", step, t.ns, name)
	if _, err := h.k.cs.BatchV1().Jobs(t.ns).Create(ctx, job, metav1.CreateOptions{}); err != nil {
		return nil, fmt.Errorf("create Job %s: %w", name, err)
	}
	defer func() {
		bg := metav1.DeletePropagationBackground
		dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if err := h.k.cs.BatchV1().Jobs(t.ns).Delete(dctx, name, metav1.DeleteOptions{PropagationPolicy: &bg}); err != nil {
			r.logf("step %s: delete Job %s: %v", step, name, err)
		} else {
			r.logf("step %s: Job %s deleted", step, name)
		}
	}()

	deadline := h.now().Add(timeout + 60*time.Second)
	poll := 2 * time.Second
	if onLine != nil {
		// The reaction time to a followed line is part of what E5 measures.
		poll = 250 * time.Millisecond
	}
	var pod *corev1.Pod
	var lines <-chan string
	fctx, stopFollow := context.WithCancel(ctx)
	defer stopFollow()
	for {
		j, err := h.k.cs.BatchV1().Jobs(t.ns).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return nil, err
		}
		if finished(j) {
			break
		}
		if onLine != nil {
			if lines == nil {
				lines = h.startFollow(fctx, t.ns, name)
			}
		drain:
			for lines != nil {
				select {
				case l, ok := <-lines:
					if !ok {
						lines = nil // reopened on the next pass
						break drain
					}
					onLine(l)
				default:
					break drain
				}
			}
		}
		if h.now().After(deadline) {
			pods, _ := h.k.cs.CoreV1().Pods(t.ns).List(ctx, metav1.ListOptions{LabelSelector: "batch.kubernetes.io/job-name=" + name})
			return nil, fmt.Errorf("Job %s did not finish in %s (pod status: %s)", name, timeout, podStatusSummary(pods.Items))
		}
		if err := h.sleep(ctx, poll); err != nil {
			return nil, err
		}
	}
	pods, err := h.k.cs.CoreV1().Pods(t.ns).List(ctx, metav1.ListOptions{LabelSelector: "batch.kubernetes.io/job-name=" + name})
	if err != nil || len(pods.Items) == 0 {
		return nil, fmt.Errorf("Job %s has no pod to read: %v", name, err)
	}
	pod = &pods.Items[0]
	log, err := h.k.logs(ctx, t.ns, pod.Name)
	if err != nil {
		return nil, fmt.Errorf("read log of %s: %w", pod.Name, err)
	}
	r.raw(fmt.Sprintf("worker %s, pod %s/%s on %s (unedited log)", step, t.ns, pod.Name, pod.Spec.NodeName), log)
	return parseWorkerLog(log)
}

// startFollow opens the log stream of the Job's pod once its container
// runs; nil until then.
func (h *harness) startFollow(ctx context.Context, ns, job string) <-chan string {
	pods, err := h.k.cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: "batch.kubernetes.io/job-name=" + job})
	if err != nil || len(pods.Items) == 0 || pods.Items[0].Status.Phase != corev1.PodRunning {
		return nil
	}
	ch, err := h.k.follow(ctx, ns, pods.Items[0].Name)
	if err != nil {
		return nil
	}
	return ch
}

func finished(j *batchv1.Job) bool {
	for _, c := range j.Status.Conditions {
		if (c.Type == batchv1.JobComplete || c.Type == batchv1.JobFailed) && c.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

func podStatusSummary(pods []corev1.Pod) string {
	if len(pods) == 0 {
		return "no pod"
	}
	var parts []string
	for _, p := range pods {
		s := string(p.Status.Phase)
		for _, cs := range p.Status.ContainerStatuses {
			if w := cs.State.Waiting; w != nil {
				s += " " + w.Reason
			}
		}
		parts = append(parts, p.Name+"="+s)
	}
	return strings.Join(parts, ", ")
}

// parseWorkerLog returns the payload of the worker's single result line.
// A G14ERROR line, no result line, or more than one is an error.
func parseWorkerLog(log string) (json.RawMessage, error) {
	var result, errLine []string
	for _, l := range strings.Split(log, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(l, "G14RESULT "):
			result = append(result, strings.TrimPrefix(l, "G14RESULT "))
		case strings.HasPrefix(l, "G14ERROR "):
			errLine = append(errLine, strings.TrimPrefix(l, "G14ERROR "))
		}
	}
	if len(errLine) > 0 {
		var e struct{ Error string }
		if json.Unmarshal([]byte(errLine[0]), &e) == nil && e.Error != "" {
			return nil, errors.New("worker: " + e.Error)
		}
		return nil, errors.New("worker: " + errLine[0])
	}
	if len(result) != 1 {
		return nil, fmt.Errorf("worker log has %d result lines, want exactly 1", len(result))
	}
	if !json.Valid([]byte(result[0])) {
		return nil, errors.New("worker result is not valid JSON")
	}
	return json.RawMessage(result[0]), nil
}

type tlsInfo struct {
	Version  string `json:"version"`
	Verified bool   `json:"verified"`
}

// requireTLS: the acceptance spec refuses a PASS for any run whose client
// did not verify the server certificate.
func requireTLS(r *report, what string, t tlsInfo) bool {
	if !t.Verified {
		r.fail("%s: TLS server certificate not verified; not evidence", what)
		return false
	}
	return true
}
