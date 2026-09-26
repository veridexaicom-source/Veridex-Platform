//go:build integration

// Integration tests for the O10 bound-check probes (pg-b3, nats-b4,
// redis-b5, nats-streams). Each service runs twice: hardened as in the
// cluster, where every refusal must be observed, and deliberately weakened,
// where the probes must observe the weakness rather than hide it.
package main

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func startPG(t *testing.T, p pki, hba, minTLS string) string {
	t.Helper()
	script := `set -e
printf '%s' "$CRT" > /tmp/s.crt; printf '%s' "$KEY" > /tmp/s.key
chown postgres /tmp/s.crt /tmp/s.key; chmod 600 /tmp/s.key
printf "$HBA" > /tmp/hba
chown postgres /tmp/hba
exec docker-entrypoint.sh postgres -c ssl=on -c ssl_cert_file=/tmp/s.crt -c ssl_key_file=/tmp/s.key \
  -c hba_file=/tmp/hba -c ssl_min_protocol_version=$MINTLS -c password_encryption=scram-sha-256`
	id := startContainer(t, "-p", "127.0.0.1::5432",
		"-e", "POSTGRES_USER=gate14", "-e", "POSTGRES_PASSWORD="+testPassword, "-e", "POSTGRES_DB=gate14",
		"-e", "CRT="+p.certPEM, "-e", "KEY="+p.keyPEM, "-e", "HBA="+hba, "-e", "MINTLS="+minTLS,
		"--entrypoint", "sh", pgImage, "-c", script)
	return hostPort(t, id, "5432/tcp")
}

func sub(m map[string]any, k string) map[string]any { v, _ := m[k].(map[string]any); return v }

func TestIntegrationB3(t *testing.T) {
	p := newPKI(t)
	t.Setenv("G14_PG_USER", "gate14")
	t.Setenv("G14_PG_PASSWORD", testPassword)

	// Hardened: TLS only through hostssl, the way CloudNativePG renders it
	// (no hostnossl line at all, so plaintext finds no entry).
	port := startPG(t, p, `local all all trust\nhostssl all all all scram-sha-256\n`, "TLSv1.3")
	var r map[string]any
	retry(t, "postgres ready", 90*time.Second, func() error {
		var err error
		r, err = call(t, "pg-b3", "-host", "localhost", "-port", port, "-ca", p.caFile)
		if err == nil && sub(r, "tls_attempt")["connected"] != true {
			return os.ErrNotExist // still starting
		}
		return err
	})
	pl := sub(r, "plaintext")
	if pl["connected"] != false || !strings.Contains(pl["error"].(string), "pg_hba.conf") || !strings.Contains(pl["error"].(string), "no encryption") {
		t.Fatalf("plaintext = %v", pl)
	}
	assertTLS(t, r, "TLS 1.3")
	if r["server_ssl"] != true || r["server_ssl_version"] != "TLSv1.3" {
		t.Fatalf("server view = %v %v", r["server_ssl"], r["server_ssl_version"])
	}
	if wp := sub(r, "wrong_password"); wp["connected"] != false || wp["sqlstate"] != "28P01" {
		t.Fatalf("wrong_password = %v", wp)
	}

	// Weakened: plaintext allowed, TLS 1.2 allowed. The plaintext attempt
	// is then refused only for its dummy password, never for "no encryption".
	weak := startPG(t, p, `local all all trust\nhost all all all scram-sha-256\n`, "TLSv1.2")
	retry(t, "weak postgres ready", 90*time.Second, func() error {
		var err error
		r, err = call(t, "pg-b3", "-host", "localhost", "-port", weak, "-ca", p.caFile)
		if err == nil && sub(r, "tls_attempt")["connected"] != true {
			return os.ErrNotExist
		}
		return err
	})
	pl = sub(r, "plaintext")
	if strings.Contains(pl["error"].(string), "no encryption") || pl["sqlstate"] != "28P01" {
		t.Fatalf("weak server: plaintext should reach password auth, got %v", pl)
	}
}

func TestIntegrationB5(t *testing.T) {
	p := newPKI(t)
	caPEM, _ := os.ReadFile(p.caFile)
	hardened := `set -e
printf '%s' "$CRT" > /tmp/s.crt; printf '%s' "$KEY" > /tmp/s.key; printf '%s' "$CA" > /tmp/ca.crt
printf 'user default off\nuser gate14 on >%s ~* &* +@all -@dangerous\n' "$PW" > /tmp/users.acl
exec redis-server --port 0 --tls-port 6379 --tls-cert-file /tmp/s.crt --tls-key-file /tmp/s.key \
  --tls-ca-cert-file /tmp/ca.crt --tls-auth-clients no --tls-protocols TLSv1.3 \
  --aclfile /tmp/users.acl --save '' --appendonly no --protected-mode yes`
	id := startContainer(t, "-p", "127.0.0.1::6379", "-e", "CRT="+p.certPEM, "-e", "KEY="+p.keyPEM,
		"-e", "CA="+string(caPEM), "-e", "PW="+testPassword, "--entrypoint", "sh", redisImage, "-c", hardened)
	t.Setenv("G14_REDIS_PASSWORD", testPassword)
	addr := "localhost:" + hostPort(t, id, "6379/tcp")
	var r map[string]any
	retry(t, "redis ready", 60*time.Second, func() error {
		var err error
		r, err = call(t, "redis-b5", "-addr", addr, "-ca", p.caFile)
		if err == nil && r["gate14_ping"] != "PONG" {
			return os.ErrNotExist
		}
		return err
	})
	if strings.Contains(sub(r, "plaintext")["response"].(string), "PONG") {
		t.Fatalf("plaintext answered: %v", sub(r, "plaintext"))
	}
	for k, want := range map[string]string{"no_auth": "-NOAUTH", "default_user": "-WRONGPASS", "default_single_arg": "-WRONGPASS"} {
		if got := sub(r, k)["response"].(string); !strings.HasPrefix(got, want) {
			t.Errorf("%s = %q, want %s", k, got, want)
		}
	}
	if sub(r, "tls12")["completed"] != false {
		t.Errorf("TLS 1.2 handshake completed: %v", sub(r, "tls12"))
	}
	assertTLS(t, r, "TLS 1.3")
	for _, k := range []string{"default_single_arg", "default_user"} {
		if strings.Contains(sub(r, k)["sent"].(string), testPassword) {
			t.Errorf("%s echoes a password into the evidence", k)
		}
	}

	// Weakened: plaintext port, default user on without a password, TLS 1.2.
	weak := `set -e
printf '%s' "$CRT" > /tmp/s.crt; printf '%s' "$KEY" > /tmp/s.key; printf '%s' "$CA" > /tmp/ca.crt
exec redis-server --port 6379 --tls-port 6380 --tls-cert-file /tmp/s.crt --tls-key-file /tmp/s.key \
  --tls-ca-cert-file /tmp/ca.crt --tls-auth-clients no --tls-protocols "TLSv1.2 TLSv1.3" --protected-mode no`
	wid := startContainer(t, "-p", "127.0.0.1::6379", "-p", "127.0.0.1::6380", "-e", "CRT="+p.certPEM, "-e", "KEY="+p.keyPEM,
		"-e", "CA="+string(caPEM), "--entrypoint", "sh", redisImage, "-c", weak)
	plainAddr, tlsAddr := "localhost:"+hostPort(t, wid, "6379/tcp"), "localhost:"+hostPort(t, wid, "6380/tcp")
	retry(t, "weak redis ready", 60*time.Second, func() error {
		var err error
		r, err = call(t, "redis-b5", "-addr", plainAddr, "-ca", p.caFile)
		if err == nil && !strings.Contains(sub(r, "plaintext")["response"].(string), "PONG") {
			return os.ErrNotExist
		}
		return err
	})
	r, err := call(t, "redis-b5", "-addr", tlsAddr, "-ca", p.caFile)
	if err != nil {
		t.Fatal(err)
	}
	if sub(r, "tls12")["completed"] != true || !strings.HasPrefix(sub(r, "no_auth")["response"].(string), "+PONG") {
		t.Fatalf("weak TLS port: tls12=%v no_auth=%v", sub(r, "tls12"), sub(r, "no_auth"))
	}
}

func TestIntegrationB4AndStreams(t *testing.T) {
	p := newPKI(t)
	_, peers, urls := startNATSCluster(t, p)
	t.Setenv("G14_NATS_PASSWORD", testPassword)
	retry(t, "jetstream cluster ready", 120*time.Second, func() error {
		_, err := call(t, "nats-streams", "-url", urls[0], "-ca", p.caFile)
		return err
	})
	r, err := call(t, "nats-b4", "-url", urls[0], "-ca", p.caFile, "-nonce", testNonce, "-peers", strings.Join(peers, ","))
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"no_credentials", "wrong_password"} {
		if a := sub(r, k); a["connected"] != false || !strings.Contains(strings.ToLower(a["error"].(string)), "authorization violation") {
			t.Errorf("%s = %v", k, a)
		}
	}
	if r["tls_required"] != true || strings.Contains(sub(r, "plaintext")["response"].(string), "PONG") {
		t.Errorf("plaintext: tls_required=%v exchange=%v", r["tls_required"], sub(r, "plaintext"))
	}
	if r["received"] != true {
		t.Errorf("publish: %v %v", r["received"], r["publish_error"])
	}
	for _, h := range r["monitor_http"].([]any) {
		if m := h.(map[string]any); m["status"].(float64) >= 200 && m["status"].(float64) < 300 {
			t.Errorf("plain HTTP answered 2xx: %v", m)
		}
	}
	for _, h := range r["monitor_https"].([]any) {
		if m := h.(map[string]any); m["status"].(float64) != 200 {
			t.Errorf("HTTPS healthz: %v", m)
		}
	}

	// nats-streams lists every stream, not only G14_ ones.
	tc, _ := clientTLS(p.caFile, "localhost", 0)
	nc, err := nats.Connect(urls[0], nats.UserInfo("gate14", testPassword), nats.Secure(tc))
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	js, _ := jetstream.New(nc)
	if _, err := js.CreateStream(t.Context(), jetstream.StreamConfig{Name: "ORDERS", Subjects: []string{"orders.>"}, Replicas: 3}); err != nil {
		t.Fatal(err)
	}
	s, err := call(t, "nats-streams", "-url", urls[0], "-ca", p.caFile)
	if err != nil {
		t.Fatal(err)
	}
	if got := s["streams"].([]any); len(got) != 1 || got[0] != "ORDERS" {
		t.Fatalf("streams = %v", got)
	}

	// Weakened: a server with no TLS and no auth answers plaintext.
	wid := startContainer(t, "-p", "127.0.0.1::4222", natsImage)
	weak := "tls://localhost:" + hostPort(t, wid, "4222/tcp")
	retry(t, "weak nats ready", 60*time.Second, func() error {
		var err error
		r, err = call(t, "nats-b4", "-url", weak, "-ca", p.caFile, "-nonce", testNonce, "-peers", "localhost:1")
		if err == nil && !strings.Contains(sub(r, "plaintext")["response"].(string), "PONG") {
			return os.ErrNotExist
		}
		return err
	})
	if r["tls_required"] != false {
		t.Fatalf("weak server reported tls_required: %v", r["plaintext_info"])
	}
}
