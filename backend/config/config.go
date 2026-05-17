package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Server     ServerConfig
	Redis      RedisConfig
	Claude     ClaudeConfig
	RateLimit  RateLimitConfig
	Cache      CacheConfig
	Source     SourceConfig
	WorkerMode bool
}

type ServerConfig struct {
	Port    string
	GinMode string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type ClaudeConfig struct {
	APIKey  string
	Model   string
	BaseURL string
}

type RateLimitConfig struct {
	Anonymous int
	Free      int
	Paid      int
	Dealer    int
}

type CacheConfig struct {
	ResultTTL      int // seconds
	MarketPriceTTL int
	JobTTL         int
}

type SourceConfig struct {
	TimeoutMS       int
	GlobalTimeoutMS int
	MaxRetries      int
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		Server: ServerConfig{
			Port:    getEnv("SERVER_PORT", "8090"),
			GinMode: getEnv("GIN_MODE", "debug"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		Claude: ClaudeConfig{
			APIKey:  getEnv("ANTHROPIC_API_KEY", ""),
			Model:   getEnv("ANTHROPIC_MODEL", "claude-sonnet-4-6"),
			BaseURL: getEnv("ANTHROPIC_BASE_URL", "https://api.anthropic.com"),
		},
		RateLimit: RateLimitConfig{
			Anonymous: getEnvInt("RATE_LIMIT_ANONYMOUS", 10),
			Free:      getEnvInt("RATE_LIMIT_FREE", 30),
			Paid:      getEnvInt("RATE_LIMIT_PAID", 120),
			Dealer:    getEnvInt("RATE_LIMIT_DEALER", 600),
		},
		Cache: CacheConfig{
			ResultTTL:      getEnvInt("CACHE_TTL_RESULT", 86400),
			MarketPriceTTL: getEnvInt("CACHE_TTL_MARKET_PRICE", 3600),
			JobTTL:         getEnvInt("CACHE_TTL_JOB", 3600),
		},
		Source: SourceConfig{
			TimeoutMS:       getEnvInt("SOURCE_TIMEOUT_MS", 8000),
			GlobalTimeoutMS: getEnvInt("GLOBAL_TIMEOUT_MS", 30000),
			MaxRetries:      getEnvInt("SOURCE_MAX_RETRIES", 3),
		},
		WorkerMode: getEnv("WORKER_MODE", "false") == "true",
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
