package cache

import (
	"context"
	"fmt"

	"github.com/redis/rueidis"
)

func NewRedisClient(ctx context.Context, redisURL string) (rueidis.Client, error) {
	opts, err := rueidis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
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
