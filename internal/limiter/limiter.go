package limiter

import (
	"context"
	"fmt"
	"time"

	"challenge-6/internal/store"
)

const ExceededBody = "\"you have reached the maximum number of requests or actions allowed within a certain time frame\""

type Input struct {
	IP    string
	Token string
}

type Result struct {
	Allowed bool
	Reason  store.Decision
}

type Limiter struct {
	store         store.Store
	ipLimitRPS    int
	defaultTokRPS int
	tokenLimits   map[string]int
	window        time.Duration
	blockTTL      time.Duration
}

func New(s store.Store, ipLimitRPS int, defaultTokenLimitRPS int, tokenLimits map[string]int, blockTTL time.Duration) (*Limiter, error) {
	if s == nil {
		return nil, fmt.Errorf("store is nil")
	}
	if ipLimitRPS <= 0 {
		return nil, fmt.Errorf("ipLimitRPS must be > 0")
	}
	if defaultTokenLimitRPS <= 0 {
		return nil, fmt.Errorf("defaultTokenLimitRPS must be > 0")
	}
	if blockTTL <= 0 {
		return nil, fmt.Errorf("blockTTL must be > 0")
	}
	if tokenLimits == nil {
		tokenLimits = map[string]int{}
	}

	return &Limiter{
		store:         s,
		ipLimitRPS:    ipLimitRPS,
		defaultTokRPS: defaultTokenLimitRPS,
		tokenLimits:   tokenLimits,
		window:        1 * time.Second,
		blockTTL:      blockTTL,
	}, nil
}

func (l *Limiter) Check(ctx context.Context, in Input) (Result, error) {
	idKey, limit := l.identityAndLimit(in)
	decision, err := l.store.Decide(ctx, idKey, limit, l.window, l.blockTTL)
	if err != nil {
		return Result{}, err
	}
	return Result{Allowed: decision == store.DecisionAllow, Reason: decision}, nil
}

func (l *Limiter) identityAndLimit(in Input) (key string, limit int) {
	if in.Token != "" {
		limit = l.defaultTokRPS
		if v, ok := l.tokenLimits[in.Token]; ok {
			limit = v
		}
		return "token:" + in.Token, limit
	}
	return "ip:" + in.IP, l.ipLimitRPS
}
