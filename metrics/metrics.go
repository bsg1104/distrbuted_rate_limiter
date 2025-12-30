package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	RequestLatency = prometheus.NewHistogram(prometheus.HistogramOpts{
		Name: "rl_request_latency_seconds",
		Help: "Request latency seconds",
		Buckets: prometheus.DefBuckets,
	})
	AcceptedRequests = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "rl_requests_accepted_total",
		Help: "Accepted requests",
	})
	RejectedRequests = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "rl_requests_rejected_total",
		Help: "Rejected requests",
	})
	StoreFailures = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "rl_store_failures_total",
		Help: "Store failures",
	})
	StoreLatencyMs = prometheus.NewHistogram(prometheus.HistogramOpts{
		Name: "rl_store_latency_ms",
		Help: "Store operation latency ms",
		Buckets: []float64{1,5,10,20,50,100,200,500,1000},
	})
)

func Register() {
	prometheus.MustRegister(RequestLatency, AcceptedRequests, RejectedRequests, StoreFailures, StoreLatencyMs)
}

func Handler() http.Handler { return promhttp.Handler() }
