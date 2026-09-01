package service

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"go.uber.org/zap"

	"github.com/sergeyryzhix/s3/internal/repository"
)

type TransferService struct {
	storage repository.Storage
	logger  *zap.Logger
}

func NewTransferService(storage repository.Storage, logger *zap.Logger) *TransferService {
	return &TransferService{
		storage: storage,
		logger:  logger,
	}
}

// В S3 нет папок: «перемещение» между prefix - CopyObject и удаление источника
func (s *TransferService) MovePrefix(ctx context.Context, srcPrefix, dstPrefix string) error {
	srcPrefix = strings.TrimSuffix(srcPrefix, "/") + "/"
	dstPrefix = strings.TrimSuffix(dstPrefix, "/") + "/"

	files, err := s.storage.ListFiles(ctx, srcPrefix)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		s.logger.Info("nothing to move", zap.String("prefix", srcPrefix))
		return nil
	}

	moved := 0
	for _, src := range files {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		relPath := strings.TrimPrefix(src, srcPrefix)
		dst := path.Join(dstPrefix, relPath)

		if err := s.storage.CopyFile(ctx, src, dst); err != nil {
			s.logger.Error("copy failed", zap.String("src", src), zap.Error(err))
			continue
		}
		if err := s.storage.DeleteFile(ctx, src); err != nil {
			s.logger.Error("delete source failed", zap.String("src", src), zap.Error(err))
			continue
		}
		moved++
	}

	s.logger.Info("move finished", zap.Int("moved", moved), zap.String("from", srcPrefix), zap.String("to", dstPrefix))
	return nil
}

func (s *TransferService) DownloadPrefix(ctx context.Context, prefix, destDir string) error {
	files, err := s.storage.ListFiles(ctx, prefix)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		s.logger.Info("nothing to download", zap.String("prefix", prefix))
		return nil
	}

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", destDir, err)
	}

	downloaded := 0
	for _, objectName := range files {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		destPath := filepath.Join(destDir, filepath.FromSlash(objectName))
		if err := s.downloadOne(ctx, objectName, destPath); err != nil {
			s.logger.Error("download failed", zap.String("object", objectName), zap.Error(err))
			continue
		}
		downloaded++
	}

	s.logger.Info("download finished", zap.Int("downloaded", downloaded), zap.String("dir", destDir))
	return nil
}

func (s *TransferService) downloadOne(ctx context.Context, objectName, destPath string) error {
	reader, err := s.storage.DownloadFile(ctx, objectName)
	if err != nil {
		return err
	}
	defer reader.Close()

	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}

	f, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	n, err := io.Copy(f, reader)
	if err != nil {
		return fmt.Errorf("write file: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("empty object %q", objectName)
	}

	s.logger.Info("file downloaded", zap.String("object", objectName), zap.String("path", destPath), zap.Int64("bytes", n))
	return nil
}
