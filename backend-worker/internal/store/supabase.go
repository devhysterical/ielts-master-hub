package store

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ielts-master-hub/backend-worker/internal/scoring"
)

// SupabaseStore handles persistence of scoring results to Supabase.
type SupabaseStore struct {
	baseURL        string
	serviceRoleKey string
	httpClient     *http.Client
}

// NewSupabaseStore creates a new SupabaseStore instance.
func NewSupabaseStore(baseURL, serviceRoleKey string) *SupabaseStore {
	return &SupabaseStore{
		baseURL:        baseURL,
		serviceRoleKey: serviceRoleKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SaveResult persists a scoring result to the Supabase "scoring_results" table.
func (s *SupabaseStore) SaveResult(ctx context.Context, result scoring.ScoringResult) error {
	url := fmt.Sprintf("%s/rest/v1/scoring_results", s.baseURL)

	body, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("failed to marshal result: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", s.serviceRoleKey)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.serviceRoleKey))
	req.Header.Set("Prefer", "return=minimal")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request to Supabase: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("supabase returned status %d", resp.StatusCode)
	}

	log.Printf("[Store] Result saved for submission: %s", result.SubmissionID)
	return nil
}
