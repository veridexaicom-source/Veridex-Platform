package worm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// The expected signatures were produced by botocore 1.43.36's
// S3SigV4Auth for the same inputs at the same frozen time (generator kept in
// the PR description), so these check this signer against an independent
// implementation, not against itself.
func vectorClient() *Client {
	return &Client{
		Endpoint: "https://s3.us-east-005.backblazeb2.com",
		Region:   "us-east-005",
		Bucket:   "veridex-audit-worm",
		KeyID:    "005AKIDEXAMPLE",
		Secret:   "wJalrXUtnFEMI/K7MDENG+bPxRfiCYEXAMPLEKEY",
		now:      func() time.Time { return time.Date(2026, 9, 28, 12, 34, 56, 0, time.UTC) },
	}
}

func TestSigV4MatchesBotocore(t *testing.T) {
	c := vectorClient()
	ctx := context.Background()
	cases := []struct {
		name, method, key string
		query             url.Values
		header            http.Header
		body              string
		wantURL, wantAuth string
	}{
		{
			name: "put", method: http.MethodPut,
			key:     "auth-audit/checkpoints/2026/09/28/000000000001-abc.json",
			header:  http.Header{"Content-Type": {"application/json"}, "Content-Md5": {"XVfk/VBlwBByfUNAIgSExQ=="}},
			body:    `{"seq":1,"head_hash":"abc"}`,
			wantURL: "https://s3.us-east-005.backblazeb2.com/veridex-audit-worm/auth-audit/checkpoints/2026/09/28/000000000001-abc.json",
			wantAuth: "AWS4-HMAC-SHA256 Credential=005AKIDEXAMPLE/20260928/us-east-005/s3/aws4_request, " +
				"SignedHeaders=content-md5;content-type;host;x-amz-content-sha256;x-amz-date, " +
				"Signature=0dc0515a01cda0354425147ded0156f91e6ebd50243bcdd75167b635cf52e4af",
		},
		{
			name: "list", method: http.MethodGet,
			query:   url.Values{"list-type": {"2"}, "prefix": {"auth-audit/checkpoints/"}, "continuation-token": {"a/b=="}},
			wantURL: "https://s3.us-east-005.backblazeb2.com/veridex-audit-worm?continuation-token=a%2Fb%3D%3D&list-type=2&prefix=auth-audit%2Fcheckpoints%2F",
			wantAuth: "AWS4-HMAC-SHA256 Credential=005AKIDEXAMPLE/20260928/us-east-005/s3/aws4_request, " +
				"SignedHeaders=host;x-amz-content-sha256;x-amz-date, " +
				"Signature=70e46c45b0626c00ac66a7c51ce6baa3d8b81185063a81456821da0c6e5b0b7e",
		},
		{
			name: "head with a space, plus and non-ASCII in the key", method: http.MethodHead,
			key:     "auth-audit/a b+cé/d.json",
			wantURL: "https://s3.us-east-005.backblazeb2.com/veridex-audit-worm/auth-audit/a%20b%2Bc%C3%A9/d.json",
			wantAuth: "AWS4-HMAC-SHA256 Credential=005AKIDEXAMPLE/20260928/us-east-005/s3/aws4_request, " +
				"SignedHeaders=host;x-amz-content-sha256;x-amz-date, " +
				"Signature=d84be7d14c78e54f12e802c9cc897df12a0622dcdab447f69c4b9fada7813bac",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := c.signedRequest(ctx, tc.method, tc.key, tc.query, tc.header, []byte(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			if got := req.URL.String(); got != tc.wantURL {
				t.Errorf("URL\n got %s\nwant %s", got, tc.wantURL)
			}
			if got := req.Header.Get("Authorization"); got != tc.wantAuth {
				t.Errorf("Authorization\n got %s\nwant %s", got, tc.wantAuth)
			}
		})
	}
}

// A changed secret, key, body or time must change the signature.
func TestSigV4IsSensitiveToEveryInput(t *testing.T) {
	ctx := context.Background()
	sig := func(mutate func(c *Client), key, body string) string {
		c := vectorClient()
		if mutate != nil {
			mutate(c)
		}
		req, err := c.signedRequest(ctx, http.MethodPut, key, nil, nil, []byte(body))
		if err != nil {
			t.Fatal(err)
		}
		return req.Header.Get("Authorization")
	}
	base := sig(nil, "k.json", "x")
	for name, got := range map[string]string{
		"secret": sig(func(c *Client) { c.Secret += "x" }, "k.json", "x"),
		"key":    sig(nil, "k2.json", "x"),
		"body":   sig(nil, "k.json", "y"),
		"time":   sig(func(c *Client) { c.now = func() time.Time { return time.Date(2026, 9, 28, 12, 34, 57, 0, time.UTC) } }, "k.json", "x"),
	} {
		if got == base {
			t.Errorf("changing the %s did not change the signature", name)
		}
	}
}

// Listing follows continuation tokens and refuses a truncated page that
// gives no new token (a server bug that would otherwise loop forever).
func TestListPaginatesAndRefusesLoops(t *testing.T) {
	pages := map[string]string{
		"":   `<ListBucketResult><Contents><Key>p/1</Key></Contents><IsTruncated>true</IsTruncated><NextContinuationToken>t2</NextContinuationToken></ListBucketResult>`,
		"t2": `<ListBucketResult><Contents><Key>p/2</Key></Contents><IsTruncated>false</IsTruncated></ListBucketResult>`,
	}
	loop := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
			http.Error(w, "unsigned", http.StatusForbidden)
			return
		}
		if loop {
			w.Write([]byte(`<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken></NextContinuationToken></ListBucketResult>`))
			return
		}
		w.Write([]byte(pages[r.URL.Query().Get("continuation-token")]))
	}))
	defer srv.Close()
	c := &Client{Endpoint: srv.URL, Region: "r", Bucket: "b", KeyID: "k", Secret: "s"}
	keys, err := c.List(context.Background(), "p/")
	if err != nil || strings.Join(keys, ",") != "p/1,p/2" {
		t.Fatalf("List = %v, %v; want [p/1 p/2]", keys, err)
	}
	loop = true
	if _, err := c.List(context.Background(), "p/"); err == nil {
		t.Fatal("List accepted a truncated page with no continuation token")
	}
}

// Put refuses to report success when the stored object is not what was sent.
func TestPutConfirmsStoredContent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.Header().Set("ETag", `"00000000000000000000000000000000"`)
		}
	}))
	defer srv.Close()
	c := &Client{Endpoint: srv.URL, Region: "r", Bucket: "b", KeyID: "k", Secret: "s"}
	if err := c.Put(context.Background(), "k.json", "application/json", []byte("{}")); err == nil {
		t.Fatal("Put reported success although the stored ETag does not match the upload")
	}
}
