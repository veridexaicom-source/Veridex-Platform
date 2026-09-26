package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"regexp"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// The marker table. `nonce` holds the run nonce plus a tag (C1, A, B), so
// every row is attributable to one run and one step. created_at is the
// inserting transaction's now(): each marker is its own autocommitted
// statement, so it trails the commit by the statement's run time only.
const createMarkers = `CREATE TABLE IF NOT EXISTS g14_markers (
	id         bigserial   PRIMARY KEY,
	nonce      text        NOT NULL UNIQUE,
	created_at timestamptz NOT NULL DEFAULT now()
)`

// The G14-C4 PostgreSQL fingerprint, exactly as the acceptance spec states it.
const fingerprintSQL = `SELECT count(*), coalesce(md5(string_agg(id || ':' || nonce, ',' ORDER BY id)), '')
FROM g14_markers`

var tagRE = regexp.MustCompile(`^[A-Z0-9]{1,4}$`)

type pgFlags struct {
	host, ca, db string
	port         int
}

func (p *pgFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&p.host, "host", "", "PostgreSQL host; must match a DNS name in the server certificate")
	fs.StringVar(&p.ca, "ca", "", "PEM CA file that signed the server certificate")
	fs.StringVar(&p.db, "db", "gate14", "database")
	fs.IntVar(&p.port, "port", 5432, "port")
}

// pgConnect connects as the gate14 role (G14_PG_USER / G14_PG_PASSWORD)
// over TLS 1.3, verifying the server against the cluster's own CA and host
// name. There is no plaintext fallback: the TLS configuration is ours, not
// derived from an sslmode, and Fallbacks is empty.
func pgConnect(ctx context.Context, p pgFlags) (*pgx.Conn, *tlsInfo, error) {
	if err := required(map[string]string{"-host": p.host, "-ca": p.ca}); err != nil {
		return nil, nil, err
	}
	user, err := secretEnv("G14_PG_USER")
	if err != nil {
		return nil, nil, err
	}
	pw, err := secretEnv("G14_PG_PASSWORD")
	if err != nil {
		return nil, nil, err
	}
	return pgConnectWith(ctx, p, user, pw, tls.VersionTLS13)
}

// pgConnectWith is pgConnect with explicit credentials and minimum TLS
// version (G14-B3 probes a wrong password and records the negotiated
// version). Verification is the same and cannot be turned off.
func pgConnectWith(ctx context.Context, p pgFlags, user, pw string, minVersion uint16) (*pgx.Conn, *tlsInfo, error) {
	tc, err := clientTLS(p.ca, p.host, minVersion)
	if err != nil {
		return nil, nil, err
	}
	var (
		mu   sync.Mutex
		info *tlsInfo
	)
	// Runs after the standard chain and host-name verification succeeded.
	tc.VerifyConnection = func(st tls.ConnectionState) error {
		mu.Lock()
		defer mu.Unlock()
		i := describeTLS(st)
		info = &i
		return nil
	}

	cfg, err := pgx.ParseConfig(fmt.Sprintf("host=%s port=%d dbname=%s sslmode=disable connect_timeout=15", p.host, p.port, p.db))
	if err != nil {
		return nil, nil, err
	}
	cfg.User, cfg.Password = user, pw
	cfg.TLSConfig = tc
	cfg.Fallbacks = nil
	cfg.RuntimeParams["application_name"] = "gate14-data-worker"

	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("connect %s as %s: %w", p.host, user, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if info == nil || !info.Verified {
		conn.Close(ctx)
		return nil, nil, errors.New("connection is not TLS with a verified server certificate")
	}
	return conn, info, nil
}

type markerRow struct {
	ID        int64  `json:"id"`
	Marker    string `json:"marker"`
	CreatedAt string `json:"created_at"`
	// The WAL file holding the current insert position right after the
	// commit, pg_walfile_name(pg_current_wal_lsn()), and that position.
	WALFile string `json:"walfile"`
	LSN     string `json:"lsn"`
}

func insertMarker(ctx context.Context, conn *pgx.Conn, marker string) (markerRow, error) {
	r := markerRow{Marker: marker}
	if _, err := conn.Exec(ctx, createMarkers); err != nil {
		return r, fmt.Errorf("create g14_markers: %w", err)
	}
	var at time.Time
	if err := conn.QueryRow(ctx, `INSERT INTO g14_markers (nonce) VALUES ($1) RETURNING id, created_at`, marker).Scan(&r.ID, &at); err != nil {
		return r, fmt.Errorf("insert marker: %w", err)
	}
	r.CreatedAt = at.UTC().Format(time.RFC3339Nano)
	if err := conn.QueryRow(ctx, `SELECT pg_walfile_name(pg_current_wal_lsn()), pg_current_wal_lsn()::text`).Scan(&r.WALFile, &r.LSN); err != nil {
		return r, fmt.Errorf("read WAL position: %w", err)
	}
	return r, nil
}

func markerName(nonce, tag string) string { return nonce + "-" + tag }

type pgInsertResult struct {
	TLS    tlsInfo   `json:"tls"`
	Server string    `json:"server_version"`
	Row    markerRow `json:"row"`
}

func runPGInsert(ctx context.Context, args []string) (any, error) {
	var p pgFlags
	var nonce, tag string
	fs := flag.NewFlagSet("pg-insert", flag.ContinueOnError)
	p.register(fs)
	fs.StringVar(&nonce, "nonce", "", "run nonce")
	fs.StringVar(&tag, "tag", "", "marker tag, e.g. C1 or A")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if err := checkNonce(nonce); err != nil {
		return nil, err
	}
	if !tagRE.MatchString(tag) {
		return nil, fmt.Errorf("-tag %q must match %s", tag, tagRE)
	}
	conn, info, err := pgConnect(ctx, p)
	if err != nil {
		return nil, err
	}
	defer conn.Close(ctx)
	row, err := insertMarker(ctx, conn, markerName(nonce, tag))
	if err != nil {
		return nil, err
	}
	return pgInsertResult{TLS: *info, Server: conn.PgConn().ParameterStatus("server_version"), Row: row}, nil
}

type pgPointResult struct {
	TLS tlsInfo `json:"tls"`
	// T, the recovery target: a whole second (CloudNativePG's targetTime
	// takes RFC 3339), at least 2 s after marker A's created_at.
	T string `json:"t"`
	// Rows with created_at <= T, counted on the source right after T was
	// chosen. The restored row count must equal this.
	SourceCountAtT int64     `json:"source_count_at_t"`
	B              markerRow `json:"b"`
}

// targetAfter returns the first whole second that is at least `gap` after
// `after`: the earliest acceptable recovery target.
func targetAfter(after time.Time, gap time.Duration) time.Time {
	t := after.Add(gap).Truncate(time.Second)
	if t.Before(after.Add(gap)) {
		t = t.Add(time.Second)
	}
	return t.UTC()
}

func runPGPoint(ctx context.Context, args []string) (any, error) {
	var p pgFlags
	var nonce, afterS string
	fs := flag.NewFlagSet("pg-point", flag.ContinueOnError)
	p.register(fs)
	fs.StringVar(&nonce, "nonce", "", "run nonce")
	fs.StringVar(&afterS, "after", "", "marker A's created_at (RFC 3339)")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if err := checkNonce(nonce); err != nil {
		return nil, err
	}
	after, err := time.Parse(time.RFC3339Nano, afterS)
	if err != nil {
		return nil, fmt.Errorf("-after: %w", err)
	}
	conn, info, err := pgConnect(ctx, p)
	if err != nil {
		return nil, err
	}
	defer conn.Close(ctx)

	// Step 3: T is PostgreSQL time, at least 2 s after A's commit. A's
	// created_at precedes its commit by the INSERT's own duration, so T is
	// chosen a further second out, on a whole second.
	target := targetAfter(after, 3*time.Second)
	for {
		var now time.Time
		if err := conn.QueryRow(ctx, `SELECT now()`).Scan(&now); err != nil {
			return nil, err
		}
		if !now.Before(target) {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(min(target.Sub(now), time.Second)):
		}
	}
	res := pgPointResult{TLS: *info, T: target.Format(time.RFC3339)}
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM g14_markers WHERE created_at <= $1`, target).Scan(&res.SourceCountAtT); err != nil {
		return nil, err
	}

	// Step 4: wait 2 s, then marker B.
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(2 * time.Second):
	}
	b, err := insertMarker(ctx, conn, markerName(nonce, "B"))
	if err != nil {
		return nil, err
	}
	bAt, _ := time.Parse(time.RFC3339Nano, b.CreatedAt)
	if !bAt.After(target.Add(2 * time.Second)) {
		return nil, fmt.Errorf("marker B's created_at %s is not more than 2 s after T %s", b.CreatedAt, res.T)
	}
	res.B = b
	return res, nil
}

type fingerprint struct {
	TableExists bool   `json:"table_exists"`
	Count       int64  `json:"count"`
	MD5         string `json:"md5"`
}

func readFingerprint(ctx context.Context, conn *pgx.Conn) (fingerprint, error) {
	var f fingerprint
	var reg *string
	if err := conn.QueryRow(ctx, `SELECT to_regclass('g14_markers')::text`).Scan(&reg); err != nil {
		return f, err
	}
	if reg == nil {
		return f, nil
	}
	f.TableExists = true
	err := conn.QueryRow(ctx, fingerprintSQL).Scan(&f.Count, &f.MD5)
	return f, err
}

type pgFingerprintResult struct {
	TLS         tlsInfo     `json:"tls"`
	Fingerprint fingerprint `json:"fingerprint"`
}

func runPGFingerprint(ctx context.Context, args []string) (any, error) {
	var p pgFlags
	fs := flag.NewFlagSet("pg-fingerprint", flag.ContinueOnError)
	p.register(fs)
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	conn, info, err := pgConnect(ctx, p)
	if err != nil {
		return nil, err
	}
	defer conn.Close(ctx)
	f, err := readFingerprint(ctx, conn)
	if err != nil {
		return nil, err
	}
	return pgFingerprintResult{TLS: *info, Fingerprint: f}, nil
}

type pgRestoreResult struct {
	TLS         tlsInfo     `json:"tls"`
	InRecovery  bool        `json:"in_recovery"`
	APresent    bool        `json:"a_present"`
	BPresent    bool        `json:"b_present"`
	Fingerprint fingerprint `json:"fingerprint"`
}

func runPGRestoreVerify(ctx context.Context, args []string) (any, error) {
	var p pgFlags
	var nonce string
	fs := flag.NewFlagSet("pg-restore-verify", flag.ContinueOnError)
	p.register(fs)
	fs.StringVar(&nonce, "nonce", "", "run nonce")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if err := checkNonce(nonce); err != nil {
		return nil, err
	}
	conn, info, err := pgConnect(ctx, p)
	if err != nil {
		return nil, err
	}
	defer conn.Close(ctx)
	res := pgRestoreResult{TLS: *info}
	if err := conn.QueryRow(ctx, `SELECT pg_is_in_recovery()`).Scan(&res.InRecovery); err != nil {
		return nil, err
	}
	if res.Fingerprint, err = readFingerprint(ctx, conn); err != nil {
		return nil, err
	}
	if !res.Fingerprint.TableExists {
		return res, nil
	}
	q := `SELECT EXISTS (SELECT 1 FROM g14_markers WHERE nonce = $1)`
	if err := conn.QueryRow(ctx, q, markerName(nonce, "A")).Scan(&res.APresent); err != nil {
		return nil, err
	}
	if err := conn.QueryRow(ctx, q, markerName(nonce, "B")).Scan(&res.BPresent); err != nil {
		return nil, err
	}
	return res, nil
}
