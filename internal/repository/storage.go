package repository

import (
	"context"
	"io"
)

type Storage interface {
	EnsureBucket(ctx context.Context) error
	UploadFile(ctx context.Context, objectName string, reader io.Reader, size int64, contentType string) error
	DownloadFile(ctx context.Context, objectName string) (io.ReadCloser, error)
	ListFiles(ctx context.Context, prefix string) ([]string, error)
	CopyFile(ctx context.Context, srcObject, dstObject string) error
	DeleteFile(ctx context.Context, objectName string) error
	Close() error
}
