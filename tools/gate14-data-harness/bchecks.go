package main

// O10 bound checks G14-B3 to G14-B7 (acceptance-spec.md, "O10 bound
// checks"). B3-B5 run one worker Job each; the worker only observes, and
// every clause is judged here. B6 reads Secret METADATA only: no Secret
// value ever reaches this process. B7 reads database and schema names on
// the primary, and stream names through a worker Job.

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var (
	nsFour        = []string{"cnpg-system", nsDatabase, nsMessaging, nsDerived}
	gvrSecret     = schema.GroupVersionResource{Version: "v1", Resource: "secrets"}
	b7Databases   = map[string]bool{"postgres": true, "template0": true, "template1": true, "gate14": true}
	b7Schemas     = map[string]bool{"public": true} // g14_markers lives in public
	trackingID    = "argocd.argoproj.io/tracking-id"
	credClass     = "veridex.io/credential-class"
	credClassTest = "test-only-O10"
)

// ---------------------------------------------------------------- worker results

type attempt struct {
	Connected bool   `json:"connected"`
	Error     string `json:"error"`
	SQLState  string `json:"sqlstate"`
}

type exchange struct {
	Sent     string `json:"sent"`
	Response string `json:"response"`
	Error    string `json:"error"`
}

type b3Result struct {
	Plaintext        attempt  `json:"plaintext"`
	TLS              *tlsInfo `json:"tls"`
	TLSAttempt       attempt  `json:"tls_attempt"`
	ServerSSL        bool     `json:"server_ssl"`
	ServerSSLVersion string   `json:"server_ssl_version"`
	WrongPassword    attempt  `json:"wrong_password"`
}

type httpProbe struct {
	URL    string `json:"url"`
	Status int    `json:"status"`
	Error  string `json:"error"`
}

type b4Result struct {
	NoCredentials attempt     `json:"no_credentials"`
	WrongPassword attempt     `json:"wrong_password"`
	TLSRequired   bool        `json:"tls_required"`
	Plaintext     exchange    `json:"plaintext"`
	TLS           *tlsInfo    `json:"tls"`
	Received      bool        `json:"received"`
	PublishError  string      `json:"publish_error"`
	MonitorHTTP   []httpProbe `json:"monitor_http"`
	MonitorHTTPS  []httpProbe `json:"monitor_https"`
}

type b5Result struct {
	Plaintext        exchange `json:"plaintext"`
	NoAuth           exchange `json:"no_auth"`
	DefaultUser      exchange `json:"default_user"`
	DefaultSingleArg exchange `json:"default_single_arg"`
	TLS12            struct {
		Completed bool   `json:"completed"`
		Version   string `json:"version"`
		Error     string `json:"error"`
	} `json:"tls12"`
	TLS         *tlsInfo `json:"tls"`
	Gate14Ping  string   `json:"gate14_ping"`
	Gate14Error string   `json:"gate14_error"`
}

type streamsResult struct {
	TLS     tlsInfo  `json:"tls"`
	Streams []string `json:"streams"`
}

// ---------------------------------------------------------------- judges

func tlsIs(t *tlsInfo, version string) bool { return t != nil && t.Verified && t.Version == version }

func judgeB3(r *report, x b3Result) {
	e := x.Plaintext.Error
	r.assert("sslmode=disable is rejected with a pg_hba.conf … no encryption error",
		!x.Plaintext.Connected && strings.Contains(e, "pg_hba.conf") && strings.Contains(e, "no encryption"),
		"connected=%v error=%q", x.Plaintext.Connected, e)
	r.assert("verify-full with the cluster CA succeeds and reports TLSv1.3",
		x.TLSAttempt.Connected && tlsIs(x.TLS, "TLS 1.3") && x.ServerSSL && x.ServerSSLVersion == "TLSv1.3",
		"connected=%v client=%+v pg_stat_ssl ssl=%v version=%q error=%q", x.TLSAttempt.Connected, x.TLS, x.ServerSSL, x.ServerSSLVersion, x.TLSAttempt.Error)
	r.assert("a wrong password is rejected (SQLSTATE 28P01)",
		!x.WrongPassword.Connected && x.WrongPassword.SQLState == "28P01",
		"connected=%v sqlstate=%q error=%q", x.WrongPassword.Connected, x.WrongPassword.SQLState, x.WrongPassword.Error)
}

func authViolation(a attempt) bool {
	return !a.Connected && strings.Contains(strings.ToLower(a.Error), "authorization violation")
}

func judgeB4(r *report, x b4Result) {
	r.assert("a connection without credentials gets Authorization Violation", authViolation(x.NoCredentials),
		"connected=%v error=%q", x.NoCredentials.Connected, x.NoCredentials.Error)
	r.assert("a plaintext client is refused because the server requires TLS",
		x.TLSRequired && !strings.Contains(x.Plaintext.Response, "PONG") && !strings.Contains(x.Plaintext.Response, "+OK"),
		"INFO tls_required=%v; after plaintext CONNECT+PING: response=%q error=%q", x.TLSRequired, x.Plaintext.Response, x.Plaintext.Error)
	r.assert("a wrong password is refused", authViolation(x.WrongPassword),
		"connected=%v error=%q", x.WrongPassword.Connected, x.WrongPassword.Error)
	r.assert("gate14 over verified TLS can publish", x.TLS != nil && x.TLS.Verified && x.Received,
		"tls=%+v received own message=%v error=%q", x.TLS, x.Received, x.PublishError)
	plainOK := len(x.MonitorHTTP) == 3
	for _, p := range x.MonitorHTTP {
		if p.Error == "" && p.Status < 400 {
			plainOK = false
		}
	}
	r.assert("plain HTTP to 8222 is refused on every peer", plainOK, "%+v", x.MonitorHTTP)
	httpsOK := len(x.MonitorHTTPS) == 3
	for _, p := range x.MonitorHTTPS {
		if p.Error != "" || p.Status != 200 {
			httpsOK = false
		}
	}
	r.assert("HTTPS on 8222 answers on every peer", httpsOK, "%+v", x.MonitorHTTPS)
}

// respReply: the bytes look like a RESP reply, so a plaintext parser
// answered. A TLS alert, a reset or silence does not.
func respReply(s string) bool {
	return s != "" && strings.ContainsRune("+-:$*_#,(!=%~>|", rune(s[0]))
}

func judgeB5(r *report, x b5Result) {
	r.assert("plaintext is refused or reset", !respReply(x.Plaintext.Response),
		"response=%q error=%q", x.Plaintext.Response, x.Plaintext.Error)
	r.assert("TLS without auth gets NOAUTH", strings.HasPrefix(x.NoAuth.Response, "-NOAUTH"),
		"response=%q error=%q", x.NoAuth.Response, x.NoAuth.Error)
	r.assert("default gets WRONGPASS",
		strings.HasPrefix(x.DefaultUser.Response, "-WRONGPASS") && strings.HasPrefix(x.DefaultSingleArg.Response, "-WRONGPASS"),
		"%s: %q; %s: %q", x.DefaultUser.Sent, x.DefaultUser.Response, x.DefaultSingleArg.Sent, x.DefaultSingleArg.Response)
	r.assert("a TLS 1.2 handshake is refused", !x.TLS12.Completed,
		"completed=%v version=%q error=%q", x.TLS12.Completed, x.TLS12.Version, x.TLS12.Error)
	r.assert("gate14 over verified TLS 1.3 works", tlsIs(x.TLS, "TLS 1.3") && x.Gate14Ping == "PONG",
		"tls=%+v PING=%q error=%q", x.TLS, x.Gate14Ping, x.Gate14Error)
}

// secretMeta is what B6 knows about a Secret: never its data.
type secretMeta struct {
	NS, Name string
	Labels   map[string]string
	Annots   map[string]string
	Owners   []metav1.OwnerReference
	Managers []string
}

func creator(s secretMeta) string {
	var parts []string
	for _, o := range s.Owners {
		parts = append(parts, fmt.Sprintf("owner %s/%s", o.Kind, o.Name))
	}
	for _, m := range s.Managers {
		parts = append(parts, "manager "+m)
	}
	return strings.Join(parts, ", ")
}

func judgeB6(r *report, secrets []secretMeta) {
	sort.Slice(secrets, func(i, j int) bool {
		return secrets[i].NS+"/"+secrets[i].Name < secrets[j].NS+"/"+secrets[j].Name
	})
	git := 0
	for _, s := range secrets {
		id := s.NS + "/" + s.Name
		if s.Annots[trackingID] != "" {
			git++
			r.assert("Git-sourced Secret "+id+" carries "+credClass+"="+credClassTest,
				s.Labels[credClass] == credClassTest, "label=%q tracking-id=%q", s.Labels[credClass], s.Annots[trackingID])
			continue
		}
		c := creator(s)
		r.assert("non-Git Secret "+id+" is listed with the controller that created it", c != "", "created by: %s", orUnknown(c))
	}
	// At least one Secret: CNPG and cert-manager always create some in these
	// namespaces, so an empty listing means the read covered nothing, not that
	// every Secret conforms (Tier 2 review 2026-09-26, finding 3).
	r.assert("Secret metadata in the four namespaces was read and is not empty", len(secrets) > 0,
		"%d Secrets, %d Git-sourced", len(secrets), git)
}

func judgeB7(r *report, dbs, schemas, tables []string, streams streamsResult) {
	var extraDB, extraSchema, extraStream []string
	for _, d := range dbs {
		if !b7Databases[d] {
			extraDB = append(extraDB, d)
		}
	}
	for _, s := range schemas {
		if !b7Schemas[s] {
			extraSchema = append(extraSchema, s)
		}
	}
	for _, s := range streams.Streams {
		if !strings.HasPrefix(s, "G14_") {
			extraStream = append(extraStream, s)
		}
	}
	r.assert("Cluster main holds no database other than postgres, template0, template1 and gate14",
		len(dbs) > 0 && len(extraDB) == 0, "databases=%v other=%v", dbs, extraDB)
	r.assert("gate14 holds no schema other than the harness's own (public)",
		len(schemas) > 0 && len(extraSchema) == 0, "schemas=%v other=%v; tables in public: %v", schemas, extraSchema, tables)
	r.assert("no JetStream stream exists outside the G14_ prefix",
		streams.TLS.Verified && len(extraStream) == 0, "tls=%+v streams=%v other=%v", streams.TLS, streams.Streams, extraStream)
}

// ---------------------------------------------------------------- runners

func runJudged[T any](h *harness, ctx context.Context, r *report, t target, check, step string, args []string, judge func(*report, T)) {
	raw, err := h.runStep(ctx, r, t, check, step, args, 3*time.Minute)
	if err != nil {
		r.fail("%s: %v", step, err)
		return
	}
	x, err := decode[T](raw)
	if err != nil {
		r.fail("decode %s: %v", step, err)
		return
	}
	judge(r, x)
}

func (h *harness) runB3(ctx context.Context, r *report) {
	runJudged(h, ctx, r, pgTarget(mainCluster), "b3", "pg-b3", []string{"-host", pgHost(mainCluster)}, judgeB3)
	r.limit("the plaintext attempt sends a random dummy password, never the real one; its rejection is judged on the pg_hba message")
}

func (h *harness) runB4(ctx context.Context, r *report) {
	runJudged(h, ctx, r, natsTarget, "b4", "nats-b4", []string{"-url", natsURL, "-nonce", h.nonce, "-peers", natsPeers()}, judgeB4)
	r.limit("the plaintext probe sends CONNECT with no credentials; the published message is a core NATS message on g14.b4.<nonce>, not stored")
}

func (h *harness) runB5(ctx context.Context, r *report) {
	runJudged(h, ctx, r, redisTarget, "b5", "redis-b5", []string{"-addr", redisAddr}, judgeB5)
	r.limit("the plaintext probe sends PING only; AUTH is only ever sent over verified TLS 1.3")
}

func (h *harness) runB6(ctx context.Context, r *report) {
	var all []secretMeta
	for _, ns := range nsFour {
		list, err := h.k.meta.Resource(gvrSecret).Namespace(ns).List(ctx, metav1.ListOptions{})
		if err != nil {
			r.block("list Secret metadata in %s: %v", ns, err)
			return
		}
		for _, it := range list.Items {
			// Keep only the tracking-id annotation. A client-side-applied
			// Secret's last-applied-configuration annotation holds a copy of
			// its data, so no other annotation is kept, logged or judged.
			s := secretMeta{NS: ns, Name: it.Name, Labels: it.Labels, Annots: map[string]string{trackingID: it.Annotations[trackingID]}, Owners: it.OwnerReferences}
			it.Annotations = nil
			seen := map[string]bool{}
			for _, mf := range it.ManagedFields {
				if !seen[mf.Manager] {
					s.Managers = append(s.Managers, mf.Manager)
					seen[mf.Manager] = true
				}
			}
			r.logf("secret %s/%s tracking-id=%t %s=%q created by: %s", ns, it.Name, s.Annots[trackingID] != "", credClass, it.Labels[credClass], orUnknown(creator(s)))
			all = append(all, s)
		}
	}
	judgeB6(r, all)
	r.limit("metadata only (PartialObjectMetadata): Secret values and types are not read; Git-sourced means the Argo CD tracking-id annotation is set")
}

func (h *harness) runB7(ctx context.Context, r *report) {
	st, err := h.readCluster(ctx, mainCluster)
	if err != nil || st.Primary == "" {
		r.block("read Cluster main primary: %v", err)
		return
	}
	dbs, err := h.psqlDB(ctx, r, st.Primary, "postgres", "SELECT datname FROM pg_database ORDER BY 1")
	if err != nil {
		r.block("%v", err)
		return
	}
	schemas, err := h.psqlDB(ctx, r, st.Primary, "gate14",
		`SELECT nspname FROM pg_namespace WHERE nspname NOT IN ('pg_catalog','information_schema','pg_toast') AND nspname NOT LIKE 'pg\_temp\_%' AND nspname NOT LIKE 'pg\_toast\_temp\_%' ORDER BY 1`)
	if err != nil {
		r.block("%v", err)
		return
	}
	tables, err := h.psqlDB(ctx, r, st.Primary, "gate14",
		`SELECT schemaname || '.' || relname FROM pg_stat_user_tables ORDER BY 1`)
	if err != nil {
		r.block("%v", err)
		return
	}
	raw, err := h.runStep(ctx, r, natsTarget, "b7", "nats-streams", []string{"-url", natsURL}, 2*time.Minute)
	if err != nil {
		r.block("nats-streams: %v", err)
		return
	}
	streams, err := decode[streamsResult](raw)
	if err != nil {
		r.fail("decode nats-streams: %v", err)
		return
	}
	judgeB7(r, dbs, schemas, tables, streams)
	r.limit("streams are listed in gate14's account APP, the only JetStream-enabled account in nats.conf; SYS has no JetStream")
}
