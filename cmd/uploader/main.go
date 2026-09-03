package main

import (
	"context"
	stdLog "log"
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
	log, err := logger.New("info")
	if err != nil {
		stdLog.Fatalf("не удалось инициализировать стартовый логгер: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("config", zap.Error(err))
	}

	log, err = logger.New(cfg.LogLevel)
	if err != nil {
		log.Fatal("не удалось переинициализировать логгер с уровнем конфига", zap.Error(err))
	}

	client, err := minioclient.NewClient(cfg, log)
	if err != nil {
		log.Fatal("minio client", zap.Error(err))
	}
	defer client.Close()

	ctx := context.Background()

	if err := client.EnsureBucket(ctx); err != nil {
		log.Fatal("ensure bucket", zap.Error(err))
	}

	uploadService := service.NewUploadService(client, log)
	if err := uploadService.UploadDirectory(ctx, cfg.ImagesDir); err != nil {
		log.Fatal("upload directory", zap.Error(err))
	}

	log.Info("upload completed", zap.String("dir", cfg.ImagesDir))

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down...")
}
