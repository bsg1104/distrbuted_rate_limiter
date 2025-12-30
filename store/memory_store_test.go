package store

import (
	"testing"
	"time"
)

func TestMemoryStoreBasic(t *testing.T) {
	m := NewMemoryStore()
	key := "k1"
	now := time.Now().UnixMilli()
	ok, rem, err := m.Acquire(key, 1, 5, 1, now)
	if err != nil || !ok {
		t.Fatalf("expected allowed, got %v err=%v", ok, err)
	}
	if rem >= 5 {
		t.Fatalf("expected reduced tokens")
	}
}
