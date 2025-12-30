package store

import "time"

// Store is an abstract distributed counter/store for token buckets.
// Acquire atomically attempts to take `tokens` from the bucket identified by key.
// capacity and refillRate (tokens/sec) are used to compute refills.
// now is unix milliseconds.
// Returns allowed (bool), remaining tokens (float64), and error if store failure.
type Store interface {
	Acquire(key string, tokens int, capacity int, refillRate float64, now int64) (bool, float64, error)
	Close() error
	Stats() StoreStats
}

type StoreStats struct {
	LastOpLatency time.Duration
	Errors        int64
}

*** End Patch