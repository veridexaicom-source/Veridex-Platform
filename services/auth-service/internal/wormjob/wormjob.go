// Package wormjob is the audit WORM jobs' logic (cmd/auditworm): anchoring
// the auth audit hash chain in the Object-Locked bucket, and verifying the
// chain against those anchors (docs/architecture/auth-audit-design.md
// section 5). It holds a bucket key and no database credentials: it reaches
// the chain only through auth-service's /internal/v1 routes.
package wormjob

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/worm"
)

// Config is what both jobs need.
type Config struct {
	ServiceURL, APIKey string
	Bucket             *worm.Client
	Prefix             string
	// HTTP calls auth-service; nil means a client with a long timeout.
	HTTP *http.Client
}

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// LoadConfig reads the jobs' environment.
func LoadConfig() (*Config, error) {
	return loadConfig(true)
}

// LoadBucketConfig is LoadConfig for a bucket-only operation (Probe): the
// internal API key is not needed.
func LoadBucketConfig() (*Config, error) {
	return loadConfig(false)
}

func loadConfig(needAPIKey bool) (*Config, error) {
	c := &Config{
		ServiceURL: strings.TrimRight(env("AUTH_SERVICE_URL", "http://auth-service.veridex-auth.svc.cluster.local:8080"), "/"),
		APIKey:     os.Getenv("INTERNAL_SERVICE_API_KEY"),
		Prefix:     env("WORM_PREFIX", "auth-audit/checkpoints/"),
		Bucket: &worm.Client{
			Endpoint: env("WORM_ENDPOINT", "https://s3.us-east-005.backblazeb2.com"),
			Region:   env("WORM_REGION", "us-east-005"),
			Bucket:   env("WORM_BUCKET", "veridex-audit-worm"),
			KeyID:    os.Getenv("WORM_KEY_ID"),
			Secret:   os.Getenv("WORM_KEY"),
		},
	}
	required := map[string]string{"WORM_KEY_ID": c.Bucket.KeyID, "WORM_KEY": c.Bucket.Secret}
	if needAPIKey {
		required["INTERNAL_SERVICE_API_KEY"] = c.APIKey
	}
	for name, v := range required {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("%s is required", name)
		}
	}
	if !strings.HasSuffix(c.Prefix, "/") {
		return nil, fmt.Errorf("WORM_PREFIX must end in /")
	}
	return c, nil
}

// Probe exercises the real client against the real bucket once: upload key
// (Content-MD5, confirmed by ETag), find it in a listing of its folder, and
// read it back byte for byte. scripts/New-AuditWormBucket.ps1 runs it with
// the new writer key, so the S3 behaviour the jobs depend on is proven on
// B2 itself, not only against a stand-in.
func Probe(ctx context.Context, cfg *Config, key string) error {
	body := []byte(fmt.Sprintf(`{"probe":%q,"at":%q}`, key, time.Now().UTC().Format(time.RFC3339Nano)))
	if err := cfg.Bucket.Put(ctx, key, "application/json", body); err != nil {
		return fmt.Errorf("probe upload: %w", err)
	}
	dir := key[:strings.LastIndex(key, "/")+1]
	keys, err := cfg.Bucket.List(ctx, dir)
	if err != nil {
		return fmt.Errorf("probe list: %w", err)
	}
	found := false
	for _, k := range keys {
		found = found || k == key
	}
	if !found {
		return fmt.Errorf("probe list: %s not listed under %s", key, dir)
	}
	got, err := cfg.Bucket.Get(ctx, key)
	if err != nil {
		return fmt.Errorf("probe read-back: %w", err)
	}
	if !bytes.Equal(got, body) {
		return fmt.Errorf("probe read-back: content differs from what was uploaded")
	}
	return nil
}

// objectKey names a checkpoint's object: date, zero-padded sequence (so a
// listing sorts in order) and its hash (so a name cannot be reused for
// different content).
func objectKey(prefix string, c model.AuditCheckpoint) string {
	return fmt.Sprintf("%s%s/%012d-%s.json", prefix, c.CreatedAt.UTC().Format("2006/01/02"), c.Seq, c.CheckpointHash)
}

// wormBody is what is stored: the checkpoint without local upload state.
func wormBody(c model.AuditCheckpoint) ([]byte, error) {
	c.UploadedAt = nil
	return json.Marshal(c)
}

// Anchor takes a checkpoint and copies every unconfirmed one to the bucket.
func Anchor(ctx context.Context, cfg *Config) error {
	if err := cfg.call(ctx, http.MethodPost, "/internal/v1/audit/checkpoints", nil, nil, http.StatusCreated); err != nil {
		return fmt.Errorf("take checkpoint: %w", err)
	}
	var pending struct {
		Checkpoints []model.AuditCheckpoint `json:"checkpoints"`
	}
	if err := cfg.call(ctx, http.MethodGet, "/internal/v1/audit/checkpoints/pending", nil, &pending, http.StatusOK); err != nil {
		return fmt.Errorf("list pending checkpoints: %w", err)
	}
	var failed []string
	for _, c := range pending.Checkpoints {
		body, err := wormBody(c)
		if err == nil {
			err = cfg.Bucket.Put(ctx, objectKey(cfg.Prefix, c), "application/json", body)
		}
		if err == nil {
			err = cfg.call(ctx, http.MethodPost, fmt.Sprintf("/internal/v1/audit/checkpoints/%d/anchored", c.Seq), nil, nil, http.StatusNoContent)
		}
		if err != nil {
			failed = append(failed, fmt.Sprintf("checkpoint %d: %v", c.Seq, err))
			continue
		}
		fmt.Printf("anchored checkpoint %d (head %s, %d rows)\n", c.Seq, c.HeadHash, c.RowCount)
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d of %d checkpoints not anchored: %s", len(failed), len(pending.Checkpoints), strings.Join(failed, "; "))
	}
	return nil
}

// Verify reads every anchor back and has the service verify the chain.
func Verify(ctx context.Context, cfg *Config) error {
	keys, err := cfg.Bucket.List(ctx, cfg.Prefix)
	if err != nil {
		return err
	}
	anchors := make([]model.AuditCheckpoint, len(keys))
	errs := make([]error, len(keys))
	sem := make(chan struct{}, 16)
	var wg sync.WaitGroup
	for i, k := range keys {
		wg.Add(1)
		go func(i int, k string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			data, err := cfg.Bucket.Get(ctx, k)
			if err != nil {
				errs[i] = err
				return
			}
			dec := json.NewDecoder(bytes.NewReader(data))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&anchors[i]); err != nil {
				errs[i] = fmt.Errorf("%s: %w", k, err)
				return
			}
			// The name must match the content, so an object cannot stand in
			// for another checkpoint.
			if want := objectKey(cfg.Prefix, anchors[i]); want != k {
				errs[i] = fmt.Errorf("%s: content is checkpoint %d, whose name is %s", k, anchors[i].Seq, want)
			}
		}(i, k)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return fmt.Errorf("read anchors: %w", err)
		}
	}
	var rep struct {
		OK              bool     `json:"ok"`
		Rows            int64    `json:"rows"`
		AnchorsChecked  int      `json:"anchors_checked"`
		AnchorsArchived int      `json:"anchors_archived"`
		Problems        []string `json:"problems"`
	}
	callErr := cfg.call(ctx, http.MethodPost, "/internal/v1/audit/verify-full",
		map[string]any{"anchors": anchors}, &rep, http.StatusOK)
	fmt.Printf("verified %d rows against %d anchors (%d archived); ok=%v\n", rep.Rows, rep.AnchorsChecked, rep.AnchorsArchived, rep.OK)
	for _, p := range rep.Problems {
		fmt.Println("PROBLEM:", p)
	}
	if callErr != nil {
		return fmt.Errorf("verify-full: %w", callErr)
	}
	return nil
}

// call sends an internal API request. For a failing status it still decodes
// a JSON body into out (verify-full's report) and returns an error.
func (c *Config) call(ctx context.Context, method, path string, in, out any, want int) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.ServiceURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("X-Internal-API-Key", c.APIKey)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return err
	}
	if out != nil && len(data) > 0 {
		_ = json.Unmarshal(data, out)
	}
	if resp.StatusCode != want {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data[:min(len(data), 2000)])))
	}
	return nil
}

func (c *Config) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 45 * time.Minute}
}
