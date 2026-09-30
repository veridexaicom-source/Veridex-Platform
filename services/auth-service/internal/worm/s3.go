// Package worm is a minimal S3 client for the audit WORM bucket
// (veridex-audit-worm on Backblaze B2): put, head, list and get, signed with
// AWS Signature Version 4. Path-style addressing keeps every request on the
// one endpoint host, which is the only name the jobs' network policy admits
// (the same pattern as the auth CNPG backups).
//
// It never sets Object Lock retention on an object -- that needs a
// retention-writing capability the writer key must not hold (Initial Stages
// Plan, Gate 20) -- so each object takes the bucket's default retention.
// Uploads carry Content-MD5, which S3 requires for any upload into a bucket
// with default retention, and are confirmed by HEAD (the ETag of a
// single-part upload is its MD5).
package worm

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Client talks to one bucket.
type Client struct {
	Endpoint string // e.g. https://s3.us-east-005.backblazeb2.com
	Region   string // e.g. us-east-005
	Bucket   string
	KeyID    string
	Secret   string
	HTTP     *http.Client
	now      func() time.Time
}

// maxBody bounds every response read into memory.
const maxBody = 32 << 20

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 60 * time.Second}
}

func (c *Client) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

// Put stores body under key and confirms the stored object's MD5.
func (c *Client) Put(ctx context.Context, key, contentType string, body []byte) error {
	sum := md5.Sum(body)
	h := http.Header{}
	h.Set("Content-Type", contentType)
	h.Set("Content-MD5", base64.StdEncoding.EncodeToString(sum[:]))
	resp, err := c.do(ctx, http.MethodPut, key, nil, h, body)
	if err != nil {
		return fmt.Errorf("put %s: %w", key, err)
	}
	resp.Body.Close()
	etag, err := c.Head(ctx, key)
	if err != nil {
		return fmt.Errorf("confirm %s: %w", key, err)
	}
	if want := hex.EncodeToString(sum[:]); etag != want {
		return fmt.Errorf("confirm %s: stored ETag %q, uploaded MD5 %s", key, etag, want)
	}
	return nil
}

// Head returns the object's ETag without quotes.
func (c *Client) Head(ctx context.Context, key string) (string, error) {
	resp, err := c.do(ctx, http.MethodHead, key, nil, nil, nil)
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	return strings.Trim(resp.Header.Get("ETag"), `"`), nil
}

// Get returns the object's body.
func (c *Client) Get(ctx context.Context, key string) ([]byte, error) {
	resp, err := c.do(ctx, http.MethodGet, key, nil, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", key, err)
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, maxBody))
}

// List returns every key under prefix, following continuation tokens.
func (c *Client) List(ctx context.Context, prefix string) ([]string, error) {
	var keys []string
	token := ""
	for page := 0; page < 10000; page++ {
		q := url.Values{"list-type": {"2"}, "prefix": {prefix}}
		if token != "" {
			q.Set("continuation-token", token)
		}
		resp, err := c.do(ctx, http.MethodGet, "", q, nil, nil)
		if err != nil {
			return nil, fmt.Errorf("list %s: %w", prefix, err)
		}
		var out struct {
			Contents []struct {
				Key string `xml:"Key"`
			} `xml:"Contents"`
			IsTruncated           bool   `xml:"IsTruncated"`
			NextContinuationToken string `xml:"NextContinuationToken"`
		}
		err = xml.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&out)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("list %s: decode: %w", prefix, err)
		}
		for _, o := range out.Contents {
			keys = append(keys, o.Key)
		}
		if !out.IsTruncated {
			return keys, nil
		}
		if out.NextContinuationToken == "" || out.NextContinuationToken == token {
			return nil, fmt.Errorf("list %s: truncated listing without a new continuation token", prefix)
		}
		token = out.NextContinuationToken
	}
	return nil, fmt.Errorf("list %s: too many pages", prefix)
}

func (c *Client) do(ctx context.Context, method, key string, query url.Values, h http.Header, body []byte) (*http.Response, error) {
	req, err := c.signedRequest(ctx, method, key, query, h, body)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return resp, nil
}

// signedRequest builds a path-style request signed with SigV4.
func (c *Client) signedRequest(ctx context.Context, method, key string, query url.Values, h http.Header, body []byte) (*http.Request, error) {
	u, err := url.Parse(c.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("endpoint: %w", err)
	}
	u.Path = "/" + c.Bucket
	if key != "" {
		u.Path += "/" + key
	}
	u.RawPath = "/" + uriEncode(c.Bucket, false)
	if key != "" {
		u.RawPath += "/" + uriEncode(key, false)
	}
	u.RawQuery = canonicalQuery(query)

	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if len(body) == 0 {
		req.Body = http.NoBody
	}
	req.ContentLength = int64(len(body))
	for k, v := range h {
		req.Header[k] = v
	}
	c.sign(req, body)
	return req, nil
}

// sign adds x-amz-date, x-amz-content-sha256 and Authorization.
func (c *Client) sign(req *http.Request, body []byte) {
	t := c.clock().UTC()
	amzDate := t.Format("20060102T150405Z")
	day := t.Format("20060102")
	payload := sha256.Sum256(body)
	payloadHash := hex.EncodeToString(payload[:])
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)

	// Canonical headers: host plus every x-amz-* and content-* header set.
	headers := map[string]string{"host": req.URL.Host}
	for k, v := range req.Header {
		lk := strings.ToLower(k)
		if strings.HasPrefix(lk, "x-amz-") || lk == "content-md5" || lk == "content-type" {
			headers[lk] = strings.TrimSpace(strings.Join(v, ","))
		}
	}
	names := make([]string, 0, len(headers))
	for k := range headers {
		names = append(names, k)
	}
	sort.Strings(names)
	var canonHeaders strings.Builder
	for _, k := range names {
		canonHeaders.WriteString(k + ":" + headers[k] + "\n")
	}
	signed := strings.Join(names, ";")

	canonical := strings.Join([]string{
		req.Method,
		req.URL.EscapedPath(),
		req.URL.RawQuery,
		canonHeaders.String(),
		signed,
		payloadHash,
	}, "\n")
	scope := day + "/" + c.Region + "/s3/aws4_request"
	crHash := sha256.Sum256([]byte(canonical))
	toSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + hex.EncodeToString(crHash[:])

	k := hmacSHA256([]byte("AWS4"+c.Secret), day)
	k = hmacSHA256(k, c.Region)
	k = hmacSHA256(k, "s3")
	k = hmacSHA256(k, "aws4_request")
	sig := hex.EncodeToString(hmacSHA256(k, toSign))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+c.KeyID+"/"+scope+
		", SignedHeaders="+signed+", Signature="+sig)
}

func hmacSHA256(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}

// canonicalQuery sorts and SigV4-encodes query parameters.
func canonicalQuery(q url.Values) string {
	if len(q) == 0 {
		return ""
	}
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		vals := append([]string(nil), q[k]...)
		sort.Strings(vals)
		for _, v := range vals {
			parts = append(parts, uriEncode(k, true)+"="+uriEncode(v, true))
		}
	}
	return strings.Join(parts, "&")
}

// uriEncode is SigV4's UriEncode: unreserved characters kept, everything
// else %XX; "/" kept in paths.
func uriEncode(s string, encodeSlash bool) string {
	var b strings.Builder
	for _, ch := range []byte(s) {
		switch {
		case ch >= 'A' && ch <= 'Z', ch >= 'a' && ch <= 'z', ch >= '0' && ch <= '9',
			ch == '-', ch == '_', ch == '.', ch == '~':
			b.WriteByte(ch)
		case ch == '/' && !encodeSlash:
			b.WriteByte(ch)
		default:
			fmt.Fprintf(&b, "%%%02X", ch)
		}
	}
	return b.String()
}
