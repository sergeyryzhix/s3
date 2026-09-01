package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"github.com/sergeyryzhix/s3/internal/config"
	"github.com/sergeyryzhix/s3/internal/logger"
	minioclient "github.com/sergeyryzhix/s3/internal/minio"
	"github.com/sergeyryzhix/s3/internal/service"
)

func main() {
	os.Exit(run())
}

func run() int {
	log, err := logger.New("info")
	if err != nil {
		return 1
	}
	defer log.Sync()

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", zap.Error(err))
		return 1
	}

	log, err = logger.New(cfg.LogLevel)
	if err != nil {
		return 1
	}

	client, err := minioclient.NewClient(cfg, log)
	if err != nil {
		log.Error("minio client", zap.Error(err))
		return 1
	}
	defer client.Close()

	ctx := context.Background()

	if err := client.EnsureBucket(ctx); err != nil {
		log.Error("ensure bucket", zap.Error(err))
		return 1
	}

	uploadService := service.NewUploadService(client, log)
	if err := uploadService.UploadDirectory(ctx, cfg.ImagesDir); err != nil {
		log.Error("upload directory", zap.Error(err))
		return 1
	}

	log.Info("upload completed", zap.String("dir", cfg.ImagesDir))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down...")
	return 0
}
