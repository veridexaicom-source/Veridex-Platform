package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// G14-C3 parameters, fixed by the acceptance spec.
const (
	c3Messages   = 100
	c3AckWait    = 5 * time.Second
	c3MaxDeliver = 5
	c3Pause      = 8 * time.Second  // longer than AckWait
	c3Redeliver  = 30 * time.Second // window for the second fetch
	c3FirstFetch = 30 * time.Second // bound on the first fetch
	c3Consumer   = "g14c3"
	// Bound on each JetStream API request. Without it a request made while
	// the cluster has no meta leader waits for the whole run's context.
	jsAPITimeout = 30 * time.Second
)

func apiCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, jsAPITimeout)
}

type natsFlags struct {
	url, ca, server string
}

func (n *natsFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&n.url, "url", "", "NATS URL, tls://host:4222")
	fs.StringVar(&n.ca, "ca", "", "PEM CA file that signed the server certificate")
	fs.StringVar(&n.server, "server-name", "", "name the server certificate must carry (default: the URL host)")
}

// natsConnect connects as gate14 over verified TLS. -url may list several
// servers, comma-separated, all tls://; the certificate name is taken from
// the first. Extra options (E5's reconnect policy) override the defaults.
func natsConnect(n natsFlags, extra ...nats.Option) (*nats.Conn, *tlsInfo, error) {
	if err := required(map[string]string{"-url": n.url, "-ca": n.ca}); err != nil {
		return nil, nil, err
	}
	urls := strings.Split(n.url, ",")
	for _, u := range urls {
		if !strings.HasPrefix(u, "tls://") {
			return nil, nil, errors.New("-url must be tls://")
		}
	}
	pw, err := secretEnv("G14_NATS_PASSWORD")
	if err != nil {
		return nil, nil, err
	}
	host := strings.TrimPrefix(urls[0], "tls://")
	if i := strings.LastIndex(host, ":"); i >= 0 {
		host = host[:i]
	}
	if n.server != "" {
		host = n.server
	}
	tc, err := clientTLS(n.ca, host, tls.VersionTLS12)
	if err != nil {
		return nil, nil, err
	}
	opts := append([]nats.Option{
		nats.UserInfo("gate14", pw),
		nats.Secure(tc),
		nats.Name("gate14-data-worker"),
		nats.Timeout(15 * time.Second),
		nats.MaxReconnects(5),
	}, extra...)
	nc, err := nats.Connect(n.url, opts...)
	if err != nil {
		return nil, nil, fmt.Errorf("connect %s as gate14: %w", n.url, err)
	}
	st, err := nc.TLSConnectionState()
	if err != nil {
		nc.Close()
		return nil, nil, fmt.Errorf("connection is not TLS: %w", err)
	}
	info := describeTLS(st)
	if !info.Verified {
		nc.Close()
		return nil, nil, errors.New("server certificate was not verified")
	}
	return nc, &info, nil
}

type peerHealth struct {
	URL    string `json:"url"`
	Status int    `json:"status"`
	Body   string `json:"body"`
	OK     bool   `json:"ok"`
	Error  string `json:"error,omitempty"`
}

// checkHealthz is the C3 precondition: /healthz?js-enabled-only=true over
// HTTPS on every peer, verified against the same CA.
func checkHealthz(ctx context.Context, caFile string, peers []string) ([]peerHealth, error) {
	var out []peerHealth
	for _, p := range peers {
		host := p
		if i := strings.LastIndex(host, ":"); i >= 0 {
			host = host[:i]
		}
		tc, err := clientTLS(caFile, host, tls.VersionTLS12)
		if err != nil {
			return nil, err
		}
		cl := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{TLSClientConfig: tc}}
		h := peerHealth{URL: "https://" + p + "/healthz?js-enabled-only=true"}
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, h.URL, nil)
		resp, err := cl.Do(req)
		if err != nil {
			h.Error = err.Error()
		} else {
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
			resp.Body.Close()
			h.Status, h.Body = resp.StatusCode, strings.TrimSpace(string(b))
			h.OK = resp.StatusCode == http.StatusOK && strings.Contains(h.Body, `"ok"`)
		}
		out = append(out, h)
	}
	return out, nil
}

type clusterView struct {
	Leader   string        `json:"leader"`
	Replicas []replicaView `json:"replicas"`
}

type replicaView struct {
	Name    string `json:"name"`
	Current bool   `json:"current"`
	Offline bool   `json:"offline"`
}

func viewCluster(ci *jetstream.ClusterInfo) clusterView {
	var v clusterView
	if ci == nil {
		return v
	}
	v.Leader = ci.Leader
	for _, r := range ci.Replicas {
		if r != nil {
			v.Replicas = append(v.Replicas, replicaView{Name: r.Name, Current: r.Current, Offline: r.Offline})
		}
	}
	return v
}

type delivery struct {
	MsgID        string `json:"msg_id"`
	NumDelivered uint64 `json:"num_delivered"`
}

type c3Result struct {
	TLS           tlsInfo       `json:"tls"`
	Health        []peerHealth  `json:"healthz"`
	Stream        string        `json:"stream"`
	Subject       string        `json:"subject"`
	ConfigReplica int           `json:"config_replicas"`
	ClusterStart  clusterView   `json:"cluster_at_create"`
	ClusterEnd    clusterView   `json:"cluster_at_end"`
	PubAcks       int           `json:"pubacks"`
	PubSeqs       []uint64      `json:"pub_seqs"`
	PubDuplicates int           `json:"pub_duplicates"`
	PublishedIDs  []string      `json:"published_ids"`
	First         []delivery    `json:"first_fetch"`
	Second        []delivery    `json:"second_fetch"`
	SecondElapsed string        `json:"second_fetch_elapsed"`
	StreamDeleted bool          `json:"stream_deleted"`
	DeleteError   string        `json:"delete_error,omitempty"`
	Checks        []namedResult `json:"checks"`
	Pass          bool          `json:"pass"`
}

type namedResult struct {
	Name   string `json:"name"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail"`
}

func runNATSC3(ctx context.Context, args []string) (any, error) {
	var n natsFlags
	var nonce, peers string
	fs := flag.NewFlagSet("nats-c3", flag.ContinueOnError)
	n.register(fs)
	fs.StringVar(&nonce, "nonce", "", "run nonce")
	fs.StringVar(&peers, "peers", "", "comma-separated host:port of every peer's HTTPS monitoring endpoint")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if err := checkNonce(nonce); err != nil {
		return nil, err
	}
	if peers == "" {
		return nil, errors.New("required: -peers")
	}
	health, err := checkHealthz(ctx, n.ca, strings.Split(peers, ","))
	if err != nil {
		return nil, err
	}
	for _, h := range health {
		if !h.OK {
			return nil, fmt.Errorf("precondition: %s not healthy (status %d, %s%s)", h.URL, h.Status, h.Body, h.Error)
		}
	}

	nc, info, err := natsConnect(n)
	if err != nil {
		return nil, err
	}
	defer nc.Close()
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	res := &c3Result{
		TLS:     *info,
		Health:  health,
		Stream:  "G14_C3_" + strings.ReplaceAll(nonce, "-", "_"),
		Subject: "g14.c3." + nonce,
	}
	return runC3(ctx, js, res, nonce)
}

// runC3 is steps 1-6 of G14-C3 and the stream deletion afterwards. It is
// separate from runNATSC3 so the integration test can drive it against a
// real JetStream cluster.
func runC3(ctx context.Context, js jetstream.JetStream, res *c3Result, nonce string) (*c3Result, error) {
	// Step 1.
	cctx, cancel := apiCtx(ctx)
	defer cancel()
	s, err := js.CreateStream(cctx, jetstream.StreamConfig{
		Name:     res.Stream,
		Subjects: []string{res.Subject + ".>"},
		Replicas: 3,
		Storage:  jetstream.FileStorage,
	})
	if err != nil {
		return nil, fmt.Errorf("create stream %s: %w", res.Stream, err)
	}
	// Afterwards: the stream is deleted, pass or fail. A context that has
	// already expired must not leave it behind.
	defer func() {
		dctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if err := js.DeleteStream(dctx, res.Stream); err != nil {
			res.DeleteError = err.Error()
		} else {
			res.StreamDeleted = true
		}
	}()

	// Step 2.
	ictx, cancel2 := apiCtx(ctx)
	defer cancel2()
	si, err := s.Info(ictx)
	if err != nil {
		return nil, err
	}
	res.ConfigReplica = si.Config.Replicas
	res.ClusterStart = viewCluster(si.Cluster)

	// Step 3.
	for i := 1; i <= c3Messages; i++ {
		id := fmt.Sprintf("%s-%03d", nonce, i)
		pctx, pcancel := apiCtx(ctx)
		ack, err := js.Publish(pctx, fmt.Sprintf("%s.m%03d", res.Subject, i), []byte(id), jetstream.WithMsgID(id))
		pcancel()
		if err != nil {
			return nil, fmt.Errorf("publish %d: %w", i, err)
		}
		res.PubAcks++
		res.PubSeqs = append(res.PubSeqs, ack.Sequence)
		res.PublishedIDs = append(res.PublishedIDs, id)
		if ack.Duplicate {
			res.PubDuplicates++
		}
	}

	// Step 4.
	kctx, cancel3 := apiCtx(ctx)
	defer cancel3()
	cons, err := s.CreateOrUpdateConsumer(kctx, jetstream.ConsumerConfig{
		Durable:    c3Consumer,
		AckPolicy:  jetstream.AckExplicitPolicy,
		AckWait:    c3AckWait,
		MaxDeliver: c3MaxDeliver,
	})
	if err != nil {
		return nil, fmt.Errorf("create consumer: %w", err)
	}

	// Step 5: fetch up to 100 and ack none.
	res.First, err = fetchUnacked(ctx, cons, c3Messages, c3FirstFetch)
	if err != nil {
		return nil, fmt.Errorf("first fetch: %w", err)
	}

	// Step 6: wait longer than AckWait, fetch again within 30 s.
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(c3Pause):
	}
	start := time.Now()
	res.Second, err = fetchUnacked(ctx, cons, c3Messages, c3Redeliver)
	if err != nil {
		return nil, fmt.Errorf("second fetch: %w", err)
	}
	res.SecondElapsed = time.Since(start).Round(time.Millisecond).String()

	ectx, cancel4 := apiCtx(ctx)
	defer cancel4()
	si, err = s.Info(ectx)
	if err != nil {
		return nil, err
	}
	res.ClusterEnd = viewCluster(si.Cluster)
	res.Checks = judgeC3(res)
	res.Pass = allPass(res.Checks)
	return res, nil
}

// fetchUnacked pulls until `want` distinct message ids have arrived or the
// window closes, acking nothing. A message seen twice inside one window is
// kept twice, so the verdict can see it.
func fetchUnacked(ctx context.Context, cons jetstream.Consumer, want int, window time.Duration) ([]delivery, error) {
	deadline := time.Now().Add(window)
	seen := map[string]bool{}
	var out []delivery
	for len(seen) < want {
		left := time.Until(deadline)
		if left <= 0 {
			break
		}
		batch, err := cons.Fetch(want-len(seen), jetstream.FetchMaxWait(min(left, 5*time.Second)))
		if err != nil {
			return out, err
		}
		for m := range batch.Messages() {
			md, err := m.Metadata()
			if err != nil {
				return out, err
			}
			id := m.Headers().Get(jetstream.MsgIDHeader)
			out = append(out, delivery{MsgID: id, NumDelivered: md.NumDelivered})
			seen[id] = true
		}
		if err := batch.Error(); err != nil && !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, nats.ErrTimeout) {
			return out, err
		}
	}
	return out, nil
}

// judgeC3 applies the acceptance spec's four PASS clauses, one result each.
func judgeC3(r *c3Result) []namedResult {
	published := map[string]bool{}
	for _, id := range r.PublishedIDs {
		published[id] = true
	}
	var checks []namedResult

	checks = append(checks, namedResult{
		Name:   "all 100 PubAcks received",
		Pass:   r.PubAcks == c3Messages && len(published) == c3Messages && r.PubDuplicates == 0,
		Detail: fmt.Sprintf("pubacks=%d distinct_ids=%d duplicates=%d", r.PubAcks, len(published), r.PubDuplicates),
	})

	firstIDs, firstDup := idSet(r.First)
	checks = append(checks, namedResult{
		Name: "first fetch returns exactly the 100 published ids",
		Pass: sameSet(firstIDs, published) && firstDup == 0 && len(r.First) == c3Messages,
		Detail: fmt.Sprintf("deliveries=%d distinct=%d repeated=%d missing=%d unexpected=%d",
			len(r.First), len(firstIDs), firstDup, missing(published, firstIDs), missing(firstIDs, published)),
	})

	secondIDs, secondDup := idSet(r.Second)
	notTwo := 0
	for _, d := range r.Second {
		if d.NumDelivered != 2 {
			notTwo++
		}
	}
	checks = append(checks, namedResult{
		Name: "second fetch within 30 s returns the same 100 ids, each delivered twice",
		Pass: sameSet(secondIDs, published) && secondDup == 0 && len(r.Second) == c3Messages && notTwo == 0,
		Detail: fmt.Sprintf("deliveries=%d distinct=%d repeated=%d missing=%d delivery_count_not_2=%d elapsed=%s",
			len(r.Second), len(secondIDs), secondDup, missing(published, secondIDs), notTwo, r.SecondElapsed),
	})

	names := map[string]bool{}
	if r.ClusterEnd.Leader != "" {
		names[r.ClusterEnd.Leader] = true
	}
	allCurrent := true
	for _, rep := range r.ClusterEnd.Replicas {
		names[rep.Name] = true
		if !rep.Current || rep.Offline {
			allCurrent = false
		}
	}
	checks = append(checks, namedResult{
		Name: "3 replicas, every replica current, on 3 distinct servers",
		Pass: r.ConfigReplica == 3 && len(r.ClusterEnd.Replicas) == 2 && allCurrent && len(names) == 3,
		Detail: fmt.Sprintf("config_replicas=%d leader=%s followers=%v distinct_servers=%d",
			r.ConfigReplica, r.ClusterEnd.Leader, r.ClusterEnd.Replicas, len(names)),
	})
	return checks
}

func idSet(ds []delivery) (map[string]bool, int) {
	set := map[string]bool{}
	dup := 0
	for _, d := range ds {
		if set[d.MsgID] {
			dup++
		}
		set[d.MsgID] = true
	}
	return set, dup
}

func sameSet(a, b map[string]bool) bool {
	return len(a) == len(b) && missing(a, b) == 0
}

// missing counts members of want absent from have.
func missing(want, have map[string]bool) int {
	n := 0
	for k := range want {
		if !have[k] {
			n++
		}
	}
	return n
}

func allPass(cs []namedResult) bool {
	if len(cs) == 0 {
		return false
	}
	for _, c := range cs {
		if !c.Pass {
			return false
		}
	}
	return true
}

type streamPrint struct {
	Name     string `json:"name"`
	Messages uint64 `json:"messages"`
	FirstSeq uint64 `json:"first_seq"`
	LastSeq  uint64 `json:"last_seq"`
}

type natsFingerprintResult struct {
	TLS     tlsInfo       `json:"tls"`
	Streams []streamPrint `json:"streams"`
}

func runNATSFingerprint(ctx context.Context, args []string) (any, error) {
	var n natsFlags
	fs := flag.NewFlagSet("nats-fingerprint", flag.ContinueOnError)
	n.register(fs)
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	nc, info, err := natsConnect(n)
	if err != nil {
		return nil, err
	}
	defer nc.Close()
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	res := natsFingerprintResult{TLS: *info, Streams: []streamPrint{}}
	lctx, cancel := apiCtx(ctx)
	defer cancel()
	lister := js.ListStreams(lctx)
	for si := range lister.Info() {
		if !strings.HasPrefix(si.Config.Name, "G14_") {
			continue
		}
		res.Streams = append(res.Streams, streamPrint{Name: si.Config.Name, Messages: si.State.Msgs, FirstSeq: si.State.FirstSeq, LastSeq: si.State.LastSeq})
	}
	if err := lister.Err(); err != nil {
		return nil, err
	}
	sort.Slice(res.Streams, func(i, j int) bool { return res.Streams[i].Name < res.Streams[j].Name })
	return res, nil
}
