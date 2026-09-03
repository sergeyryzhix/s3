package service

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"go.uber.org/zap"

	"github.com/sergeyryzhix/s3/internal/imageutil"
	"github.com/sergeyryzhix/s3/internal/repository"
)

const uploadPrefix = "uploads"

type UploadService struct {
	storage repository.Storage
	logger  *zap.Logger
}

func NewUploadService(storage repository.Storage, logger *zap.Logger) *UploadService {
	return &UploadService{
		storage: storage,
		logger:  logger,
	}
}

func (s *UploadService) UploadDirectory(ctx context.Context, dirPath string) error {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("read dir %s: %w", dirPath, err)
	}

	uploaded := 0
	for _, entry := range entries {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if entry.IsDir() || !imageutil.IsImage(entry.Name()) {
			continue
		}

		path := filepath.Join(dirPath, entry.Name())
		if err := s.UploadFile(ctx, path, entry.Name()); err != nil {
			s.logger.Error("upload failed", zap.String("file", entry.Name()), zap.Error(err))
			continue
		}
		uploaded++
	}

	s.logger.Info("directory upload finished", zap.Int("uploaded", uploaded))
	return nil
}

func (s *UploadService) UploadFile(ctx context.Context, filePath, fileName string) error {
	compressed, err := imageutil.CompressToJPEG(filePath)
	if err != nil {
		return err
	}

	objectName := imageutil.JPEGObjectName(uploadPrefix, fileName)
	reader := bytes.NewReader(compressed)

	if err := s.storage.UploadFile(ctx, objectName, reader, int64(len(compressed)), "image/jpeg"); err != nil {
		return err
	}

	s.logger.Info(
		"compressed and uploaded",
		zap.String("local", filePath),
		zap.String("object", objectName),
		zap.Int("bytes", len(compressed)),
	)
	return nil
}
