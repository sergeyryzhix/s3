package main

import (
	"context"
	"log"
	"os"

	"go.uber.org/zap"

	"github.com/sergeyryzhix/s3/internal/config"
	"github.com/sergeyryzhix/s3/internal/logger"
	minioclient "github.com/sergeyryzhix/s3/internal/minio"
	"github.com/sergeyryzhix/s3/internal/service"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	zapLog, err := logger.New(cfg.LogLevel)
	if err != nil {
		log.Fatalf("logger: %v", err)
	}
	defer zapLog.Sync()

	client, err := minioclient.NewClient(cfg, zapLog)
	if err != nil {
		zapLog.Fatal("minio client", zap.Error(err))
	}
	defer client.Close()

	if err := client.EnsureBucket(ctx); err != nil {
		zapLog.Fatal("ensure bucket", zap.Error(err))
	}

	uploadService := service.NewUploadService(client, zapLog)

	if err := uploadService.UploadDirectory(ctx, cfg.ImagesDir); err != nil {
		zapLog.Fatal("upload directory", zap.Error(err))
	}

	zapLog.Info("upload completed", zap.String("dir", cfg.ImagesDir))
	os.Exit(0)
}
