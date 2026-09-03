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
	transfer := service.NewTransferService(client, log)

	if err := transfer.DownloadPrefix(ctx, cfg.UploadPrefix, cfg.DownloadDir); err != nil {
		log.Fatal("download", zap.Error(err))
	}

	if err := transfer.MovePrefix(ctx, cfg.UploadPrefix, cfg.ProcessedPrefix); err != nil {
		log.Fatal("move", zap.Error(err))
	}

	log.Info(
		"download and move completed",
		zap.String("downloaded_to", cfg.DownloadDir),
		zap.String("moved_to", cfg.ProcessedPrefix),
	)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down...")
}
