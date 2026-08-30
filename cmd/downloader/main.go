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

	transfer := service.NewTransferService(client, zapLog)

	// 1) скачать из uploads/ на диск — проверить, что фото целые
	if err := transfer.DownloadPrefix(ctx, cfg.UploadPrefix, cfg.DownloadDir); err != nil {
		zapLog.Fatal("download", zap.Error(err))
	}

	// 2) переложить в другую «папку» в S3: uploads/ -> processed/
	if err := transfer.MovePrefix(ctx, cfg.UploadPrefix, cfg.ProcessedPrefix); err != nil {
		zapLog.Fatal("move", zap.Error(err))
	}

	zapLog.Info(
		"step 5 done",
		zap.String("downloaded_to", cfg.DownloadDir),
		zap.String("moved_to", cfg.ProcessedPrefix),
	)
	os.Exit(0)
}
