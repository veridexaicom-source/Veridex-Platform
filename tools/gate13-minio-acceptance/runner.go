package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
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
	cfg     config
	s3      *minio.Client
	kube    kubernetes.Interface
	restCfg *rest.Config

	// runPrefix isolates this invocation's objects inside the acceptance
	// bucket. Without it, G13-C6 reconciles a bucket-wide listing against
	// only what this run wrote, so leftovers from an earlier or interrupted
	// run make the count mismatch and the check fails for a reason that has
	// nothing to do with MinIO.
	runPrefix string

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

	// Timestamp plus randomness: the timestamp makes the prefix readable in
	// the evidence, the random suffix keeps two runs started inside the same
	// second from sharing one.
	var nonce [4]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, fmt.Errorf("generate run nonce: %w", err)
	}
	prefix := fmt.Sprintf("gate13/%s-%s/",
		time.Now().UTC().Format("20060102T150405Z"), hex.EncodeToString(nonce[:]))

	return &runner{cfg: cfg, s3: s3, kube: kube, restCfg: restCfg, targetIdentity: identity, runPrefix: prefix}, nil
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

	// Run the harness from outside the cluster without weakening TLS.
	//
	// The server certificate carries DNS names only -- no IP SAN -- so pointing
	// -endpoint at a forwarded 127.0.0.1 would fail hostname verification, and
	// the only way through would be -insecure, which makes the run worthless as
	// evidence. Instead the endpoint stays the real service name, so SNI and
	// certificate verification are performed against that name exactly as an
	// in-cluster client would, and only the TCP destination is redirected to
	// the tunnel.
	//
	// What this does NOT exercise: cluster DNS resolution, NetworkPolicy on the
	// path to MinIO, and Service load-balancing (a port-forward pins one
	// backing pod). Recorded in the evidence limitations rather than left for a
	// reader to infer.
	if cfg.dialOverride != "" {
		target := cfg.dialOverride
		dialer := &net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}
		transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, target)
		}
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

// key namespaces an object key under this run's prefix.
func (r *runner) key(suffix string) string { return r.runPrefix + suffix }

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

// vmQueryScalar issues one PromQL instant query through the same
// vm-readonly Kubernetes-API proxy path the repository's Python capture
// scripts use (kubectl get --raw .../vm-readonly:http/proxy/...). It uses
// rest.HTTPClientFor rather than a typed clientset's RESTClient(): the
// latter is configured with a NegotiatedSerializer for Kubernetes API
// objects and rejects an arbitrary proxied response body ("the server
// rejected our request for an unknown reason", confirmed live against this
// cluster) -- HTTPClientFor gives a plain *http.Client carrying the same
// TLS and bearer-token auth as the kubeconfig, which is what a raw GET
// needs. It returns the minimum value across every returned series, so a
// caller asking "are all drives online" gets the worst reporting server,
// not an average or the first one listed. An empty result or a query error
// is reported as an error, not silently treated as healthy.
func vmQueryScalar(ctx context.Context, restCfg *rest.Config, promql string) (float64, error) {
	httpClient, err := rest.HTTPClientFor(restCfg)
	if err != nil {
		return 0, fmt.Errorf("build HTTP client from kubeconfig: %w", err)
	}
	path := "/api/v1/namespaces/monitoring/services/vm-readonly:http/proxy/api/v1/query?query=" +
		url.QueryEscape(promql)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(restCfg.Host, "/")+path, nil)
	if err != nil {
		return 0, fmt.Errorf("build request for %q: %w", promql, err)
	}
	httpResp, err := httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("query %q: %w", promql, err)
	}
	defer httpResp.Body.Close()
	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return 0, fmt.Errorf("read response to %q: %w", promql, err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("query %q: HTTP %d: %s", promql, httpResp.StatusCode, string(raw))
	}
	var parsed struct {
		Status string `json:"status"`
		Data   struct {
			Result []struct {
				Value [2]interface{} `json:"value"`
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return 0, fmt.Errorf("parse response to %q: %w", promql, err)
	}
	if parsed.Status != "success" {
		return 0, fmt.Errorf("query %q returned status %q", promql, parsed.Status)
	}
	if len(parsed.Data.Result) == 0 {
		return 0, fmt.Errorf("query %q returned no series", promql)
	}
	min := math.Inf(1)
	for _, r := range parsed.Data.Result {
		s, ok := r.Value[1].(string)
		if !ok {
			return 0, fmt.Errorf("query %q: unexpected value type", promql)
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, fmt.Errorf("query %q: %w", promql, err)
		}
		if v < min {
			min = v
		}
	}
	return min, nil
}

// driveHealthOK reports whether every MinIO server currently sees all 4
// drives online and none offline. Used immediately before a destructive
// kill: a pod's own /minio/health/cluster readiness returns 200 as long as
// the SET still has write quorum, so it stays green with one drive already
// offline or healing -- readiness alone cannot tell "healthy" from
// "degraded but still serving". This queries MinIO's own drive-count
// metrics instead, which is what actually determines whether a further
// loss would drop the set below write quorum. Found missing by the genuine
// Tier 2 review of the first pre-kill check, 2026-09-27.
func driveHealthOK(ctx context.Context, restCfg *rest.Config) (bool, string, error) {
	online, err := vmQueryScalar(ctx, restCfg, "min(minio_cluster_drive_online_total)")
	if err != nil {
		return false, "", fmt.Errorf("drive-online query: %w", err)
	}
	offline, err := vmQueryScalar(ctx, restCfg, "max(minio_cluster_drive_offline_total)")
	if err != nil {
		return false, "", fmt.Errorf("drive-offline query: %w", err)
	}
	detail := fmt.Sprintf("min(online)=%.0f max(offline)=%.0f", online, offline)
	return online == 4 && offline == 0, detail, nil
}
