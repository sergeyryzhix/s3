package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"github.com/sergeyryzhix/s3/internal/config"
	"github.com/sergeyryzhix/s3/internal/handler"
	"github.com/sergeyryzhix/s3/internal/logger"
	"github.com/sergeyryzhix/s3/pkg/server"
)

func Run(ctx context.Context) error {
	runCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("загрузка конфига: %w", err)
	}

	log, err := logger.New(cfg.LogLevel)
	if err != nil {
		return fmt.Errorf("инициализация логгера: %w", err)
	}
	defer log.Sync()

	h := handler.New()
	r := handler.NewRouter(h)
	srv := server.New(r, cfg.HTTPPort, log)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Start()
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Error("критическая ошибка в работе сервера", zap.Error(err))
			return fmt.Errorf("работа сервера: %w", err)
		}
		return nil
	case <-runCtx.Done():
		log.Info("получен сигнал остановки, начинаем graceful shutdown")
	}

	shutdownCtx, cancel := context.WithTimeout(ctx, cfg.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("остановка сервера: %w", err)
	}

	return nil
}
