package cache

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/rueidis"
)

type PIICache struct {
	client rueidis.Client
	ttl    time.Duration
}

func NewPIICache(client rueidis.Client, ttl time.Duration) *PIICache {
	return &PIICache{client: client, ttl: ttl}
}

func (c *PIICache) GetClearance(ctx context.Context, userID uuid.UUID) (int, error) {
	key := fmt.Sprintf("pii:clearance:%s", userID.String())

	val, err := c.client.Do(ctx, c.client.B().Get().Key(key).Build()).ToString()
	if err != nil {
		return 0, fmt.Errorf("get pii clearance: %w", err)
	}

	level, err := strconv.Atoi(val)
	if err != nil {
		return 0, fmt.Errorf("parse pii clearance: %w", err)
	}

	return level, nil
}

func (c *PIICache) SetClearance(ctx context.Context, userID uuid.UUID, level int) error {
	key := fmt.Sprintf("pii:clearance:%s", userID.String())
	return c.client.Do(ctx, c.client.B().Set().Key(key).Value(strconv.Itoa(level)).Ex(c.ttl).Build()).Error()
}

func (c *PIICache) Invalidate(ctx context.Context, userID uuid.UUID) error {
	key := fmt.Sprintf("pii:clearance:%s", userID.String())
	return c.client.Do(ctx, c.client.B().Del().Key(key).Build()).Error()
}
