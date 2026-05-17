package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/sinkerd/vin-vehicle/config"
)

type Client struct {
	rdb *redis.Client
	cfg config.CacheConfig
}

func New(cfg config.RedisConfig, cacheCfg config.CacheConfig) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("redis connect: %w", err)
	}
	return &Client{rdb: rdb, cfg: cacheCfg}, nil
}

func (c *Client) GetVINResult(ctx context.Context, vin string) ([]byte, error) {
	val, err := c.rdb.Get(ctx, vinKey(vin)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	return val, err
}

func (c *Client) DeleteVINResult(ctx context.Context, vin string) error {
	return c.rdb.Del(ctx, vinKey(vin)).Err()
}

func (c *Client) SetVINResult(ctx context.Context, vin string, result interface{}) error {
	b, err := json.Marshal(result)
	if err != nil {
		return err
	}
	ttl := time.Duration(c.cfg.ResultTTL) * time.Second
	return c.rdb.Set(ctx, vinKey(vin), b, ttl).Err()
}

func (c *Client) GetJob(ctx context.Context, jobID string) ([]byte, error) {
	val, err := c.rdb.Get(ctx, jobKey(jobID)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	return val, err
}

func (c *Client) SetJob(ctx context.Context, jobID string, state interface{}) error {
	b, err := json.Marshal(state)
	if err != nil {
		return err
	}
	ttl := time.Duration(c.cfg.JobTTL) * time.Second
	return c.rdb.Set(ctx, jobKey(jobID), b, ttl).Err()
}

func (c *Client) RedisClient() *redis.Client {
	return c.rdb
}

func vinKey(vin string) string  { return "vin:" + vin }
func jobKey(id string) string   { return "job:" + id }
