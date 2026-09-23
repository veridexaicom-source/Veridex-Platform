package main

import (
	"context"
	"fmt"
	"io"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// cluster is every Kubernetes operation the harness performs, so tests can
// substitute a fake that also serves pod logs (client-go's fake cannot).
type cluster interface {
	APIHost() string
	KubeSystemUID(ctx context.Context) (string, error)
	CreateJob(ctx context.Context, job *batchv1.Job) error
	DeleteJob(ctx context.Context, name string) error
	// JobPod returns the Job's pod, or nil if it has none yet.
	JobPod(ctx context.Context, jobName string) (*corev1.Pod, error)
	PodLogs(ctx context.Context, pod string) (string, error)
	// JobFinished reports whether the Job has a Complete or Failed condition.
	JobFinished(ctx context.Context, name string) (bool, error)
	ComponentPods(ctx context.Context, component string) ([]corev1.Pod, error)
	// DeletePod deletes a pod and returns when the API server accepted it,
	// as that server's clock records it where possible.
	DeletePod(ctx context.Context, name string) (deleteTime, error)
}

// deleteTime is when a deletion was issued. serverClock is false when the
// time came from this machine because the API server's record was gone.
type deleteTime struct {
	At          time.Time
	ServerClock bool
}

type kubeCluster struct {
	kube kubernetes.Interface
	host string
	ns   string
}

func newKubeCluster(kubeconfig, context, ns string) (*kubeCluster, error) {
	rules := &clientcmd.ClientConfigLoadingRules{ExplicitPath: kubeconfig}
	overrides := &clientcmd.ConfigOverrides{CurrentContext: context}
	restCfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, overrides).ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("load kubeconfig %s: %w", kubeconfig, err)
	}
	kube, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		return nil, err
	}
	return &kubeCluster{kube: kube, host: restCfg.Host, ns: ns}, nil
}

func (k *kubeCluster) APIHost() string { return k.host }

func (k *kubeCluster) KubeSystemUID(ctx context.Context) (string, error) {
	ns, err := k.kube.CoreV1().Namespaces().Get(ctx, "kube-system", metav1.GetOptions{})
	if err != nil {
		return "", err
	}
	return string(ns.UID), nil
}

func (k *kubeCluster) CreateJob(ctx context.Context, job *batchv1.Job) error {
	_, err := k.kube.BatchV1().Jobs(k.ns).Create(ctx, job, metav1.CreateOptions{})
	return err
}

func (k *kubeCluster) DeleteJob(ctx context.Context, name string) error {
	bg := metav1.DeletePropagationBackground
	return k.kube.BatchV1().Jobs(k.ns).Delete(ctx, name, metav1.DeleteOptions{PropagationPolicy: &bg})
}

func (k *kubeCluster) JobPod(ctx context.Context, jobName string) (*corev1.Pod, error) {
	pods, err := k.kube.CoreV1().Pods(k.ns).List(ctx, metav1.ListOptions{LabelSelector: "batch.kubernetes.io/job-name=" + jobName})
	if err != nil || len(pods.Items) == 0 {
		return nil, err
	}
	return &pods.Items[0], nil
}

func (k *kubeCluster) PodLogs(ctx context.Context, pod string) (string, error) {
	rc, err := k.kube.CoreV1().Pods(k.ns).GetLogs(pod, &corev1.PodLogOptions{}).Stream(ctx)
	if err != nil {
		return "", err
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	return string(b), err
}

func (k *kubeCluster) JobFinished(ctx context.Context, name string) (bool, error) {
	job, err := k.kube.BatchV1().Jobs(k.ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return false, err
	}
	for _, c := range job.Status.Conditions {
		if (c.Type == batchv1.JobComplete || c.Type == batchv1.JobFailed) && c.Status == corev1.ConditionTrue {
			return true, nil
		}
	}
	return false, nil
}

func (k *kubeCluster) ComponentPods(ctx context.Context, component string) ([]corev1.Pod, error) {
	pods, err := k.kube.CoreV1().Pods(k.ns).List(ctx, metav1.ListOptions{
		LabelSelector: "app.kubernetes.io/name=temporal,app.kubernetes.io/component=" + component,
	})
	if err != nil {
		return nil, err
	}
	return pods.Items, nil
}

func (k *kubeCluster) DeletePod(ctx context.Context, name string) (deleteTime, error) {
	local := time.Now()
	if err := k.kube.CoreV1().Pods(k.ns).Delete(ctx, name, metav1.DeleteOptions{}); err != nil {
		return deleteTime{}, err
	}
	// The API server sets deletionTimestamp = request time + grace period,
	// on a cluster node's clock, which is what Temporal's event times come
	// from too. That the node clocks agree with each other is assumed here,
	// not checked; the evidence says so.
	p, err := k.kube.CoreV1().Pods(k.ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil || p.DeletionTimestamp == nil || p.DeletionGracePeriodSeconds == nil {
		return deleteTime{At: local}, nil
	}
	return deleteTime{At: p.DeletionTimestamp.Add(-time.Duration(*p.DeletionGracePeriodSeconds) * time.Second), ServerClock: true}, nil
}
