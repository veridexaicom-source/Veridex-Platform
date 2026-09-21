package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// runner holds the two clients every check needs and the identity of the
// target, resolved once so each check records the same target rather than
// re-deriving it.
type runner struct {
	cfg  config
	s3   *minio.Client
	kube kubernetes.Interface

	// targetIdentity is the kube-system namespace UID plus the API server
	// URL. The skill (section 5) makes a check whose identity does not match
	// the ledger's recorded cluster identity a FAIL with "wrong cluster", so
	// it is captured before any check runs and copied into every evidence
	// file.
	targetIdentity string
}

func newRunner(ctx context.Context, cfg config) (*runner, error) {
	kube, restCfg, err := newKubeClient(cfg)
	if err != nil {
		return nil, err
	}

	ns, err := kube.CoreV1().Namespaces().Get(ctx, "kube-system", metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("read kube-system namespace UID: %w", err)
	}
	identity := fmt.Sprintf("kube-system namespace UID %s; API %s", ns.UID, restCfg.Host)

	s3, err := newS3Client(cfg)
	if err != nil {
		return nil, err
	}

	return &runner{cfg: cfg, s3: s3, kube: kube, targetIdentity: identity}, nil
}

func newKubeClient(cfg config) (kubernetes.Interface, *rest.Config, error) {
	var restCfg *rest.Config
	var err error

	path := cfg.kubeconfig
	if path == "" {
		path = os.Getenv("KUBECONFIG")
	}
	if path == "" {
		// No kubeconfig named anywhere: the harness may be running as a Job
		// inside the cluster it is testing.
		restCfg, err = rest.InClusterConfig()
		if err != nil {
			return nil, nil, fmt.Errorf("no kubeconfig given and not running in-cluster: %w", err)
		}
	} else {
		rules := &clientcmd.ClientConfigLoadingRules{ExplicitPath: path}
		overrides := &clientcmd.ConfigOverrides{}
		if cfg.kubeContext != "" {
			overrides.CurrentContext = cfg.kubeContext
		}
		restCfg, err = clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, overrides).ClientConfig()
		if err != nil {
			return nil, nil, fmt.Errorf("load kubeconfig %s: %w", path, err)
		}
	}

	client, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		return nil, nil, fmt.Errorf("build kubernetes client: %w", err)
	}
	return client, restCfg, nil
}

func newS3Client(cfg config) (*minio.Client, error) {
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
	switch {
	case cfg.insecure:
		// Recorded in the evidence file's limitations, not silent.
		tlsCfg.InsecureSkipVerify = true
	default:
		pem, err := os.ReadFile(cfg.caCertFile)
		if err != nil {
			return nil, fmt.Errorf("read CA file %s: %w", cfg.caCertFile, err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("no certificate found in %s", cfg.caCertFile)
		}
		tlsCfg.RootCAs = pool
	}

	transport := &http.Transport{
		TLSClientConfig: tlsCfg,
		// A hard-stopped instance must surface as a fast error the check can
		// observe, not as a connection hanging until the run deadline.
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       30 * time.Second,
	}

	client, err := minio.New(cfg.endpoint, &minio.Options{
		Creds:     credentials.NewStaticV4(cfg.accessKey, cfg.secretKey, ""),
		Secure:    true,
		Transport: transport,
	})
	if err != nil {
		return nil, fmt.Errorf("create minio client for %s: %w", cfg.endpoint, err)
	}
	return client, nil
}

// minioPods returns the StatefulSet's pods sorted by name, so pod ordinals
// line up with the drive ordinals in the evidence.
func (r *runner) minioPods(ctx context.Context) ([]corev1.Pod, error) {
	list, err := r.kube.CoreV1().Pods(r.cfg.namespace).List(ctx, metav1.ListOptions{
		LabelSelector: "app.kubernetes.io/name=minio",
	})
	if err != nil {
		return nil, fmt.Errorf("list minio pods in %s: %w", r.cfg.namespace, err)
	}
	pods := list.Items
	sort.Slice(pods, func(i, j int) bool { return pods[i].Name < pods[j].Name })
	return pods, nil
}

// ensureBucket creates the acceptance bucket if it is absent. It refuses a
// bucket name that does not look like a throwaway: these checks delete every
// object they find at the end, and pointing them at a production bucket would
// be a data-loss incident rather than a test.
func (r *runner) ensureBucket(ctx context.Context) error {
	if !strings.Contains(r.cfg.bucket, "acceptance") && !strings.Contains(r.cfg.bucket, "test") {
		return fmt.Errorf("refusing bucket %q: the acceptance bucket name must contain \"acceptance\" or \"test\" so these checks can never be aimed at a production bucket", r.cfg.bucket)
	}
	exists, err := r.s3.BucketExists(ctx, r.cfg.bucket)
	if err != nil {
		return fmt.Errorf("stat bucket %s: %w", r.cfg.bucket, err)
	}
	if exists {
		return nil
	}
	if err := r.s3.MakeBucket(ctx, r.cfg.bucket, minio.MakeBucketOptions{}); err != nil {
		return fmt.Errorf("create bucket %s: %w", r.cfg.bucket, err)
	}
	return nil
}
