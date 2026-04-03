package store

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
	prefix string

	decideScript *redis.Script
}

func NewRedisStore(client *redis.Client, keyPrefix string) *RedisStore {
	// Normalise prefix (allow empty).
	prefix := keyPrefix
	decideLua := `
local blockKey = KEYS[1]
local countKey = KEYS[2]
local limit = tonumber(ARGV[1])
local windowMs = tonumber(ARGV[2])
local blockMs = tonumber(ARGV[3])

if redis.call('EXISTS', blockKey) == 1 then
  return -1
end

local current = redis.call('INCR', countKey)
if current == 1 then
	redis.call('PEXPIRE', countKey, windowMs)
end

if current > limit then
	redis.call('SET', blockKey, '1', 'PX', blockMs)
  return 0
end

return 1
`

	return &RedisStore{
		client:       client,
		prefix:       prefix,
		decideScript: redis.NewScript(decideLua),
	}
}

func (s *RedisStore) Decide(ctx context.Context, key string, limit int, window time.Duration, blockTTL time.Duration) (Decision, error) {
	if limit <= 0 {
		return 0, fmt.Errorf("limit must be > 0")
	}
	if window <= 0 {
		return 0, fmt.Errorf("window must be > 0")
	}
	if blockTTL <= 0 {
		return 0, fmt.Errorf("blockTTL must be > 0")
	}

	identity := stableKeyPart(key)
	blockKey := s.prefix + "block:" + identity
	countKey := s.prefix + "count:" + identity

	windowMs := window.Milliseconds()
	blockMs := blockTTL.Milliseconds()
	if windowMs <= 0 {
		windowMs = 1
	}
	if blockMs <= 0 {
		blockMs = 1
	}

	res, err := s.decideScript.Run(ctx, s.client, []string{blockKey, countKey}, limit, windowMs, blockMs).Int()
	if err != nil {
		return 0, err
	}

	switch res {
	case 1:
		return DecisionAllow, nil
	case 0:
		return DecisionExceed, nil
	case -1:
		return DecisionBlocked, nil
	default:
		return 0, fmt.Errorf("unexpected lua result: %d", res)
	}
}

func stableKeyPart(raw string) string {
	// Keep redis keys short and safe. Hash then base64url.
	sum := sha256.Sum256([]byte(raw))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
