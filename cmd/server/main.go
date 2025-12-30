package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/example/distributed-rate-limiter/config"
	"github.com/example/distributed-rate-limiter/middleware"
	"github.com/example/distributed-rate-limiter/metrics"
	"github.com/example/distributed-rate-limiter/store"
)

func main() {
	cfgPath := flag.String("config", "config.json", "path to config.json")
	addr := flag.String("addr", ":8080", "server listen address")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	var st store.Store
	if cfg.Store.Type == "redis" {
		st, err = store.NewRedisStore(cfg.Store.RedisAddr)
		if err != nil {
			log.Printf("redis not available, falling back to memory store: %v", err)
			st = store.NewMemoryStore()
		}
	} else {
		st = store.NewMemoryStore()
	}

	lim := middleware.NewLimiterMiddleware(st, cfg)

	metrics.Register()

	h := http.NewServeMux()
	h.Handle("/metrics", metrics.Handler())
	h.HandleFunc("/api/resource", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	wrapped := lim.Handler(h)

	srv := &http.Server{Addr: *addr, Handler: wrapped}

	go func() {
		log.Printf("listening %s", *addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		fmt.Printf("shutdown error: %v\n", err)
	}
}
