//go:build integration

// Integration tests: every subcommand against the real servers in Docker,
// with TLS from a throwaway CA and the same server settings the cluster
// uses (TLS-only PostgreSQL pg_hba, TLS 1.3 Redis with default off and
// -@dangerous, a three-peer JetStream cluster). NATS and Redis are the exact
// digests pinned in the cluster; PostgreSQL is the upstream 18.6 image, as
// the CloudNativePG image has no standalone entrypoint.
//
//	go test -tags integration -run Integration -count=1 -timeout 15m ./...
package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	pgImage    = "postgres:18.6-alpine@sha256:77f585114c32fbca283dc835b0596f4e52b51b4c6662d7810b2f4084f60a1873"
	natsImage  = "nats:2.14.7-alpine@sha256:4063edae0717ba5f7501bfde75f97fd9b57f5b93597b92c70b6a6fbbf6a74e06"
	redisImage = "redis:8.8.3-alpine@sha256:72cb9be22a83a93d233f434b1c954544b0a8da98a9c600ba95a5a43a6d4d32d4"
	testNonce  = "20260924T120000Z-0a1b2c3d"
	// Throwaway, test-only values; never a real credential.
	testPassword = "integration-test-only"
)

type pki struct{ caFile, certPEM, keyPEM, otherCAFile string }

// newPKI issues a CA and a server certificate for localhost, plus an
// unrelated CA for the wrong-CA cases.
func newPKI(t *testing.T) pki {
	t.Helper()
	dir := t.TempDir()
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	caTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "g14 test CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caDER, _ := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	ca, _ := x509.ParseCertificate(caDER)
	srvKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	srvTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		DNSNames:    []string{"localhost", "n0", "n1", "n2"},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		KeyUsage:    x509.KeyUsageDigitalSignature,
	}
	srvDER, _ := x509.CreateCertificate(rand.Reader, srvTmpl, ca, &srvKey.PublicKey, caKey)
	keyDER, _ := x509.MarshalECPrivateKey(srvKey)

	p := pki{
		caFile:  filepath.Join(dir, "ca.crt"),
		certPEM: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srvDER})),
		keyPEM:  string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})),
	}
	os.WriteFile(p.caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}), 0o600)

	otherKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	otherDER, _ := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &otherKey.PublicKey, otherKey)
	p.otherCAFile = filepath.Join(dir, "other-ca.crt")
	os.WriteFile(p.otherCAFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: otherDER}), 0o600)
	return p
}

func docker(t *testing.T, args ...string) string {
	t.Helper()
	// stdout only: `docker run` reports image pulls on stderr, which must
	// not end up in the container id.
	var stderr bytes.Buffer
	cmd := exec.Command("docker", args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("docker %s: %v\n%s%s", strings.Join(args, " "), err, out, stderr.String())
	}
	return strings.TrimSpace(string(out))
}

// startContainer runs a detached container, removes it at test end and
// returns its id.
func startContainer(t *testing.T, args ...string) string {
	t.Helper()
	id := docker(t, append([]string{"run", "-d"}, args...)...)
	t.Cleanup(func() { exec.Command("docker", "rm", "-f", id).Run() })
	return id
}

func hostPort(t *testing.T, id, port string) string {
	t.Helper()
	hp := strings.Split(docker(t, "port", id, port), "\n")[0]
	_, p, err := net.SplitHostPort(hp)
	if err != nil {
		t.Fatalf("docker port %s: %q", port, hp)
	}
	return p
}

// call runs a subcommand in-process through dispatch, exactly as main does,
// and decodes its one result line.
func call(t *testing.T, args ...string) (map[string]any, error) {
	t.Helper()
	var out bytes.Buffer
	code := dispatch(args, &out)
	line := strings.TrimSpace(out.String())
	if code != 0 {
		return nil, fmt.Errorf("%s", line)
	}
	if !strings.HasPrefix(line, resultPrefix) || strings.Count(line, "\n") != 0 {
		t.Fatalf("want exactly one %q line, got %q", resultPrefix, line)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(strings.TrimPrefix(line, resultPrefix)), &m); err != nil {
		t.Fatal(err)
	}
	return m, nil
}

func retry(t *testing.T, what string, d time.Duration, f func() error) {
	t.Helper()
	deadline := time.Now().Add(d)
	for {
		err := f()
		if err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: %v", what, err)
		}
		time.Sleep(time.Second)
	}
}

func assertTLS(t *testing.T, m map[string]any, version string) {
	t.Helper()
	tl, _ := m["tls"].(map[string]any)
	if tl["verified"] != true || tl["version"] != version {
		t.Fatalf("tls = %v, want verified %s", tl, version)
	}
}

func TestIntegrationPostgres(t *testing.T) {
	p := newPKI(t)
	script := `set -e
printf '%s' "$CRT" > /tmp/s.crt; printf '%s' "$KEY" > /tmp/s.key
chown postgres /tmp/s.crt /tmp/s.key; chmod 600 /tmp/s.key
printf 'local all all trust\nhostnossl all all all reject\nhostssl all all all scram-sha-256\n' > /tmp/hba
chown postgres /tmp/hba
exec docker-entrypoint.sh postgres -c ssl=on -c ssl_cert_file=/tmp/s.crt -c ssl_key_file=/tmp/s.key \
  -c hba_file=/tmp/hba -c ssl_min_protocol_version=TLSv1.3 -c password_encryption=scram-sha-256`
	id := startContainer(t, "-p", "127.0.0.1::5432",
		"-e", "POSTGRES_USER=gate14", "-e", "POSTGRES_PASSWORD="+testPassword, "-e", "POSTGRES_DB=gate14",
		"-e", "CRT="+p.certPEM, "-e", "KEY="+p.keyPEM, "--entrypoint", "sh", pgImage, "-c", script)
	port := hostPort(t, id, "5432/tcp")
	t.Setenv("G14_PG_USER", "gate14")
	t.Setenv("G14_PG_PASSWORD", testPassword)
	base := []string{"-host", "localhost", "-port", port, "-ca", p.caFile}

	var a map[string]any
	retry(t, "postgres ready", 90*time.Second, func() error {
		var err error
		a, err = call(t, append([]string{"pg-insert", "-nonce", testNonce, "-tag", "A"}, base...)...)
		return err
	})
	assertTLS(t, a, "TLS 1.3")
	row := a["row"].(map[string]any)
	if row["marker"] != testNonce+"-A" || !strings.HasPrefix(row["walfile"].(string), "0000000") {
		t.Fatalf("pg-insert row = %v", row)
	}

	pt, err := call(t, append([]string{"pg-point", "-nonce", testNonce, "-after", row["created_at"].(string)}, base...)...)
	if err != nil {
		t.Fatal(err)
	}
	aAt, _ := time.Parse(time.RFC3339Nano, row["created_at"].(string))
	tt, _ := time.Parse(time.RFC3339, pt["t"].(string))
	b := pt["b"].(map[string]any)
	bAt, _ := time.Parse(time.RFC3339Nano, b["created_at"].(string))
	if tt.Sub(aAt) < 2*time.Second || bAt.Sub(tt) < 2*time.Second || pt["source_count_at_t"].(float64) != 1 {
		t.Fatalf("A=%s T=%s B=%s count=%v", aAt, tt, bAt, pt["source_count_at_t"])
	}

	fp, err := call(t, append([]string{"pg-fingerprint"}, base...)...)
	if err != nil {
		t.Fatal(err)
	}
	f := fp["fingerprint"].(map[string]any)
	if f["count"].(float64) != 2 || len(f["md5"].(string)) != 32 {
		t.Fatalf("fingerprint = %v", f)
	}
	rv, err := call(t, append([]string{"pg-restore-verify", "-nonce", testNonce}, base...)...)
	if err != nil {
		t.Fatal(err)
	}
	if rv["a_present"] != true || rv["b_present"] != true {
		t.Fatalf("restore-verify on the source itself sees both markers: %v", rv)
	}
	if _, err := call(t, append([]string{"pg-insert", "-nonce", testNonce, "-tag", "A"}, base...)...); err == nil {
		t.Fatal("a reused nonce+tag must fail (UNIQUE), never add a second marker")
	}

	// Adversarial: each must be refused.
	for name, args := range map[string][]string{
		"wrong CA": {"pg-fingerprint", "-host", "localhost", "-port", port, "-ca", p.otherCAFile},
		// The certificate names localhost only.
		"wrong host name": {"pg-fingerprint", "-host", "127.0.0.1", "-port", port, "-ca", p.caFile},
		"missing CA file": {"pg-fingerprint", "-host", "localhost", "-port", port, "-ca", p.caFile + ".missing"},
	} {
		if _, err := call(t, args...); err == nil {
			t.Errorf("%s: connected", name)
		}
	}
	t.Setenv("G14_PG_PASSWORD", "wrong")
	if _, err := call(t, append([]string{"pg-fingerprint"}, base...)...); err == nil {
		t.Error("wrong password: connected")
	}
}

func TestIntegrationRedis(t *testing.T) {
	p := newPKI(t)
	script := `set -e
printf '%s' "$CRT" > /tmp/s.crt; printf '%s' "$KEY" > /tmp/s.key; printf '%s' "$CA" > /tmp/ca.crt
printf 'user default off\nuser gate14 on >%s ~* &* +@all -@dangerous\n' "$PW" > /tmp/users.acl
exec redis-server --port 0 --tls-port 6379 --tls-cert-file /tmp/s.crt --tls-key-file /tmp/s.key \
  --tls-ca-cert-file /tmp/ca.crt --tls-auth-clients no --tls-protocols TLSv1.3 \
  --aclfile /tmp/users.acl --save '' --appendonly no --protected-mode yes`
	caPEM, _ := os.ReadFile(p.caFile)
	id := startContainer(t, "-p", "127.0.0.1::6379", "-e", "CRT="+p.certPEM, "-e", "KEY="+p.keyPEM,
		"-e", "CA="+string(caPEM), "-e", "PW="+testPassword, "--entrypoint", "sh", redisImage, "-c", script)
	port := hostPort(t, id, "6379/tcp")
	t.Setenv("G14_REDIS_PASSWORD", testPassword)
	base := []string{"-addr", "localhost:" + port, "-ca", p.caFile, "-nonce", testNonce}

	var w map[string]any
	retry(t, "redis ready", 60*time.Second, func() error {
		var err error
		w, err = call(t, append([]string{"redis-write"}, base...)...)
		return err
	})
	assertTLS(t, w, "TLS 1.3")
	if w["existing"].(float64) != 1000 || w["written"].(float64) != 1000 {
		t.Fatalf("redis-write = %v", w)
	}

	// The loss: the same thing C4 does to the pod, a hard restart.
	docker(t, "restart", "-t", "0", id)
	port = hostPort(t, id, "6379/tcp")
	base[1] = "localhost:" + port
	var e map[string]any
	retry(t, "redis back", 60*time.Second, func() error {
		var err error
		e, err = call(t, append([]string{"redis-exists"}, base...)...)
		return err
	})
	if e["existing"].(float64) != 0 {
		t.Fatalf("keys survived a restart with persistence off: %v", e)
	}

	if _, err := call(t, "redis-exists", "-addr", "localhost:"+port, "-ca", p.otherCAFile, "-nonce", testNonce); err == nil {
		t.Error("wrong CA: connected")
	}
	t.Setenv("G14_REDIS_PASSWORD", "wrong")
	if _, err := call(t, append([]string{"redis-exists"}, base...)...); err == nil {
		t.Error("wrong password: connected")
	}
}

// startNATSCluster runs three JetStream peers n0-n2 with the cluster's
// server settings (TLS client port, HTTPS monitoring, no_advertise) and
// returns their container ids, monitoring host:ports and client URLs.
func startNATSCluster(t *testing.T, p pki) (ids, peers, urls []string) {
	t.Helper()
	netName := "g14-it-" + strings.ToLower(testNonce[len(testNonce)-8:]) + fmt.Sprint(time.Now().UnixNano()%100000)
	docker(t, "network", "create", netName)
	t.Cleanup(func() { exec.Command("docker", "network", "rm", netName).Run() })

	for i := range 3 {
		name := fmt.Sprintf("n%d", i)
		conf := fmt.Sprintf(`port: 4222
https_port: 8222
server_name: %s
tls { cert_file: /tmp/s.crt, key_file: /tmp/s.key }
jetstream { store_dir: /tmp/js, max_file_store: 1G, max_memory_store: 0 }
accounts {
  APP { jetstream: enabled, users: [ { user: gate14, password: %q } ] }
  SYS { users: [ { user: sys, password: "sys-test-only" } ] }
}
system_account: SYS
cluster { name: g14it, port: 6222, no_advertise: true, routes: [ "nats-route://n0:6222", "nats-route://n1:6222", "nats-route://n2:6222" ] }
`, name, testPassword)
		script := `set -e; printf '%s' "$CRT" > /tmp/s.crt; printf '%s' "$KEY" > /tmp/s.key; printf '%s' "$CONF" > /tmp/n.conf; exec nats-server -c /tmp/n.conf`
		ids = append(ids, startContainer(t, "--network", netName, "--name", name+"-"+netName, "--network-alias", name,
			"-p", "127.0.0.1::4222", "-p", "127.0.0.1::8222",
			"-e", "CRT="+p.certPEM, "-e", "KEY="+p.keyPEM, "-e", "CONF="+conf,
			"--entrypoint", "sh", natsImage, "-c", script))
	}
	for _, id := range ids {
		peers = append(peers, "localhost:"+hostPort(t, id, "8222/tcp"))
		urls = append(urls, "tls://localhost:"+hostPort(t, id, "4222/tcp"))
	}
	return ids, peers, urls
}

func TestIntegrationNATS(t *testing.T) {
	p := newPKI(t)
	ids, peers, urls := startNATSCluster(t, p)
	t.Setenv("G14_NATS_PASSWORD", testPassword)
	url := urls[0]

	var r map[string]any
	retry(t, "jetstream cluster ready", 120*time.Second, func() error {
		var err error
		r, err = call(t, "nats-c3", "-url", url, "-ca", p.caFile, "-nonce", testNonce, "-peers", strings.Join(peers, ","))
		return err
	})
	assertTLS(t, r, "TLS 1.3")
	if r["pass"] != true {
		b, _ := json.MarshalIndent(r["checks"], "", "  ")
		t.Fatalf("C3 against a healthy R3 cluster did not pass:\n%s", b)
	}
	if r["stream_deleted"] != true {
		t.Fatalf("stream not deleted: %v", r["delete_error"])
	}
	second := r["second_fetch"].([]any)
	if len(second) != 100 || second[0].(map[string]any)["num_delivered"].(float64) != 2 {
		t.Fatalf("second fetch = %d deliveries", len(second))
	}

	fp, err := call(t, "nats-fingerprint", "-url", url, "-ca", p.caFile)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(fp["streams"].([]any)); n != 0 {
		t.Fatalf("C3's stream should be gone, fingerprint lists %d G14_ streams", n)
	}

	// Negative control: with one peer stopped, the healthz precondition
	// must refuse to start the check.
	docker(t, "stop", "-t", "1", ids[2])
	if _, err := call(t, "nats-c3", "-url", url, "-ca", p.caFile, "-nonce", "20260924T120001Z-0a1b2c3d", "-peers", strings.Join(peers, ",")); err == nil {
		t.Error("nats-c3 ran with a peer down")
	}
	if _, err := call(t, "nats-fingerprint", "-url", url, "-ca", p.otherCAFile); err == nil {
		t.Error("wrong CA: connected")
	}
}

// leaderHook stands in for the harness: on the leader line it hard-kills
// that peer (SIGKILL, as grace period 0) and starts it again after 5 s with
// its store intact, as the StatefulSet recreates the pod on its PVC.
type leaderHook struct {
	t     *testing.T
	ids   []string
	lines []string
}

func (h *leaderHook) Write(b []byte) (int, error) {
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		h.lines = append(h.lines, l)
		name, ok := strings.CutPrefix(l, e5LeaderPrefix)
		if !ok || h.ids == nil {
			continue
		}
		if len(name) != 2 || name[0] != 'n' || name[1] < '0' || name[1] > '2' {
			h.t.Errorf("leader line names %q, not a peer", name)
			continue
		}
		id := h.ids[name[1]-'0']
		docker(h.t, "kill", "-s", "KILL", id)
		go func() {
			time.Sleep(5 * time.Second)
			exec.Command("docker", "start", id).Run()
		}()
	}
	return len(b), nil
}

func TestIntegrationNATSE5(t *testing.T) {
	p := newPKI(t)
	ids, peers, urls := startNATSCluster(t, p)
	t.Setenv("G14_NATS_PASSWORD", testPassword)
	all := strings.Join(urls, ",")
	retry(t, "jetstream cluster ready", 120*time.Second, func() error {
		_, err := call(t, "nats-fingerprint", "-url", all, "-ca", p.caFile)
		return err
	})

	// Negative control first, while all three peers are fresh: nobody
	// deletes the leader, so leadership and rejoin must FAIL.
	hook := &leaderHook{t: t}
	progressOut = hook
	t.Cleanup(func() { progressOut = os.Stdout })
	saved := e5Proc.leaderWait
	e5Proc.leaderWait = 5 * time.Second
	r, err := call(t, "nats-e5", "-url", all, "-ca", p.caFile, "-nonce", "20260924T120001Z-0a1b2c3d", "-peers", strings.Join(peers, ","))
	e5Proc.leaderWait = saved
	if err != nil {
		t.Fatal(err)
	}
	if r["pass"] != false || r["new_leader_ms"].(float64) != -1 || r["rejoin_ms"].(float64) != -1 {
		t.Fatalf("E5 passed without a leader loss: pass=%v new_leader_ms=%v rejoin_ms=%v", r["pass"], r["new_leader_ms"], r["rejoin_ms"])
	}
	if len(hook.lines) != 1 || !strings.HasPrefix(hook.lines[0], e5LeaderPrefix) {
		t.Fatalf("want exactly one leader line, got %q", hook.lines)
	}

	// The real test: the hook kills the announced leader.
	hook = &leaderHook{t: t, ids: ids}
	progressOut = hook
	r, err = call(t, "nats-e5", "-url", all, "-ca", p.caFile, "-nonce", testNonce, "-peers", strings.Join(peers, ","))
	if err != nil {
		t.Fatal(err)
	}
	assertTLS(t, r, "TLS 1.3")
	if r["pass"] != true {
		b, _ := json.MarshalIndent(map[string]any{"checks": r["checks"], "timeline": r["timeline"], "last_errors": r["last_errors"]}, "", "  ")
		t.Fatalf("E5 with the leader killed did not pass:\n%s", b)
	}
	if r["acked_after_new_leader"].(float64) == 0 || r["stream_deleted"] != true {
		t.Fatalf("acked_after_new_leader=%v stream_deleted=%v", r["acked_after_new_leader"], r["stream_deleted"])
	}
	tl, _ := json.Marshal(r["timeline"])
	t.Logf("timeline: %s", tl)
	t.Logf("old=%v new=%v after %vms, rejoin %vms, published=%v acked=%v unacked=%v retried=%v last_seq=%v",
		r["old_leader"], r["new_leader"], r["new_leader_ms"], r["rejoin_ms"], r["published"], r["acked_distinct"], r["unacked"], r["retried"], r["last_seq"])
}
