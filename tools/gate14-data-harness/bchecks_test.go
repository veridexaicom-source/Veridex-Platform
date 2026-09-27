package main

import (
	"context"
	"strings"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	metafake "k8s.io/client-go/metadata/fake"
)

func judged(f func(r *report)) *report {
	now := func() time.Time { return time.Date(2026, 9, 26, 0, 0, 0, 0, time.UTC) }
	r := newReport("G14-BX", "t", nil, now)
	f(r)
	return r
}

func tls13() *tlsInfo { return &tlsInfo{Version: "TLS 1.3", Verified: true} }

// ------------------------------------------------------------ B3

func goodB3() b3Result {
	return b3Result{
		Plaintext: attempt{Error: `FATAL: no pg_hba.conf entry for host "10.42.1.5", user "gate14", database "gate14", no encryption (SQLSTATE 28000)`, SQLState: "28000"},
		TLS:       tls13(), TLSAttempt: attempt{Connected: true}, ServerSSL: true, ServerSSLVersion: "TLSv1.3",
		WrongPassword: attempt{Error: "password authentication failed", SQLState: "28P01"},
	}
}

func TestB3(t *testing.T) {
	if r := judged(func(r *report) { judgeB3(r, goodB3()) }); r.Result() != "PASS" {
		t.Fatalf("good: %s %s", r.Result(), r.Reason())
	}
	for name, mut := range map[string]func(*b3Result){
		"plaintext connected":            func(x *b3Result) { x.Plaintext = attempt{Connected: true} },
		"plaintext refused for password": func(x *b3Result) { x.Plaintext = attempt{Error: "password authentication failed", SQLState: "28P01"} },
		"pg_hba refusal not about encryption": func(x *b3Result) {
			x.Plaintext = attempt{Error: `FATAL: pg_hba.conf rejects connection for host "10.42.1.5", user "gate14", database "gate14", SSL encryption`, SQLState: "28000"}
		},
		"TLS 1.2 negotiated":         func(x *b3Result) { x.TLS.Version = "TLS 1.2"; x.ServerSSLVersion = "TLSv1.2" },
		"server says 1.2":            func(x *b3Result) { x.ServerSSLVersion = "TLSv1.2" },
		"unverified":                 func(x *b3Result) { x.TLS.Verified = false },
		"no TLS info":                func(x *b3Result) { x.TLS = nil },
		"TLS connect failed":         func(x *b3Result) { x.TLSAttempt = attempt{Error: "x"} },
		"server ssl false":           func(x *b3Result) { x.ServerSSL = false },
		"wrong password accepted":    func(x *b3Result) { x.WrongPassword = attempt{Connected: true} },
		"wrong password other error": func(x *b3Result) { x.WrongPassword = attempt{Error: "timeout"} },
	} {
		x := goodB3()
		x.TLS = tls13()
		mut(&x)
		if r := judged(func(r *report) { judgeB3(r, x) }); r.Result() != "FAIL" {
			t.Errorf("%s: %s", name, r.Result())
		}
	}
}

// ------------------------------------------------------------ B4

func goodB4() b4Result {
	av := attempt{Error: "nats: Authorization Violation"}
	return b4Result{
		NoCredentials: av, WrongPassword: av, TLSRequired: true,
		Plaintext: exchange{Error: "EOF"}, TLS: tls13(), Received: true,
		MonitorHTTP:  []httpProbe{{Status: 400}, {Status: 400}, {Error: "reset"}},
		MonitorHTTPS: []httpProbe{{Status: 200}, {Status: 200}, {Status: 200}},
	}
}

func TestB4(t *testing.T) {
	if r := judged(func(r *report) { judgeB4(r, goodB4()) }); r.Result() != "PASS" {
		t.Fatalf("good: %s %s", r.Result(), r.Reason())
	}
	for name, mut := range map[string]func(*b4Result){
		"anonymous connects":      func(x *b4Result) { x.NoCredentials = attempt{Connected: true} },
		"anonymous other error":   func(x *b4Result) { x.NoCredentials = attempt{Error: "i/o timeout"} },
		"tls not required":        func(x *b4Result) { x.TLSRequired = false },
		"plaintext PONG":          func(x *b4Result) { x.Plaintext.Response = "PONG\r\n" },
		"plaintext +OK":           func(x *b4Result) { x.Plaintext.Response = "+OK\r\n" },
		"wrong password accepted": func(x *b4Result) { x.WrongPassword = attempt{Connected: true} },
		"publish not received":    func(x *b4Result) { x.Received = false },
		"publish unverified":      func(x *b4Result) { x.TLS = &tlsInfo{Version: "TLS 1.3"} },
		"plain HTTP 200":          func(x *b4Result) { x.MonitorHTTP[1] = httpProbe{Status: 200} },
		"plain HTTP 3xx":          func(x *b4Result) { x.MonitorHTTP[1] = httpProbe{Status: 301} },
		"only two plain peers":    func(x *b4Result) { x.MonitorHTTP = x.MonitorHTTP[:2] },
		"HTTPS 503":               func(x *b4Result) { x.MonitorHTTPS[2] = httpProbe{Status: 503} },
		"HTTPS error":             func(x *b4Result) { x.MonitorHTTPS[0] = httpProbe{Error: "x509"} },
		"only two HTTPS peers":    func(x *b4Result) { x.MonitorHTTPS = x.MonitorHTTPS[:2] },
	} {
		x := goodB4()
		mut(&x)
		if r := judged(func(r *report) { judgeB4(r, x) }); r.Result() != "FAIL" {
			t.Errorf("%s: %s", name, r.Result())
		}
	}
}

// ------------------------------------------------------------ B5

func goodB5() b5Result {
	x := b5Result{
		Plaintext:        exchange{Error: "read: connection reset by peer"},
		NoAuth:           exchange{Response: "-NOAUTH Authentication required.\r\n"},
		DefaultUser:      exchange{Response: "-WRONGPASS invalid username-password pair or user is disabled.\r\n"},
		DefaultSingleArg: exchange{Response: "-WRONGPASS invalid username-password pair or user is disabled.\r\n"},
		TLS:              tls13(), Gate14Ping: "PONG",
	}
	x.TLS12.Error = "remote error: tls: protocol version not supported"
	return x
}

func TestB5(t *testing.T) {
	if r := judged(func(r *report) { judgeB5(r, goodB5()) }); r.Result() != "PASS" {
		t.Fatalf("good: %s %s", r.Result(), r.Reason())
	}
	// A TLS alert in answer to plaintext is a refusal, not a RESP reply.
	x := goodB5()
	x.Plaintext = exchange{Response: "\x15\x03\x01\x00\x02\x02\x46"}
	if r := judged(func(r *report) { judgeB5(r, x) }); r.Result() != "PASS" {
		t.Fatalf("TLS alert: %s %s", r.Result(), r.Reason())
	}
	for name, mut := range map[string]func(*b5Result){
		"plaintext PONG":          func(x *b5Result) { x.Plaintext.Response = "+PONG\r\n" },
		"plaintext NOAUTH":        func(x *b5Result) { x.Plaintext.Response = "-NOAUTH Authentication required.\r\n" },
		"no auth PONG":            func(x *b5Result) { x.NoAuth.Response = "+PONG\r\n" },
		"default accepted":        func(x *b5Result) { x.DefaultUser.Response = "+OK\r\n" },
		"default single accepted": func(x *b5Result) { x.DefaultSingleArg.Response = "+OK\r\n" },
		"default no reply":        func(x *b5Result) { x.DefaultUser = exchange{Error: "EOF"} },
		"TLS 1.2 accepted":        func(x *b5Result) { x.TLS12.Completed = true; x.TLS12.Version = "TLS 1.2" },
		"gate14 on TLS 1.2":       func(x *b5Result) { x.TLS.Version = "TLS 1.2" },
		"gate14 unverified":       func(x *b5Result) { x.TLS.Verified = false },
		"gate14 failed":           func(x *b5Result) { x.TLS = nil; x.Gate14Ping = ""; x.Gate14Error = "WRONGPASS" },
	} {
		x := goodB5()
		x.TLS = tls13()
		mut(&x)
		if r := judged(func(r *report) { judgeB5(r, x) }); r.Result() != "FAIL" {
			t.Errorf("%s: %s", name, r.Result())
		}
	}
}

// ------------------------------------------------------------ B6

func TestB6Judge(t *testing.T) {
	git := func(name, class string) secretMeta {
		return secretMeta{NS: nsMessaging, Name: name, Annots: map[string]string{trackingID: "nats:/Secret:veridex-messaging/" + name},
			Labels: map[string]string{credClass: class}}
	}
	owned := secretMeta{NS: nsDatabase, Name: "main-ca", Owners: []metav1.OwnerReference{{Kind: "Cluster", Name: "main"}}}
	managed := secretMeta{NS: nsDerived, Name: "redis-cache-tls", Managers: []string{"cert-manager-certificates-issuing"}}
	if r := judged(func(r *report) { judgeB6(r, []secretMeta{git("nats-users", credClassTest), owned, managed}) }); r.Result() != "PASS" {
		t.Fatalf("good: %s %s", r.Result(), r.Reason())
	}
	for name, s := range map[string]secretMeta{
		"Git Secret unlabelled":       git("nats-users", ""),
		"Git Secret production class": git("nats-users", "production"),
		"non-Git Secret, no creator":  {NS: nsDerived, Name: "mystery"},
	} {
		if r := judged(func(r *report) { judgeB6(r, []secretMeta{s, owned}) }); r.Result() != "FAIL" {
			t.Errorf("%s: %s", name, r.Result())
		}
	}
	// An empty listing is not evidence that every Secret conforms.
	if r := judged(func(r *report) { judgeB6(r, nil) }); r.Result() != "FAIL" {
		t.Errorf("empty: %s, want FAIL", r.Result())
	}
}

// B6 end to end over a fake metadata API: the Secret's
// last-applied-configuration (which holds its data under client-side
// apply) must not appear anywhere in the evidence.
func TestB6NeverRecordsSecretData(t *testing.T) {
	const leak = "c2VjcmV0LXZhbHVlLXRoYXQtbXVzdC1ub3QtbGVhaw=="
	obj := &metav1.PartialObjectMetadata{
		TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"},
		ObjectMeta: metav1.ObjectMeta{Name: "nats-users", Namespace: nsMessaging,
			Labels: map[string]string{credClass: credClassTest},
			Annotations: map[string]string{
				trackingID: "nats:/Secret:veridex-messaging/nats-users",
				"kubectl.kubernetes.io/last-applied-configuration": `{"data":{"gate14-password":"` + leak + `"}}`,
			}},
	}
	sch := metafake.NewTestScheme()
	metav1.AddMetaToScheme(sch)
	sch.AddKnownTypeWithName(schema.GroupVersionKind{Version: "v1", Kind: "Secret"}, &metav1.PartialObjectMetadata{})
	sch.AddKnownTypeWithName(schema.GroupVersionKind{Version: "v1", Kind: "SecretList"}, &metav1.PartialObjectMetadataList{})
	h := &harness{k: &kube{meta: metafake.NewSimpleMetadataClient(sch, obj)}}
	r := judged(func(r *report) { h.runB6(context.Background(), r) })
	if r.Result() != "PASS" {
		t.Fatalf("%s %s", r.Result(), r.Reason())
	}
	ev := evidenceFile(config{kubeconfig: "k", checks: []string{"b6"}}, r, "n", 0, time.Now())
	if strings.Contains(ev, leak) || strings.Contains(ev, "last-applied") {
		t.Fatal("B6 evidence contains the last-applied-configuration annotation")
	}
}

// ------------------------------------------------------------ B7

func TestB7(t *testing.T) {
	good := streamsResult{TLS: tlsInfo{Verified: true, Version: "TLS 1.3"}, Streams: []string{"G14_C3_x"}}
	dbs := []string{"gate14", "postgres", "template0", "template1"}
	if r := judged(func(r *report) { judgeB7(r, dbs, []string{"public"}, []string{"public.g14_markers"}, good) }); r.Result() != "PASS" {
		t.Fatalf("good: %s %s", r.Result(), r.Reason())
	}
	if r := judged(func(r *report) { judgeB7(r, dbs, []string{"public"}, nil, streamsResult{TLS: good.TLS}) }); r.Result() != "PASS" {
		t.Fatalf("no streams: %s %s", r.Result(), r.Reason())
	}
	// Tier 2 review, second pass, finding 3: an empty schema listing is not
	// evidence that gate14 holds only the harness's schema.
	if r := judged(func(r *report) { judgeB7(r, dbs, nil, nil, good) }); r.Result() != "FAIL" {
		t.Fatalf("empty schema listing: %s, want FAIL", r.Result())
	}
	for name, f := range map[string]func(r *report){
		"temporal db in main": func(r *report) { judgeB7(r, append(dbs, "temporal"), []string{"public"}, nil, good) },
		"app db in main":      func(r *report) { judgeB7(r, append(dbs, "app"), []string{"public"}, nil, good) },
		"no databases read":   func(r *report) { judgeB7(r, nil, []string{"public"}, nil, good) },
		"extra schema":        func(r *report) { judgeB7(r, dbs, []string{"public", "tenant_a"}, nil, good) },
		"app stream": func(r *report) {
			judgeB7(r, dbs, nil, nil, streamsResult{TLS: good.TLS, Streams: []string{"G14_x", "ORDERS"}})
		},
		"lowercase prefix":   func(r *report) { judgeB7(r, dbs, nil, nil, streamsResult{TLS: good.TLS, Streams: []string{"g14_x"}}) },
		"unverified listing": func(r *report) { judgeB7(r, dbs, nil, nil, streamsResult{Streams: nil}) },
	} {
		if r := judged(f); r.Result() != "FAIL" {
			t.Errorf("%s: %s", name, r.Result())
		}
	}
}

// ------------------------------------------------------------ flags and classes

func TestBChecksFlagsAndClasses(t *testing.T) {
	base := []string{"-kubeconfig", "k", "-out", "o", "-repo-commit", "c", "-image", testImage}
	cfg, err := parseFlags(append(base, "-checks", "b3,b4,b5,b6,b7"))
	if err != nil || len(cfg.checks) != 5 {
		t.Fatalf("%v %v", cfg.checks, err)
	}
	if _, err := parseFlags([]string{"-kubeconfig", "k", "-out", "o", "-repo-commit", "c", "-checks", "b6"}); err != nil {
		t.Errorf("b6 alone must not need -image: %v", err)
	}
	for _, c := range []string{"b3", "b4", "b5", "b7"} {
		if _, err := parseFlags([]string{"-kubeconfig", "k", "-out", "o", "-repo-commit", "c", "-checks", "b6," + c}); err == nil {
			t.Errorf("%s runs a worker and must need -image", c)
		}
	}
	for _, c := range []string{"b3", "b4", "b5"} {
		if len(checkClasses[c]) != 1 || checkClasses[c][0] != "test-write" {
			t.Errorf("%s classes = %v, want test-write", c, checkClasses[c])
		}
	}
	// Without -allow-test-write, B3 is BLOCKED and nothing is created.
	w := newWorld(t)
	h := w.build()
	reps := h.runAll(context.Background(), []string{"b3"}, map[string]bool{})
	if reps[0].Result() != "BLOCKED" || len(w.jobsCreated) != 0 {
		t.Fatalf("b3 without test-write: %s, jobs %v", reps[0].Result(), w.jobsCreated)
	}
}

// Tier 2 review, second pass, finding 2: a different cluster whose API host
// happens to contain the ledger UID must still be the wrong cluster.
func TestWrongClusterEvenIfHostContainsLedgerUID(t *testing.T) {
	w := newWorld(t)
	w.uid = "11111111-2222-3333-4444-555555555555"
	h := w.build()
	h.k.host = "https://" + ledgerKubeSystemUID + ".staging.example.com:6443"
	reps := h.runAll(context.Background(), []string{"b6"}, map[string]bool{})
	if reps[0].Result() != "FAIL" || !strings.Contains(reps[0].Reason(), "wrong cluster") {
		t.Fatalf("got %s %q, want FAIL wrong cluster", reps[0].Result(), reps[0].Reason())
	}
}

func TestEvidenceUID(t *testing.T) {
	for in, want := range map[string]string{
		"kube-system namespace UID " + ledgerKubeSystemUID + "; API https://127.0.0.1:16443":                        ledgerKubeSystemUID,
		"kube-system namespace UID " + ledgerKubeSystemUID:                                                          ledgerKubeSystemUID,
		"kube-system namespace UID 11111111-2222-3333-4444-555555555555; API https://" + ledgerKubeSystemUID + ".x": "11111111-2222-3333-4444-555555555555",
		"API https://" + ledgerKubeSystemUID + ".x":                                                                 "",
		"UNKNOWN": "",
	} {
		if got := evidenceUID(in); got != want {
			t.Errorf("evidenceUID(%q) = %q, want %q", in, got, want)
		}
	}
}
