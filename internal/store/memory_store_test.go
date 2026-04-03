package store

import (
	"testing"
	"time"
)

func TestMemoryStore_BlockedThenExpires(t *testing.T) {
	now := time.Unix(0, 0)
	clock := func() time.Time { return now }
	s := NewMemoryStoreWithClock(clock)

	key := "ip:1.2.3.4"
	window := 1 * time.Second
	block := 5 * time.Second

	// limit=2
	if d, _ := s.Decide(nil, key, 2, window, block); d != DecisionAllow {
		t.Fatalf("expected allow #1, got %v", d)
	}
	if d, _ := s.Decide(nil, key, 2, window, block); d != DecisionAllow {
		t.Fatalf("expected allow #2, got %v", d)
	}
	if d, _ := s.Decide(nil, key, 2, window, block); d != DecisionExceed {
		t.Fatalf("expected exceed #3, got %v", d)
	}
	if d, _ := s.Decide(nil, key, 2, window, block); d != DecisionBlocked {
		t.Fatalf("expected blocked immediately after exceed, got %v", d)
	}

	now = now.Add(6 * time.Second)
	if d, _ := s.Decide(nil, key, 2, window, block); d != DecisionAllow {
		t.Fatalf("expected allow after block expires, got %v", d)
	}
}
