package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func goodC3() *c3Result {
	r := &c3Result{ConfigReplica: 3, PubAcks: 100, SecondElapsed: "1s"}
	for i := 1; i <= 100; i++ {
		id := fmt.Sprintf("n-%03d", i)
		r.PublishedIDs = append(r.PublishedIDs, id)
		r.First = append(r.First, delivery{MsgID: id, NumDelivered: 1})
		r.Second = append(r.Second, delivery{MsgID: id, NumDelivered: 2})
	}
	r.ClusterEnd = clusterView{Leader: "nats-0", Replicas: []replicaView{{Name: "nats-1", Current: true}, {Name: "nats-2", Current: true}}}
	return r
}

func TestJudgeC3Pass(t *testing.T) {
	cs := judgeC3(goodC3())
	if !allPass(cs) {
		t.Fatalf("expected PASS, got %+v", cs)
	}
	if len(cs) != 4 {
		t.Fatalf("one check per PASS clause: want 4, got %d", len(cs))
	}
}

// Each mutation breaks exactly one acceptance clause; each must FAIL.
func TestJudgeC3Failures(t *testing.T) {
	cases := map[string]func(r *c3Result){
		"missing puback":          func(r *c3Result) { r.PubAcks = 99 },
		"duplicate publish":       func(r *c3Result) { r.PubDuplicates = 1 },
		"first fetch short":       func(r *c3Result) { r.First = r.First[:99] },
		"first fetch repeat":      func(r *c3Result) { r.First[5] = r.First[4] },
		"first fetch foreign id":  func(r *c3Result) { r.First[0].MsgID = "other" },
		"second fetch short":      func(r *c3Result) { r.Second = r.Second[:99] },
		"second delivered once":   func(r *c3Result) { r.Second[7].NumDelivered = 1 },
		"second delivered thrice": func(r *c3Result) { r.Second[7].NumDelivered = 3 },
		"second extra delivery":   func(r *c3Result) { r.Second = append(r.Second, r.Second[0]) },
		"replica not current":     func(r *c3Result) { r.ClusterEnd.Replicas[1].Current = false },
		"replica offline":         func(r *c3Result) { r.ClusterEnd.Replicas[0].Offline = true },
		"co-located replicas":     func(r *c3Result) { r.ClusterEnd.Replicas[1].Name = "nats-0" },
		"only two members":        func(r *c3Result) { r.ClusterEnd.Replicas = r.ClusterEnd.Replicas[:1] },
		"R1 stream":               func(r *c3Result) { r.ConfigReplica = 1 },
		"no leader":               func(r *c3Result) { r.ClusterEnd.Leader = "" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			r := goodC3()
			mutate(r)
			if allPass(judgeC3(r)) {
				t.Fatal("expected FAIL")
			}
		})
	}
}

func TestAllPassEmptyIsFail(t *testing.T) {
	if allPass(nil) {
		t.Fatal("no checks must never be PASS")
	}
}

func TestTargetAfter(t *testing.T) {
	a := time.Date(2026, 9, 24, 10, 0, 0, 400_000_000, time.UTC)
	got := targetAfter(a, 3*time.Second)
	if want := time.Date(2026, 9, 24, 10, 0, 4, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("got %s want %s", got, want)
	}
	if got.Sub(a) < 2*time.Second {
		t.Fatal("T must be at least 2 s after A")
	}
	exact := time.Date(2026, 9, 24, 10, 0, 0, 0, time.UTC)
	if got := targetAfter(exact, 3*time.Second); !got.Equal(exact.Add(3 * time.Second)) {
		t.Fatalf("whole-second input: got %s", got)
	}
}

func TestNonce(t *testing.T) {
	for _, ok := range []string{"20260924T101010Z-0a1b2c3d"} {
		if checkNonce(ok) != nil {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "x", "20260924T101010Z-0A1B2C3D", "20260924T101010Z-0a1b2c3d;drop", "20260924t101010z-0a1b2c3d"} {
		if checkNonce(bad) == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestClientTLSRequiresCA(t *testing.T) {
	if _, err := clientTLS("", "x", 0); err == nil {
		t.Fatal("no CA must be an error, never an unverified client")
	}
	empty := filepath.Join(t.TempDir(), "ca.crt")
	os.WriteFile(empty, []byte("not a cert"), 0o600)
	if _, err := clientTLS(empty, "x", 0); err == nil {
		t.Fatal("a CA file with no certificate must be an error")
	}
}

func TestDispatchErrorsAreOneLine(t *testing.T) {
	for _, args := range [][]string{nil, {"nope"}, {"pg-insert", "-nonce", "bad"}, {"redis-write", "-addr", "a:1", "-ca", "x", "-nonce", "20260924T101010Z-0a1b2c3d", "-n", "0"}} {
		var out bytes.Buffer
		if code := dispatch(args, &out); code != 1 {
			t.Errorf("%v: exit %d, want 1", args, code)
		}
		lines := strings.Split(strings.TrimSpace(out.String()), "\n")
		if len(lines) != 1 || !strings.HasPrefix(lines[0], errorPrefix) {
			t.Errorf("%v: want one %q line, got %q", args, errorPrefix, out.String())
		}
	}
}

func TestMissingPasswordNamesVariableOnly(t *testing.T) {
	t.Setenv("G14_REDIS_PASSWORD", "")
	ca := filepath.Join(t.TempDir(), "ca.crt")
	_, _, err := redisConnect(context.Background(), redisFlags{addr: "h:1", ca: ca, nonce: "20260924T101010Z-0a1b2c3d", n: 1})
	if err == nil || !strings.Contains(err.Error(), "G14_REDIS_PASSWORD") {
		t.Fatalf("got %v", err)
	}
}
