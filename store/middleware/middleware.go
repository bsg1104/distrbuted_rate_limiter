package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/example/distributed-rate-limiter/config"
	"github.com/example/distributed-rate-limiter/limiter"
	"github.com/example/distributed-rate-limiter/metrics"
	"github.com/example/distributed-rate-limiter/store"
)

type LimiterMiddleware struct {
	lim *limiter.Limiter
	cfg *config.Config
	store store.Store
}

func NewLimiterMiddleware(st store.Store, cfg *config.Config) *LimiterMiddleware {
	l := limiter.New(st, cfg)
	return &LimiterMiddleware{lim: l, cfg: cfg, store: st}
}

func (m *LimiterMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		client := r.Header.Get("X-Client-ID")
		if client == "" {
			client = "anon"
		}
		path := r.URL.Path
		// Compose keys
		clientKey := "client:" + client
		endpointKey := "endpoint:" + path

		// First per-client
		spec := m.cfg.PerClient
		ok, _, err := m.lim.Acquire(clientKey, spec)
		if err != nil {
			metrics.StoreFailures.Inc()
			log.Printf("store error: %v", err)
			m.handleStoreFailure(w)
			return
		}
		if !ok {
			metrics.RejectedRequests.Inc()
			http.Error(w, "rate limited (client)", http.StatusTooManyRequests)
			return
		}

		// Then per-endpoint
		if epSpec, okSpec := m.cfg.PerEndpoint[path]; okSpec {
			ok2, _, err2 := m.lim.Acquire(client+"|"+endpointKey, epSpec)
			if err2 != nil {
				metrics.StoreFailures.Inc()
				log.Printf("store error: %v", err2)
				m.handleStoreFailure(w)
				return
			}
			if !ok2 {
				metrics.RejectedRequests.Inc()
				http.Error(w, "rate limited (endpoint)", http.StatusTooManyRequests)
				return
			}
		}

		metrics.AcceptedRequests.Inc()
		next.ServeHTTP(w, r)
		lat := time.Since(start)
		metrics.RequestLatency.Observe(lat.Seconds())

		// Load-shedding: if store latency high, mark and optionally shed.
		stats := m.store.Stats()
		if stats.LastOpLatency > time.Duration(m.cfg.StoreLatencyMs)*time.Millisecond {
			metrics.StoreLatencyMs.Observe(float64(stats.LastOpLatency.Milliseconds()))
			// If latency is very high, shed proactively
			if stats.LastOpLatency > time.Duration(m.cfg.StoreLatencyMs*5)*time.Millisecond {
				log.Printf("shedding due to store latency %v", stats.LastOpLatency)
				http.Error(w, "service overloaded", http.StatusServiceUnavailable)
			}
		}
	})
}

func (m *LimiterMiddleware) handleStoreFailure(w http.ResponseWriter) {
	// Simple fail-fast: reject
	http.Error(w, "rate limiter store failure", http.StatusServiceUnavailable)
}

func (m *LimiterMiddleware) Shutdown(ctx context.Context) error {
	// close store if needed
	return m.store.Close()
}
