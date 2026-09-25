package cache

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"github.com/redis/rueidis"
)

// NewRedisClient connects to Redis. caFile, when set, is the PEM CA that
// signed the server certificate: Veridex's Redis servers use an internal
// cert-manager CA, which the system roots (all a bare rediss:// URL trusts)
// do not contain, so TLS verification would otherwise fail. A CA with a
// non-TLS URL is refused rather than silently ignored.
func NewRedisClient(ctx context.Context, redisURL, caFile string) (rueidis.Client, error) {
	opts, err := rueidis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	if caFile != "" {
		if opts.TLSConfig == nil {
			return nil, fmt.Errorf("REDIS_CA_FILE is set but REDIS_URL is not rediss://")
		}
		pem, err := os.ReadFile(caFile)
		if err != nil {
			return nil, fmt.Errorf("read redis CA: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("redis CA file %s holds no PEM certificate", caFile)
		}
		opts.TLSConfig.RootCAs = pool
		opts.TLSConfig.MinVersion = tls.VersionTLS13
	}
	client, err := rueidis.NewClient(opts)
	if err != nil {
		return nil, fmt.Errorf("new redis client: %w", err)
	}
	return client, nil
}

func HealthCheck(ctx context.Context, client rueidis.Client) error {
	return client.Do(ctx, client.B().Ping().Build()).Error()
}
