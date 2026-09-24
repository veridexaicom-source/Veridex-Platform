package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Keys expire after an hour so an aborted run leaves nothing behind for
// long. An hour cannot confound the check: the replacement pod must be
// Ready within 120 s of the deletion.
const redisKeyTTL = time.Hour

type redisFlags struct {
	addr, ca, nonce string
	n               int
}

func (r *redisFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&r.addr, "addr", "", "host:port; host must match a DNS name in the server certificate")
	fs.StringVar(&r.ca, "ca", "", "PEM CA file that signed the server certificate")
	fs.StringVar(&r.nonce, "nonce", "", "run nonce")
	fs.IntVar(&r.n, "n", 1000, "number of keys")
}

func (r *redisFlags) parse(name string, args []string) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	r.register(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := required(map[string]string{"-addr": r.addr, "-ca": r.ca}); err != nil {
		return err
	}
	if r.n < 1 || r.n > 100000 {
		return errors.New("-n must be 1..100000")
	}
	return checkNonce(r.nonce)
}

func redisKey(nonce string, i int) string { return "g14:" + nonce + ":" + strconv.Itoa(i) }

// redisConnect authenticates as the gate14 ACL user over TLS 1.3 verified
// against the cache's own CA, and proves it with a PING.
func redisConnect(ctx context.Context, r redisFlags) (*redis.Client, *tlsInfo, error) {
	pw, err := secretEnv("G14_REDIS_PASSWORD")
	if err != nil {
		return nil, nil, err
	}
	host := r.addr
	for i := len(host) - 1; i >= 0; i-- {
		if host[i] == ':' {
			host = host[:i]
			break
		}
	}
	tc, err := clientTLS(r.ca, host, tls.VersionTLS13)
	if err != nil {
		return nil, nil, err
	}
	var (
		mu   sync.Mutex
		info *tlsInfo
	)
	tc.VerifyConnection = func(st tls.ConnectionState) error {
		mu.Lock()
		defer mu.Unlock()
		i := describeTLS(st)
		info = &i
		return nil
	}
	cl := redis.NewClient(&redis.Options{
		Addr:      r.addr,
		Username:  "gate14",
		Password:  pw,
		TLSConfig: tc,
		PoolSize:  2,
		// A replacement pod is a new server; never retry into it silently.
		MaxRetries:  -1,
		DialTimeout: 10 * time.Second,
	})
	if err := cl.Ping(ctx).Err(); err != nil {
		cl.Close()
		return nil, nil, fmt.Errorf("PING as gate14: %w", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if info == nil || !info.Verified {
		cl.Close()
		return nil, nil, errors.New("connection is not TLS with a verified server certificate")
	}
	return cl, info, nil
}

// countExisting returns how many of the run's n keys exist, one EXISTS per
// key, pipelined.
func countExisting(ctx context.Context, cl *redis.Client, nonce string, n int) (int, error) {
	pipe := cl.Pipeline()
	cmds := make([]*redis.IntCmd, n)
	for i := range n {
		cmds[i] = pipe.Exists(ctx, redisKey(nonce, i))
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, err
	}
	total := 0
	for _, c := range cmds {
		total += int(c.Val())
	}
	return total, nil
}

type redisResult struct {
	TLS      tlsInfo `json:"tls"`
	Keys     int     `json:"keys"`
	Written  int     `json:"written,omitempty"`
	Existing int     `json:"existing"`
}

func runRedisWrite(ctx context.Context, args []string) (any, error) {
	var r redisFlags
	if err := r.parse("redis-write", args); err != nil {
		return nil, err
	}
	cl, info, err := redisConnect(ctx, r)
	if err != nil {
		return nil, err
	}
	defer cl.Close()
	pipe := cl.Pipeline()
	for i := range r.n {
		pipe.Set(ctx, redisKey(r.nonce, i), strconv.Itoa(i), redisKeyTTL)
	}
	cmds, err := pipe.Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("SET: %w", err)
	}
	res := redisResult{TLS: *info, Keys: r.n, Written: len(cmds)}
	// Without this, "0 keys exist afterwards" would be true of keys that
	// were never there: the check would prove nothing.
	if res.Existing, err = countExisting(ctx, cl, r.nonce, r.n); err != nil {
		return nil, err
	}
	if res.Existing != r.n {
		return nil, fmt.Errorf("precondition: only %d of %d keys exist right after writing", res.Existing, r.n)
	}
	return res, nil
}

func runRedisExists(ctx context.Context, args []string) (any, error) {
	var r redisFlags
	if err := r.parse("redis-exists", args); err != nil {
		return nil, err
	}
	cl, info, err := redisConnect(ctx, r)
	if err != nil {
		return nil, err
	}
	defer cl.Close()
	res := redisResult{TLS: *info, Keys: r.n}
	if res.Existing, err = countExisting(ctx, cl, r.nonce, r.n); err != nil {
		return nil, err
	}
	return res, nil
}
