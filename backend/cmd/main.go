package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/sinkerd/vin-vehicle/config"
	"github.com/sinkerd/vin-vehicle/internal/handlers"
	"github.com/sinkerd/vin-vehicle/internal/middleware"
	"github.com/sinkerd/vin-vehicle/internal/services"
	"github.com/sinkerd/vin-vehicle/internal/workers"
	"github.com/sinkerd/vin-vehicle/pkg/cache"
	"github.com/sinkerd/vin-vehicle/pkg/queue"
)

func main() {
	cfg := config.Load()

	cacheClient, err := cache.New(cfg.Redis, cfg.Cache)
	if err != nil {
		log.Fatalf("redis connect failed: %v", err)
	}
	log.Println("Redis connected")

	if cfg.WorkerMode {
		runWorker(cfg, cacheClient)
		return
	}
	runServer(cfg, cacheClient)
}

func runServer(cfg *config.Config, cacheClient *cache.Client) {
	gin.SetMode(cfg.Server.GinMode)

	qc := queue.NewClient(cfg.Redis.Addr, cfg.Redis.Password)
	vinSvc := services.NewVINService(cacheClient, qc, cfg)
	vinHandler := handlers.NewVINHandler(vinSvc)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(middleware.CORS())

	r.GET("/health", handlers.Health)

	v1 := r.Group("/api/v1")
	{
		vin := v1.Group("/vin")
		vin.POST("/lookup", vinHandler.Lookup)
		vin.GET("/jobs/:job_id", vinHandler.GetJob)
	}

	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: r,
	}

	go func() {
		log.Printf("API server starting on :%s", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func runWorker(cfg *config.Config, cacheClient *cache.Client) {
	srv := queue.NewServer(cfg.Redis.Addr, cfg.Redis.Password, 5)
	worker := workers.NewVINWorker(cacheClient, cfg)

	mux := asynq.NewServeMux()
	mux.HandleFunc(queue.TaskVINLookup, worker.ProcessTask)

	log.Println("Worker starting...")
	if err := srv.Run(mux); err != nil {
		log.Fatalf("worker error: %v", err)
	}
}
