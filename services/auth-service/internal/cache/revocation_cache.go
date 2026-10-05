package cache

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/redis/rueidis"
)

// RevocationCache is the Redis copy of the revocation record (unit 52 D17,
// gate ledger O36). The database (access_token_cutoffs, ended impersonation
// sessions) is the durable record; ForwardAuth reads this copy.
//
// The marker key says the copy is complete. It has no TTL, so a Redis
// restart or flush removes it with every revocation, and ForwardAuth denies
// until a rebuild has copied the database back and set it again.
//
// Key names match handler.redisRevocationChecker.
const (
	RevocationMarkerKey = "revoked:loaded"
	revocationEpochKey  = "revoked:epoch"
	userCutoffPrefix    = "revoked:user:"
	jtiPrefix           = "revoked:jti:"
)

// setCutoffIfLater keeps the later of the stored and the new cutoff, so a
// rebuild copying an older database value never overwrites a newer cutoff
// written meanwhile, and two concurrent revocations cannot lower it. A value
// that does not parse is replaced.
var setCutoffIfLater = rueidis.NewLuaScript(`
local cur = tonumber(redis.call('GET', KEYS[1]))
if cur and cur >= tonumber(ARGV[1]) then return 0 end
redis.call('SET', KEYS[1], ARGV[1], 'EX', ARGV[2])
return 1`)

// markLoadedIfEpoch sets the marker only if the epoch key still holds the
// value the rebuild started under. A restart during the rebuild removes the
// epoch, so a rebuild that wrote half its keys to the old instance cannot
// mark the new, incomplete one as loaded.
var markLoadedIfEpoch = rueidis.NewLuaScript(`
if redis.call('GET', KEYS[1]) == ARGV[1] then
  redis.call('SET', KEYS[2], ARGV[1])
  return 1
end
return 0`)

type RevocationCache struct {
	client rueidis.Client
}

func NewRevocationCache(client rueidis.Client) *RevocationCache {
	return &RevocationCache{client: client}
}

// ttlSeconds rounds up and never returns less than one second.
func ttlSeconds(d time.Duration) string {
	s := int64((d + time.Second - 1) / time.Second)
	if s < 1 {
		s = 1
	}
	return strconv.FormatInt(s, 10)
}

// WriteUserCutoff stores userID's cutoff (Unix seconds) for ttl, unless a
// later one is already stored.
func (c *RevocationCache) WriteUserCutoff(ctx context.Context, userID uuid.UUID, cutoff time.Time, ttl time.Duration) error {
	err := setCutoffIfLater.Exec(ctx, c.client,
		[]string{userCutoffPrefix + userID.String()},
		[]string{strconv.FormatInt(cutoff.Unix(), 10), ttlSeconds(ttl)}).Error()
	if err != nil {
		return fmt.Errorf("write revoked:user cutoff: %w", err)
	}
	return nil
}

// WriteRevokedJTI marks one token as revoked for ttl.
func (c *RevocationCache) WriteRevokedJTI(ctx context.Context, jti uuid.UUID, ttl time.Duration) error {
	secs, _ := strconv.ParseInt(ttlSeconds(ttl), 10, 64)
	err := c.client.Do(ctx, c.client.B().Set().Key(jtiPrefix+jti.String()).Value("1").ExSeconds(secs).Build()).Error()
	if err != nil {
		return fmt.Errorf("write revoked:jti: %w", err)
	}
	return nil
}

// InvalidateMarker removes the marker, so ForwardAuth denies until the next
// rebuild. Used when a revocation reached the database but not Redis. DEL
// is allowed even when Redis refuses writes for lack of memory.
func (c *RevocationCache) InvalidateMarker(ctx context.Context) error {
	return c.client.Do(ctx, c.client.B().Del().Key(RevocationMarkerKey).Build()).Error()
}

// Loaded reports whether the marker is present.
func (c *RevocationCache) Loaded(ctx context.Context) (bool, error) {
	n, err := c.client.Do(ctx, c.client.B().Exists().Key(RevocationMarkerKey).Build()).AsInt64()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// BeginRebuild returns the current epoch, creating one if this Redis has
// none (a fresh or restarted instance).
func (c *RevocationCache) BeginRebuild(ctx context.Context) (string, error) {
	if err := c.client.Do(ctx, c.client.B().Set().Key(revocationEpochKey).Value(uuid.NewString()).Nx().Build()).Error(); err != nil && !rueidis.IsRedisNil(err) {
		return "", fmt.Errorf("create revocation epoch: %w", err)
	}
	epoch, err := c.client.Do(ctx, c.client.B().Get().Key(revocationEpochKey).Build()).ToString()
	if err != nil {
		return "", fmt.Errorf("read revocation epoch: %w", err)
	}
	return epoch, nil
}

// FinishRebuild sets the marker if the epoch is unchanged since
// BeginRebuild, and reports whether it did.
func (c *RevocationCache) FinishRebuild(ctx context.Context, epoch string) (bool, error) {
	n, err := markLoadedIfEpoch.Exec(ctx, c.client,
		[]string{revocationEpochKey, RevocationMarkerKey}, []string{epoch}).AsInt64()
	if err != nil {
		return false, fmt.Errorf("set revocation marker: %w", err)
	}
	return n == 1, nil
}
