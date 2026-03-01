package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ielts-master-hub/backend-worker/internal/config"
	"github.com/ielts-master-hub/backend-worker/internal/consumer"
	"github.com/ielts-master-hub/backend-worker/internal/store"
	"github.com/redis/go-redis/v9"
)

func main() {
	log.Println("=== IELTS Master Hub — Scoring Worker ===")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize Redis client
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr(),
	})
	defer rdb.Close()

	// Verify Redis connection
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis at %s: %v", cfg.RedisAddr(), err)
	}
	log.Printf("Connected to Redis at %s", cfg.RedisAddr())

	// Initialize Supabase store
	supabaseStore := store.NewSupabaseStore(cfg.SupabaseURL, cfg.SupabaseServiceRoleKey)

	// Initialize and start consumer
	c := consumer.New(rdb, supabaseStore)

	// Graceful shutdown
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigCh
		log.Printf("Received signal: %v. Shutting down...", sig)
		cancel()
	}()

	log.Println("Worker started. Waiting for scoring requests...")
	if err := c.Start(ctx); err != nil {
		log.Fatalf("Consumer error: %v", err)
	}

	log.Println("Worker stopped gracefully.")
}
