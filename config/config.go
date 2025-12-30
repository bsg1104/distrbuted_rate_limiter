package config

import (
	"encoding/json"
	"os"
	"time"
)

type StoreConfig struct {
	Type      string `json:"type"` // "redis" or "memory"
	RedisAddr string `json:"redis_addr"`
}

type LimitSpec struct {
	RefillRate float64 `json:"refill_rate"` // tokens per second
	Capacity   int     `json:"capacity"`
	Burst      int     `json:"burst"`
}

type Config struct {
	Store          StoreConfig         `json:"store"`
	PerClient      LimitSpec           `json:"per_client"`
	PerEndpoint    map[string]LimitSpec `json:"per_endpoint"`
	StoreLatencyMs int                 `json:"store_latency_ms"`
	ShutdownTimeout time.Duration      `json:"-"`
}

func Load(path string) (*Config, error) {
	c := &Config{
		Store: StoreConfig{Type: "memory"},
		PerClient: LimitSpec{RefillRate: 10, Capacity: 20, Burst: 20},
		PerEndpoint: map[string]LimitSpec{"/api/resource": {RefillRate: 5, Capacity: 10, Burst: 10}},
		StoreLatencyMs: 50,
		ShutdownTimeout: 5 * time.Second,
	}
	f, err := os.Open(path)
	if err != nil {
		return c, nil // use defaults if config missing
	}
	defer f.Close()
	if err := json.NewDecoder(f).Decode(c); err != nil {
		return nil, err
	}
	return c, nil
}
