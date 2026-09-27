package main

// Client side of the O10 bound checks G14-B3 (PostgreSQL), G14-B4 (NATS),
// G14-B5 (Redis) and the stream listing of G14-B7. Each subcommand only
// observes: it runs every probe, records what the server answered, and
// leaves every PASS/FAIL judgement to the harness.
//
// No real credential is ever sent over a plaintext connection. The
// plaintext probes send no credential (NATS, Redis) or a random dummy
// password (PostgreSQL, whose startup message must name a user).

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const probeTimeout = 10 * time.Second

// attempt is the outcome of one connection attempt.
type attempt struct {
	Connected bool   `json:"connected"`
	Error     string `json:"error,omitempty"`
	SQLState  string `json:"sqlstate,omitempty"`
}

// exchange is what a server sent back to a raw protocol probe.
type exchange struct {
	Sent     string `json:"sent"`
	Response string `json:"response"`
	Error    string `json:"error,omitempty"`
}

func randomSecret() string {
	b := make([]byte, 16)
	rand.Read(b)
	return "g14-dummy-" + hex.EncodeToString(b)
}

func attemptOf(err error) attempt {
	if err == nil {
		return attempt{Connected: true}
	}
	a := attempt{Error: err.Error()}
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		a.SQLState = pe.Code
	}
	return a
}

// readReply reads what the server sends within the probe timeout, up to
// 512 bytes, from r (the connection itself, or the buffered reader that
// already holds bytes read from it). A reset, EOF or timeout is recorded,
// not returned.
func readReply(c net.Conn, r io.Reader) (string, string) {
	c.SetReadDeadline(time.Now().Add(probeTimeout))
	buf := make([]byte, 512)
	n, err := io.ReadAtLeast(r, buf, 1)
	s := string(buf[:n])
	if err != nil {
		return s, err.Error()
	}
	// Collect whatever else arrives immediately (e.g. a -ERR after PONG).
	c.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	if m, _ := r.Read(buf); m > 0 {
		s += string(buf[:m])
	}
	return s, ""
}

func rawExchange(c net.Conn, send string) exchange {
	return rawExchangeVia(c, c, send)
}

// rawExchangeVia writes send to c and reads the reply through r. When an
// earlier read on c went through a bufio.Reader, r must be that reader:
// bytes it already buffered belong to the reply (Tier 2 review 2026-09-26,
// second pass, finding 1).
func rawExchangeVia(c net.Conn, r io.Reader, send string) exchange {
	x := exchange{Sent: strings.TrimSpace(send)}
	c.SetWriteDeadline(time.Now().Add(probeTimeout))
	if _, err := io.WriteString(c, send); err != nil {
		x.Error = "write: " + err.Error()
		return x
	}
	x.Response, x.Error = readReply(c, r)
	return x
}

// natsPlaintextProbe connects without TLS, reads the server's INFO, then
// sends CONNECT (no credentials) and PING, all through one reader.
func natsPlaintextProbe(ctx context.Context, hostport string) (info string, tlsRequired bool, x exchange) {
	d := net.Dialer{Timeout: probeTimeout}
	c, err := d.DialContext(ctx, "tcp", hostport)
	if err != nil {
		return "", false, exchange{Error: "dial: " + err.Error()}
	}
	defer c.Close()
	br := bufio.NewReader(c)
	c.SetReadDeadline(time.Now().Add(probeTimeout))
	line, rerr := br.ReadString('\n')
	info = strings.TrimSpace(line)
	if rerr == nil && strings.HasPrefix(info, "INFO ") {
		var i struct {
			TLSRequired bool `json:"tls_required"`
		}
		if json.Unmarshal([]byte(strings.TrimPrefix(info, "INFO ")), &i) == nil {
			tlsRequired = i.TLSRequired
		}
	}
	x = rawExchangeVia(c, br, "CONNECT {\"verbose\":false,\"pedantic\":false,\"tls_required\":false}\r\nPING\r\n")
	return info, tlsRequired, x
}

// ---------------------------------------------------------------- B3

type pgB3Result struct {
	Plaintext        attempt  `json:"plaintext"`
	PlaintextNote    string   `json:"plaintext_note"`
	TLS              *tlsInfo `json:"tls,omitempty"`
	TLSAttempt       attempt  `json:"tls_attempt"`
	ServerSSL        bool     `json:"server_ssl"`
	ServerSSLVersion string   `json:"server_ssl_version"`
	WrongPassword    attempt  `json:"wrong_password"`
}

func runPGB3(ctx context.Context, args []string) (any, error) {
	var p pgFlags
	fs := flag.NewFlagSet("pg-b3", flag.ContinueOnError)
	p.register(fs)
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if err := required(map[string]string{"-host": p.host, "-ca": p.ca}); err != nil {
		return nil, err
	}
	user, err := secretEnv("G14_PG_USER")
	if err != nil {
		return nil, err
	}
	pw, err := secretEnv("G14_PG_PASSWORD")
	if err != nil {
		return nil, err
	}
	res := pgB3Result{PlaintextNote: "sslmode=disable with a random dummy password; the real password is never sent in plaintext"}

	// 1. sslmode=disable: no TLS at all.
	cfg, err := pgx.ParseConfig(fmt.Sprintf("host=%s port=%d dbname=%s sslmode=disable connect_timeout=15", p.host, p.port, p.db))
	if err != nil {
		return nil, err
	}
	cfg.User, cfg.Password, cfg.TLSConfig, cfg.Fallbacks = user, randomSecret(), nil, nil
	if c, err := pgx.ConnectConfig(ctx, cfg); err == nil {
		c.Close(ctx)
		res.Plaintext = attempt{Connected: true}
	} else {
		res.Plaintext = attemptOf(err)
	}

	// 2. verify-full: the real password over TLS verified against the
	// cluster CA. TLS 1.2 is allowed here so the evidence shows what the
	// server negotiates rather than what the client forced.
	conn, info, err := pgConnectWith(ctx, p, user, pw, tls.VersionTLS12)
	res.TLSAttempt = attemptOf(err)
	if err == nil {
		res.TLS = info
		qerr := conn.QueryRow(ctx, `SELECT ssl, coalesce(version, '') FROM pg_stat_ssl WHERE pid = pg_backend_pid()`).
			Scan(&res.ServerSSL, &res.ServerSSLVersion)
		conn.Close(ctx)
		if qerr != nil {
			return nil, fmt.Errorf("read pg_stat_ssl: %w", qerr)
		}
	}

	// 3. A wrong password over the same verified TLS.
	c, _, err := pgConnectWith(ctx, p, user, randomSecret(), tls.VersionTLS12)
	if err == nil {
		c.Close(ctx)
	}
	res.WrongPassword = attemptOf(err)
	return res, nil
}

// ---------------------------------------------------------------- B4

type httpProbe struct {
	URL    string `json:"url"`
	Status int    `json:"status"`
	Body   string `json:"body"`
	Error  string `json:"error,omitempty"`
}

type natsB4Result struct {
	NoCredentials  attempt     `json:"no_credentials"`
	WrongPassword  attempt     `json:"wrong_password"`
	PlaintextInfo  string      `json:"plaintext_info"`
	TLSRequired    bool        `json:"tls_required"`
	Plaintext      exchange    `json:"plaintext"`
	TLS            *tlsInfo    `json:"tls,omitempty"`
	Subject        string      `json:"subject"`
	Published      bool        `json:"published"`
	Received       bool        `json:"received"`
	PublishError   string      `json:"publish_error,omitempty"`
	MonitorHTTP    []httpProbe `json:"monitor_http"`
	MonitorHTTPS   []httpProbe `json:"monitor_https"`
	PlaintextNotes string      `json:"plaintext_notes"`
}

func natsAttempt(url string, opts ...nats.Option) attempt {
	nc, err := nats.Connect(url, append(opts, nats.Timeout(probeTimeout), nats.NoReconnect())...)
	if err != nil {
		return attempt{Error: err.Error()}
	}
	nc.Close()
	return attempt{Connected: true}
}

func httpGet(ctx context.Context, cl *http.Client, url string) httpProbe {
	p := httpProbe{URL: url}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		p.Error = err.Error()
		return p
	}
	resp, err := cl.Do(req)
	if err != nil {
		p.Error = err.Error()
		return p
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
	p.Status, p.Body = resp.StatusCode, strings.TrimSpace(string(b))
	return p
}

func runNATSB4(ctx context.Context, args []string) (any, error) {
	var n natsFlags
	var nonce, peers string
	fs := flag.NewFlagSet("nats-b4", flag.ContinueOnError)
	n.register(fs)
	fs.StringVar(&nonce, "nonce", "", "run nonce")
	fs.StringVar(&peers, "peers", "", "comma-separated monitoring host:port of every peer")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if err := required(map[string]string{"-url": n.url, "-ca": n.ca, "-peers": peers}); err != nil {
		return nil, err
	}
	if err := checkNonce(nonce); err != nil {
		return nil, err
	}
	if strings.Contains(n.url, ",") || !strings.HasPrefix(n.url, "tls://") {
		return nil, errors.New("-url must be one tls:// server")
	}
	hostport := strings.TrimPrefix(n.url, "tls://")
	host := hostport[:strings.LastIndex(hostport, ":")]
	if n.server != "" {
		host = n.server
	}
	tc, err := clientTLS(n.ca, host, tls.VersionTLS12)
	if err != nil {
		return nil, err
	}
	res := natsB4Result{PlaintextNotes: "the plaintext probe sends CONNECT with no credentials, then PING"}

	// 1. Verified TLS, no credentials.
	res.NoCredentials = natsAttempt(n.url, nats.Secure(tc))
	// 2. Verified TLS, gate14 with a wrong password.
	res.WrongPassword = natsAttempt(n.url, nats.Secure(tc), nats.UserInfo("gate14", randomSecret()))

	// 3. Plaintext: read the server's INFO, then speak plaintext NATS.
	res.PlaintextInfo, res.TLSRequired, res.Plaintext = natsPlaintextProbe(ctx, hostport)

	// 4. gate14 over verified TLS publishes, and receives its own message.
	nc, info, err := natsConnect(n)
	if err != nil {
		res.PublishError = err.Error()
	} else {
		res.TLS = info
		res.Subject = "g14.b4." + nonce
		sub, err := nc.SubscribeSync(res.Subject)
		if err == nil {
			err = nc.Flush()
		}
		if err == nil {
			err = nc.Publish(res.Subject, []byte(nonce))
			res.Published = err == nil
		}
		if err == nil {
			var m *nats.Msg
			if m, err = sub.NextMsg(probeTimeout); err == nil {
				res.Received = string(m.Data) == nonce
			}
		}
		if err == nil {
			err = nc.LastError()
		}
		if err != nil {
			res.PublishError = err.Error()
		}
		nc.Close()
	}

	// 5. Monitoring port on every peer: plain HTTP, then verified HTTPS.
	plain := &http.Client{Timeout: probeTimeout}
	for _, p := range strings.Split(peers, ",") {
		res.MonitorHTTP = append(res.MonitorHTTP, httpGet(ctx, plain, "http://"+p+"/healthz"))
		ph := p[:strings.LastIndex(p, ":")]
		ptc, err := clientTLS(n.ca, ph, tls.VersionTLS12)
		if err != nil {
			return nil, err
		}
		sec := &http.Client{Timeout: probeTimeout, Transport: &http.Transport{TLSClientConfig: ptc}}
		res.MonitorHTTPS = append(res.MonitorHTTPS, httpGet(ctx, sec, "https://"+p+"/healthz"))
	}
	return res, nil
}

// ---------------------------------------------------------------- B5

type tlsHandshake struct {
	Completed bool   `json:"completed"`
	Version   string `json:"version,omitempty"`
	Error     string `json:"error,omitempty"`
}

type redisB5Result struct {
	Plaintext        exchange     `json:"plaintext"`
	NoAuth           exchange     `json:"no_auth"`
	DefaultUser      exchange     `json:"default_user"`
	DefaultSingleArg exchange     `json:"default_single_arg"`
	TLS12            tlsHandshake `json:"tls12"`
	TLS              *tlsInfo     `json:"tls,omitempty"`
	Gate14Ping       string       `json:"gate14_ping"`
	Gate14Error      string       `json:"gate14_error,omitempty"`
	Notes            string       `json:"notes"`
}

func runRedisB5(ctx context.Context, args []string) (any, error) {
	var r redisFlags
	fs := flag.NewFlagSet("redis-b5", flag.ContinueOnError)
	r.register(fs)
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if err := required(map[string]string{"-addr": r.addr, "-ca": r.ca}); err != nil {
		return nil, err
	}
	pw, err := secretEnv("G14_REDIS_PASSWORD")
	if err != nil {
		return nil, err
	}
	host := r.addr[:strings.LastIndex(r.addr, ":")]
	res := redisB5Result{Notes: "the plaintext probe sends PING only; AUTH is sent only over verified TLS 1.3. " +
		"default_user uses a random password; default_single_arg is the one-argument AUTH (the default user) with the gate14 password"}
	d := net.Dialer{Timeout: probeTimeout}

	// 1. Plaintext PING.
	if c, err := d.DialContext(ctx, "tcp", r.addr); err != nil {
		res.Plaintext = exchange{Sent: "PING", Error: "dial: " + err.Error()}
	} else {
		res.Plaintext = rawExchange(c, "PING\r\n")
		c.Close()
	}

	// 2-4. Verified TLS 1.3, one fresh connection per probe.
	tlsProbe := func(send string, label string) exchange {
		tc, err := clientTLS(r.ca, host, tls.VersionTLS13)
		if err != nil {
			return exchange{Sent: label, Error: err.Error()}
		}
		c, err := (&tls.Dialer{NetDialer: &d, Config: tc}).DialContext(ctx, "tcp", r.addr)
		if err != nil {
			return exchange{Sent: label, Error: "tls dial: " + err.Error()}
		}
		defer c.Close()
		x := rawExchange(c, send)
		x.Sent = label // never echo a password into the evidence
		return x
	}
	res.NoAuth = tlsProbe("PING\r\n", "PING")
	res.DefaultUser = tlsProbe(fmt.Sprintf("AUTH default %s\r\n", randomSecret()), "AUTH default <random>")
	res.DefaultSingleArg = tlsProbe(fmt.Sprintf("AUTH %s\r\n", pw), "AUTH <gate14 password>")

	// 5. A client that offers TLS 1.2 at most.
	tc12, err := clientTLS(r.ca, host, tls.VersionTLS12)
	if err != nil {
		return nil, err
	}
	tc12.MaxVersion = tls.VersionTLS12
	if c, err := (&tls.Dialer{NetDialer: &d, Config: tc12}).DialContext(ctx, "tcp", r.addr); err != nil {
		res.TLS12.Error = err.Error()
	} else {
		res.TLS12 = tlsHandshake{Completed: true, Version: tls.VersionName(c.(*tls.Conn).ConnectionState().Version)}
		c.Close()
	}

	// 6. gate14 over verified TLS 1.3.
	cl, info, err := redisConnect(ctx, r)
	if err != nil {
		res.Gate14Error = err.Error()
	} else {
		res.TLS = info
		res.Gate14Ping, err = cl.Ping(ctx).Result()
		if err != nil {
			res.Gate14Error = err.Error()
		}
		cl.Close()
	}
	return res, nil
}

// ---------------------------------------------------------------- B7

type natsStreamsResult struct {
	TLS     tlsInfo  `json:"tls"`
	Streams []string `json:"streams"`
}

// runNATSStreams lists every stream in gate14's account (APP, the only
// JetStream-enabled account), whatever its name.
func runNATSStreams(ctx context.Context, args []string) (any, error) {
	var n natsFlags
	fs := flag.NewFlagSet("nats-streams", flag.ContinueOnError)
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
	lctx, cancel := apiCtx(ctx)
	defer cancel()
	res := natsStreamsResult{TLS: *info, Streams: []string{}}
	names := js.StreamNames(lctx)
	for s := range names.Name() {
		res.Streams = append(res.Streams, s)
	}
	if err := names.Err(); err != nil {
		return nil, err
	}
	sort.Strings(res.Streams)
	return res, nil
}
