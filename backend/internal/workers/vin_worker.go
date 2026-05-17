package workers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/google/uuid"
	"github.com/sinkerd/vin-vehicle/config"
	"github.com/sinkerd/vin-vehicle/internal/dto"
	"github.com/sinkerd/vin-vehicle/internal/services"
	"github.com/sinkerd/vin-vehicle/pkg/cache"
	"github.com/sinkerd/vin-vehicle/pkg/httpclient"
	"github.com/sinkerd/vin-vehicle/pkg/queue"
)

type VINWorker struct {
	discovery *services.DiscoveryService
	synthesis *services.SynthesisService
	cache     *cache.Client
	cfg       *config.Config
}

func NewVINWorker(cache *cache.Client, cfg *config.Config) *VINWorker {
	hc := httpclient.New(cfg.Source.TimeoutMS, cfg.Source.MaxRetries)
	return &VINWorker{
		discovery: services.NewDiscoveryService(hc),
		synthesis: services.NewSynthesisService(),
		cache:     cache,
		cfg:       cfg,
	}
}

func (w *VINWorker) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var payload queue.VINLookupPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	// Mark job as processing
	w.updateJobStatus(ctx, payload.JobID, payload.VIN, "processing", nil, "")

	// Run discovery
	discovery := w.discovery.Discover(ctx, payload.VIN, w.cfg.Source.GlobalTimeoutMS)

	// AI synthesis
	result, err := w.synthesis.Synthesize(ctx, payload.VIN, discovery.Results)
	if err != nil {
		w.updateJobStatus(ctx, payload.JobID, payload.VIN, "error", nil, err.Error())
		return err
	}

	// Populate metadata
	result.ResultID = "res_" + uuid.New().String()[:8]
	result.VIN = payload.VIN
	result.Metadata.SourcesQueried = discovery.QueriedNames
	result.Metadata.SourcesSuccessful = discovery.SuccessNames
	result.Metadata.LookupDurationMS = discovery.DurationMS
	result.Metadata.QueriedAt = time.Now()

	// Cache result for 24h
	_ = w.cache.SetVINResult(ctx, payload.VIN, result)

	// Update job state to complete
	w.updateJobStatus(ctx, payload.JobID, payload.VIN, "complete", result, "")
	return nil
}

func (w *VINWorker) updateJobStatus(ctx context.Context, jobID, vin, status string, result *dto.VINResult, errMsg string) {
	state := dto.JobState{
		JobID:     jobID,
		Status:    status,
		VIN:       vin,
		Result:    result,
		UpdatedAt: time.Now(),
	}
	if errMsg != "" {
		state.Error = errMsg
	}
	_ = w.cache.SetJob(ctx, jobID, state)
}
