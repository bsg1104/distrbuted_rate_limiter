package limiter

import (
	"fmt"
	"time"

	"github.com/example/distributed-rate-limiter/config"
	"github.com/example/distributed-rate-limiter/store"
)

type Limiter struct {
	store store.Store
	cfg   *config.Config
}

func New(store store.Store, cfg *config.Config) *Limiter {
	return &Limiter{store: store, cfg: cfg}
}

// Acquire attempts to take a token for a key with given spec. Returns allowed and remaining.
func (l *Limiter) Acquire(key string, spec config.LimitSpec) (bool, float64, error) {
	now := time.Now().UnixMilli()
	allowed, remaining, err := l.store.Acquire(key, 1, spec.Capacity, spec.RefillRate, now)
	if err != nil {
		return false, 0, fmt.Errorf("store error: %w", err)
	}
	return allowed, remaining, nil
}

*** End Patch