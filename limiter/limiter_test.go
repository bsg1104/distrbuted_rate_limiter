package limiter

import (
	"testing"
	"time"

	"github.com/example/distributed-rate-limiter/config"
	"github.com/example/distributed-rate-limiter/store"
)

func TestMemoryLimiterBurst(t *testing.T) {
	st := store.NewMemoryStore()
	cfg := &config.Config{PerClient: config.LimitSpec{RefillRate: 1, Capacity: 5}}
	l := New(st, cfg)

	key := "test-client"
	// consume 5 tokens
	for i := 0; i < 5; i++ {
		ok, _, err := l.Acquire(key, cfg.PerClient)
		if err != nil || !ok {
			t.Fatalf("expected allowed, got %v err=%v", ok, err)
		}
	}
	// sixth should be rejected
	ok, _, _ := l.Acquire(key, cfg.PerClient)
	if ok {
		t.Fatalf("expected rejected due to capacity")
	}
	// wait for one token
	time.Sleep(1100 * time.Millisecond)
	ok, _, _ = l.Acquire(key, cfg.PerClient)
	if !ok {
		t.Fatalf("expected allowed after refill")
	}
}
