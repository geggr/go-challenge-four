package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr      string
	StoreStrategy string

	IPRequestsPerSecond    int
	TokenRequestsPerSecond int
	TokenLimits            map[string]int
	BlockDuration          time.Duration

	RedisAddr      string
	RedisPassword  string
	RedisDB        int
	RedisKeyPrefix string
}

func Load() (Config, error) {
	// Best-effort load .env from repo root.
	_ = godotenv.Load()

	cfg := Config{}
	cfg.HTTPAddr = getEnvDefault("HTTP_ADDR", ":8080")
	cfg.StoreStrategy = strings.ToLower(getEnvDefault("STORE_STRATEGY", "redis"))

	ipRPS, err := getEnvInt("RATE_LIMIT_IP_RPS")
	if err != nil {
		return Config{}, err
	}
	tokenRPS, err := getEnvInt("RATE_LIMIT_TOKEN_RPS")
	if err != nil {
		return Config{}, err
	}
	cfg.IPRequestsPerSecond = ipRPS
	cfg.TokenRequestsPerSecond = tokenRPS
	cfg.TokenLimits, err = parseTokenLimits(os.Getenv("TOKEN_LIMITS"))
	if err != nil {
		return Config{}, err
	}

	blockSeconds, err := getEnvInt("BLOCK_DURATION_SECONDS")
	if err != nil {
		return Config{}, err
	}
	if blockSeconds <= 0 {
		return Config{}, fmt.Errorf("BLOCK_DURATION_SECONDS must be > 0")
	}
	cfg.BlockDuration = time.Duration(blockSeconds) * time.Second

	if cfg.StoreStrategy == "redis" {
		cfg.RedisAddr, err = requiredEnv("REDIS_ADDR")
		if err != nil {
			return Config{}, err
		}
		cfg.RedisPassword = os.Getenv("REDIS_PASSWORD")
		cfg.RedisDB = getEnvIntDefault("REDIS_DB", 0)
		cfg.RedisKeyPrefix = getEnvDefault("REDIS_KEY_PREFIX", "rl:")
	} else if cfg.StoreStrategy == "memory" {
		// No Redis settings needed.
		cfg.RedisKeyPrefix = getEnvDefault("REDIS_KEY_PREFIX", "rl:")
	} else {
		return Config{}, fmt.Errorf("invalid STORE_STRATEGY %q (expected redis or memory)", cfg.StoreStrategy)
	}

	return cfg, nil
}

func parseTokenLimits(raw string) (map[string]int, error) {
	m := map[string]int{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return m, nil
	}
	parts := strings.Split(raw, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		kv := strings.SplitN(p, ":", 2)
		if len(kv) != 2 {
			return nil, fmt.Errorf("invalid TOKEN_LIMITS entry %q, expected token:limit", p)
		}
		token := strings.TrimSpace(kv[0])
		limitStr := strings.TrimSpace(kv[1])
		if token == "" {
			return nil, fmt.Errorf("invalid TOKEN_LIMITS entry %q: empty token", p)
		}
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			return nil, fmt.Errorf("invalid TOKEN_LIMITS entry %q: %w", p, err)
		}
		if limit <= 0 {
			return nil, fmt.Errorf("invalid TOKEN_LIMITS entry %q: limit must be > 0", p)
		}
		m[token] = limit
	}
	return m, nil
}

func requiredEnv(key string) (string, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return "", fmt.Errorf("missing required env var %s", key)
	}
	return v, nil
}

func getEnvDefault(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}

func getEnvInt(key string) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return 0, fmt.Errorf("missing required env var %s", key)
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	if n <= 0 {
		return 0, fmt.Errorf("%s must be > 0", key)
	}
	return n, nil
}

func getEnvIntDefault(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
