//go:build integration

// End to end: the audit WORM jobs (internal/wormjob, run by cmd/auditworm)
// against the real internal handlers behind the real ServiceAPIKey
// middleware, a scratch database, and an in-process bucket that behaves like
// an Object-Locked S3 bucket where it matters here: it requires Content-MD5,
// refuses deletes, and can be made to fail or be tampered with. Request
// signing is covered separately against botocore (internal/worm); B2's own
// behaviour is DOCUMENTED until the bucket exists.
package service_test

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/handler"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/middleware"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/worm"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/wormjob"
)

type fakeBucket struct {
	mu      sync.Mutex
	objects map[string][]byte
	failPut bool
}

func (b *fakeBucket) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=") {
		http.Error(w, "unsigned", http.StatusForbidden)
		return
	}
	key := strings.TrimPrefix(r.URL.Path, "/veridex-audit-worm")
	key = strings.TrimPrefix(key, "/")
	switch {
	case r.Method == http.MethodPut:
		if b.failPut {
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
			return
		}
		body, _ := io.ReadAll(r.Body)
		sum := md5.Sum(body)
		if r.Header.Get("Content-MD5") != base64.StdEncoding.EncodeToString(sum[:]) {
			// S3 refuses an upload into a bucket with default retention
			// without a matching Content-MD5.
			http.Error(w, "Content-MD5 required and must match", http.StatusBadRequest)
			return
		}
		b.objects[key] = body
	case r.Method == http.MethodHead:
		obj, ok := b.objects[key]
		if !ok {
			http.NotFound(w, r)
			return
		}
		sum := md5.Sum(obj)
		w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:])+`"`)
	case r.Method == http.MethodGet && key == "":
		prefix := r.URL.Query().Get("prefix")
		type content struct{ Key string }
		var out struct {
			XMLName     xml.Name  `xml:"ListBucketResult"`
			Contents    []content `xml:"Contents"`
			IsTruncated bool
		}
		var keys []string
		for k := range b.objects {
			if strings.HasPrefix(k, prefix) {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			out.Contents = append(out.Contents, content{k})
		}
		xml.NewEncoder(w).Encode(out) //nolint:errcheck
	case r.Method == http.MethodGet:
		obj, ok := b.objects[key]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(obj) //nolint:errcheck
	case r.Method == http.MethodDelete:
		http.Error(w, "object is WORM protected", http.StatusForbidden)
	default:
		http.Error(w, "unsupported", http.StatusMethodNotAllowed)
	}
}

const wormTestAPIKey = "wormjob-test-internal-key-0123456789"

func newWormJobEnv(t *testing.T) (*anchorEnv, *fakeBucket, *wormjob.Config) {
	t.Helper()
	e := newAnchorEnv(t)
	gate := handler.NewInternalGateHandler(nil, nil, nil, e.svc)
	r := chi.NewRouter()
	r.Route("/internal/v1", func(r chi.Router) {
		r.Use(middleware.ServiceAPIKey(wormTestAPIKey))
		r.Post("/audit/checkpoints", gate.CreateAuditCheckpoint)
		r.Get("/audit/checkpoints/pending", gate.PendingAuditCheckpoints)
		r.Post("/audit/checkpoints/{seq}/anchored", gate.ConfirmAuditCheckpoint)
		r.Post("/audit/verify-full", gate.VerifyAuditFull)
	})
	svc := httptest.NewServer(r)
	t.Cleanup(svc.Close)
	bucket := &fakeBucket{objects: map[string][]byte{}}
	s3 := httptest.NewServer(bucket)
	t.Cleanup(s3.Close)
	cfg := &wormjob.Config{
		ServiceURL: svc.URL, APIKey: wormTestAPIKey, Prefix: "auth-audit/checkpoints/",
		Bucket: &worm.Client{Endpoint: s3.URL, Region: "us-east-005", Bucket: "veridex-audit-worm", KeyID: "k", Secret: "s"},
	}
	return e, bucket, cfg
}

func TestAuditWormJob_AnchorThenVerify(t *testing.T) {
	e, bucket, cfg := newWormJobEnv(t)
	ctx := context.Background()
	e.write(t, 4, "job")
	if err := wormjob.Anchor(ctx, cfg); err != nil {
		t.Fatalf("Anchor: %v", err)
	}
	e.write(t, 3, "job2")
	if err := wormjob.Anchor(ctx, cfg); err != nil {
		t.Fatalf("second Anchor: %v", err)
	}
	if n := len(bucket.objects); n != 2 {
		t.Fatalf("%d objects in the bucket, want 2", n)
	}
	if err := wormjob.Verify(ctx, cfg); err != nil {
		t.Fatalf("Verify on an intact chain: %v", err)
	}
}

// An upload that fails leaves the checkpoint pending; the next run anchors
// it, so a transient bucket outage leaves no permanent gap.
func TestAuditWormJob_FailedUploadIsRetried(t *testing.T) {
	e, bucket, cfg := newWormJobEnv(t)
	ctx := context.Background()
	e.write(t, 2, "retry")
	bucket.failPut = true
	if err := wormjob.Anchor(ctx, cfg); err == nil {
		t.Fatal("Anchor reported success while every upload failed")
	}
	pending, err := e.svc.PendingCheckpoints(ctx)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending after a failed upload: %d, %v; want 1", len(pending), err)
	}
	bucket.failPut = false
	if err := wormjob.Anchor(ctx, cfg); err != nil {
		t.Fatalf("Anchor after recovery: %v", err)
	}
	if pending, _ := e.svc.PendingCheckpoints(ctx); len(pending) != 0 {
		t.Fatalf("%d checkpoints still pending after recovery", len(pending))
	}
	if n := len(bucket.objects); n != 2 {
		t.Fatalf("%d objects, want 2 (the retried one and the new one)", n)
	}
	if err := wormjob.Verify(ctx, cfg); err != nil {
		t.Fatalf("Verify: %v", err)
	}
}

// The attack the anchors exist for: the chain rebuilt with the HMAC key.
func TestAuditWormJob_VerifyFailsOnARebuiltChain(t *testing.T) {
	e, _, cfg := newWormJobEnv(t)
	ctx := context.Background()
	e.write(t, 5, "wj-rebuild")
	if err := wormjob.Anchor(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	e.tamper(t, `UPDATE audit_logs SET action = 'rewritten' WHERE resource_id = 'wj-rebuild-2'`)
	rehashChain(t, e.attacker)
	err := wormjob.Verify(ctx, cfg)
	if err == nil {
		t.Fatal("Verify passed on a chain rebuilt with the key")
	}
}

// The strongest attacker here holds the HMAC key, the database AND the
// bucket's writer key. They rebuild the chain, re-sign checkpoint 1 in the
// database to match, and upload a forged anchor for it. Object Lock keeps
// the genuine anchor (it cannot be deleted), and an object's name is bound
// to its content hash, so the forgery cannot overwrite it in place: the
// genuine anchor is still read back, and verification fails.
func TestAuditWormJob_ForgedAnchorWithAllKeysStillFails(t *testing.T) {
	e, bucket, cfg := newWormJobEnv(t)
	ctx := context.Background()
	e.write(t, 4, "wj-forge")
	if err := wormjob.Anchor(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	e.tamper(t, `UPDATE audit_logs SET action = 'rewritten' WHERE resource_id = 'wj-forge-1'`)
	rehashChain(t, e.attacker)

	// Re-sign checkpoint 1 over the rebuilt head, in the database.
	var cp model.AuditCheckpoint
	if err := e.attacker.QueryRow(ctx,
		`SELECT seq, created_at, row_count, prev_checkpoint_hash FROM audit_checkpoints WHERE seq = 1`,
	).Scan(&cp.Seq, &cp.CreatedAt, &cp.RowCount, &cp.PrevCheckpointHash); err != nil {
		t.Fatal(err)
	}
	if err := e.attacker.QueryRow(ctx, `SELECT current_hash FROM audit_chain_head`).Scan(&cp.HeadHash); err != nil {
		t.Fatal(err)
	}
	digest, _ := json.Marshal(map[string]any{
		"created_at": cp.CreatedAt.UTC().Format(time.RFC3339Nano), "head_hash": cp.HeadHash,
		"row_count": cp.RowCount, "prev_checkpoint_hash": cp.PrevCheckpointHash,
	})
	sum := sha256.Sum256(digest)
	cp.CheckpointHash = hex.EncodeToString(sum[:])
	m := hmac.New(sha256.New, []byte(anchorTestHMACKey))
	m.Write([]byte(cp.CheckpointHash))
	cp.HMACSignature = hex.EncodeToString(m.Sum(nil))
	if _, err := e.attacker.Exec(ctx,
		`UPDATE audit_checkpoints SET head_hash = $1, checkpoint_hash = $2, hmac_signature = $3 WHERE seq = 1`,
		cp.HeadHash, cp.CheckpointHash, cp.HMACSignature); err != nil {
		t.Fatal(err)
	}
	// Upload the forged anchor with the writer key, under the name its
	// content requires.
	body, _ := json.Marshal(cp)
	if err := cfg.Bucket.Put(ctx,
		cfg.Prefix+cp.CreatedAt.UTC().Format("2006/01/02")+"/000000000001-"+cp.CheckpointHash+".json",
		"application/json", body); err != nil {
		t.Fatal(err)
	}
	// The genuine anchor stays: Object Lock refuses its deletion (B2
	// behaviour, DOCUMENTED; the in-process bucket refuses every DELETE).
	if n := len(bucket.objects); n != 2 {
		t.Fatalf("%d objects, want the genuine anchor and the forgery", n)
	}
	if err := wormjob.Verify(ctx, cfg); err == nil {
		t.Fatal("Verify passed with a forged anchor alongside the genuine one; the genuine anchor must still expose the rebuilt chain")
	}
}

// A bucket object altered or renamed cannot stand in for the real anchor.
func TestAuditWormJob_VerifyFailsOnAlteredOrRenamedObjects(t *testing.T) {
	e, bucket, cfg := newWormJobEnv(t)
	ctx := context.Background()
	e.write(t, 2, "wj-obj")
	if err := wormjob.Anchor(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	var key string
	for k := range bucket.objects {
		key = k
	}
	orig := bucket.objects[key]

	altered := strings.Replace(string(orig), `"row_count":2`, `"row_count":1`, 1)
	if altered == string(orig) {
		t.Fatalf("test setup: object does not hold row_count 2: %s", orig)
	}
	bucket.objects[key] = []byte(altered)
	if err := wormjob.Verify(ctx, cfg); err == nil || !strings.Contains(err.Error(), "verify-full") {
		t.Fatalf("Verify of an altered anchor: %v; want the service to refuse it", err)
	}

	// Same prefix and hash, another sequence number: only the
	// name-versus-content check can catch this one.
	bucket.objects[key] = orig
	renamed := strings.Replace(key, "/000000000001-", "/000000000009-", 1)
	if renamed == key {
		t.Fatalf("test setup: key %q does not hold sequence 1", key)
	}
	delete(bucket.objects, key)
	bucket.objects[renamed] = orig
	if err := wormjob.Verify(ctx, cfg); err == nil || !strings.Contains(err.Error(), "whose name is") {
		t.Fatalf("Verify of an anchor stored under another checkpoint's name: %v; want the name-versus-content refusal", err)
	}
}

func TestAuditWormJob_WrongAPIKeyIsRefused(t *testing.T) {
	_, _, cfg := newWormJobEnv(t)
	cfg.APIKey = "wrong-key-0123456789-0123456789"
	if err := wormjob.Anchor(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("Anchor with a wrong internal key: %v; want HTTP 401", err)
	}
}
