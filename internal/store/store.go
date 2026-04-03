package store

import (
	"context"
	"time"
)

type Decision int

const (
	DecisionAllow Decision = iota + 1
	DecisionExceed
	DecisionBlocked
)

type Store interface {
	Decide(ctx context.Context, key string, limit int, window time.Duration, blockTTL time.Duration) (Decision, error)
}
