package store

import (
	"context"
	"sync"
	"time"
)

type MemoryStore struct {
	mu  sync.Mutex
	now func() time.Time
	m   map[string]*memEntry
}

type memEntry struct {
	windowStart time.Time
	count       int
	blockedTill time.Time
	lastSeen    time.Time
}

func NewMemoryStore() *MemoryStore {
	return NewMemoryStoreWithClock(time.Now)
}

func NewMemoryStoreWithClock(now func() time.Time) *MemoryStore {
	if now == nil {
		now = time.Now
	}
	return &MemoryStore{now: now, m: map[string]*memEntry{}}
}

func (s *MemoryStore) Decide(_ context.Context, key string, limit int, window time.Duration, blockTTL time.Duration) (Decision, error) {
	now := s.now()

	s.mu.Lock()
	defer s.mu.Unlock()

	ent := s.m[key]
	if ent == nil {
		ent = &memEntry{windowStart: now, lastSeen: now}
		s.m[key] = ent
	}

	ent.lastSeen = now
	if now.Before(ent.blockedTill) {
		s.maybeCleanup(now, window, blockTTL)
		return DecisionBlocked, nil
	}

	if now.Sub(ent.windowStart) >= window {
		ent.windowStart = now
		ent.count = 0
	}

	ent.count++
	if ent.count > limit {
		ent.blockedTill = now.Add(blockTTL)
		s.maybeCleanup(now, window, blockTTL)
		return DecisionExceed, nil
	}

	s.maybeCleanup(now, window, blockTTL)
	return DecisionAllow, nil
}

func (s *MemoryStore) maybeCleanup(now time.Time, window time.Duration, blockTTL time.Duration) {
	// Opportunistic cleanup to avoid unbounded growth.
	// Keep it very cheap: only run occasionally.
	if len(s.m) < 1024 {
		return
	}
	threshold := window
	if blockTTL > threshold {
		threshold = blockTTL
	}
	threshold = threshold * 2
	for k, v := range s.m {
		if now.Sub(v.lastSeen) > threshold && now.After(v.blockedTill) {
			delete(s.m, k)
		}
	}
}
