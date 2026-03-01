package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/ielts-master-hub/backend-worker/internal/scoring"
	"github.com/ielts-master-hub/backend-worker/internal/store"
	"github.com/redis/go-redis/v9"
)

const (
	streamKey     = "scoring:requests"
	groupName     = "scoring-workers"
	consumerName  = "worker-1"
)

// Consumer listens to Redis Stream and processes scoring requests.
type Consumer struct {
	rdb   *redis.Client
	store *store.SupabaseStore
}

// New creates a new Consumer instance.
func New(rdb *redis.Client, supabaseStore *store.SupabaseStore) *Consumer {
	return &Consumer{
		rdb:   rdb,
		store: supabaseStore,
	}
}

// Start begins consuming messages from the Redis Stream.
func (c *Consumer) Start(ctx context.Context) error {
	// Create consumer group if it doesn't exist
	err := c.rdb.XGroupCreateMkStream(ctx, streamKey, groupName, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return fmt.Errorf("failed to create consumer group: %w", err)
	}

	log.Printf("[Consumer] Listening on stream: %s (group: %s, consumer: %s)", streamKey, groupName, consumerName)

	for {
		select {
		case <-ctx.Done():
			log.Println("[Consumer] Shutting down...")
			return nil
		default:
			entries, err := c.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    groupName,
				Consumer: consumerName,
				Streams:  []string{streamKey, ">"},
				Count:    1,
				Block:    5 * time.Second,
			}).Result()

			if err != nil {
				if err == redis.Nil {
					continue
				}
				if ctx.Err() != nil {
					return nil
				}
				log.Printf("[Consumer] Error reading stream: %v", err)
				time.Sleep(1 * time.Second)
				continue
			}

			for _, stream := range entries {
				for _, message := range stream.Messages {
					c.processMessage(ctx, message)
				}
			}
		}
	}
}

func (c *Consumer) processMessage(ctx context.Context, message redis.XMessage) {
	payload, ok := message.Values["payload"].(string)
	if !ok {
		log.Printf("[Consumer] Invalid message format: %s", message.ID)
		c.ackMessage(ctx, message.ID)
		return
	}

	var req scoring.ScoringRequest
	if err := json.Unmarshal([]byte(payload), &req); err != nil {
		log.Printf("[Consumer] Failed to parse payload: %v", err)
		c.ackMessage(ctx, message.ID)
		return
	}

	log.Printf("[Consumer] Processing submission: %s (exam: %s, user: %s)",
		req.SubmissionID, req.ExamID, req.UserID)

	// Execute scoring
	result := scoring.Score(req)

	log.Printf("[Consumer] Scored: %d/%d (%.1f%%) for submission %s",
		result.TotalScore, result.MaxScore, result.Percentage, result.SubmissionID)

	// Store result in Supabase
	if err := c.store.SaveResult(ctx, result); err != nil {
		log.Printf("[Consumer] Failed to save result to Supabase: %v", err)
		// Don't ACK — will retry on next read
		return
	}

	c.ackMessage(ctx, message.ID)
}

func (c *Consumer) ackMessage(ctx context.Context, messageID string) {
	if err := c.rdb.XAck(ctx, streamKey, groupName, messageID).Err(); err != nil {
		log.Printf("[Consumer] Failed to ACK message %s: %v", messageID, err)
	}
}
