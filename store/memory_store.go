package store

import (
	"sync"
	"time"
)

type memBucket struct {
	mu       sync.Mutex
	tokens   float64
	lastTsMs int64
}

type MemoryStore struct {
	mu    sync.RWMutex
	buckets map[string]*memBucket
	stats StoreStats
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{buckets: make(map[string]*memBucket)}
}

func (m *MemoryStore) Acquire(key string, tokens int, capacity int, refillRate float64, now int64) (bool, float64, error) {
	start := time.Now()
	m.mu.RLock()
	b, ok := m.buckets[key]
	m.mu.RUnlock()
	if !ok {
		m.mu.Lock()
		b = &memBucket{tokens: float64(capacity), lastTsMs: now}
		m.buckets[key] = b
		m.mu.Unlock()
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	elapsed := float64(now - b.lastTsMs) / 1000.0
	if elapsed > 0 {
		b.tokens = minFloat(float64(capacity), b.tokens+elapsed*refillRate)
		b.lastTsMs = now
	}
	allowed := false
t := float64(tokens)
	if b.tokens+1e-9 >= t {
		b.tokens -= t
		allowed = true
	}
	remaining := b.tokens
	m.stats.LastOpLatency = time.Since(start)
	return allowed, remaining, nil
}

func (m *MemoryStore) Close() error { return nil }

func (m *MemoryStore) Stats() StoreStats { return m.stats }

func minFloat(a, b float64) float64 { if a<b { return a } ; return b }
