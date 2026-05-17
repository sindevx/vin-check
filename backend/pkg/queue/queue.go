package queue

import (
	"encoding/json"

	"github.com/hibiken/asynq"
)

const TaskVINLookup = "vin:lookup"

type VINLookupPayload struct {
	VIN        string            `json:"vin"`
	JobID      string            `json:"job_id"`
	MarketHint string            `json:"market_hint"`
	Options    map[string]any    `json:"options"`
}

func NewVINLookupTask(p VINLookupPayload) (*asynq.Task, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TaskVINLookup, b), nil
}

type QueueClient struct {
	Client *asynq.Client
}

func NewClient(redisAddr, redisPassword string) *QueueClient {
	return &QueueClient{
		Client: asynq.NewClient(asynq.RedisClientOpt{
			Addr:     redisAddr,
			Password: redisPassword,
		}),
	}
}

func NewServer(redisAddr, redisPassword string, concurrency int) *asynq.Server {
	return asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr, Password: redisPassword},
		asynq.Config{Concurrency: concurrency, Queues: map[string]int{"default": 1}},
	)
}
