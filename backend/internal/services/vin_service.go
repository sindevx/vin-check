package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sinkerd/vin-vehicle/config"
	"github.com/sinkerd/vin-vehicle/internal/dto"
	"github.com/sinkerd/vin-vehicle/pkg/cache"
	"github.com/sinkerd/vin-vehicle/pkg/queue"
)

type VINService struct {
	cache       *cache.Client
	queueClient *queue.QueueClient
	cfg         *config.Config
}

func NewVINService(cache *cache.Client, qc *queue.QueueClient, cfg *config.Config) *VINService {
	return &VINService{cache: cache, queueClient: qc, cfg: cfg}
}

// Lookup checks cache first; on miss creates an async job
func (s *VINService) Lookup(ctx context.Context, req dto.LookupRequest) (interface{}, int, error) {
	validation := ValidateVIN(req.VIN)
	if !validation.Valid {
		return map[string]string{
			"error":   "validation_failed",
			"field":   "vin",
			"code":    validation.ErrorCode,
			"message": validation.ErrorMessage,
		}, 400, nil
	}

	vin := validation.NormalizedVIN

	// Cache hit → return immediately
	cached, err := s.cache.GetVINResult(ctx, vin)
	if err != nil {
		return nil, 500, fmt.Errorf("cache read: %w", err)
	}
	if cached != nil {
		var result dto.VINResult
		if err := json.Unmarshal(cached, &result); err == nil {
			result.Cached = true
			return dto.LookupCachedResponse{Status: "complete", Cached: true, Data: &result}, 200, nil
		}
	}

	// Cache miss → create job
	jobID := uuid.New().String()

	jobState := dto.JobState{
		JobID:     jobID,
		Status:    "pending",
		VIN:       vin,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.cache.SetJob(ctx, jobID, jobState); err != nil {
		return nil, 500, fmt.Errorf("set job state: %w", err)
	}

	// Enqueue async task
	options := map[string]any{
		"depth":                   req.Options.Depth,
		"include_market_pricing":  req.Options.IncludeMarketPricing,
		"include_history_signals": req.Options.IncludeHistorySignals,
		"include_recalls":         req.Options.IncludeRecalls,
	}
	task, err := queue.NewVINLookupTask(queue.VINLookupPayload{
		VIN:        vin,
		JobID:      jobID,
		MarketHint: req.MarketHint,
		Options:    options,
	})
	if err != nil {
		return nil, 500, fmt.Errorf("create task: %w", err)
	}
	if _, err := s.queueClient.Client.Enqueue(task); err != nil {
		return nil, 500, fmt.Errorf("enqueue task: %w", err)
	}

	return dto.LookupPendingResponse{
		Status:           "pending",
		JobID:            jobID,
		EstimatedSeconds: 12,
		PollURL:          fmt.Sprintf("/api/v1/vin/jobs/%s", jobID),
	}, 202, nil
}

// GetJob retrieves job state from Redis
func (s *VINService) GetJob(ctx context.Context, jobID string) (*dto.JobState, error) {
	data, err := s.cache.GetJob(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	var state dto.JobState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	return &state, nil
}
