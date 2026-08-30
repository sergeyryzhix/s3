package minio

import (
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"

	"github.com/sergeyryzhix/s3/internal/config"
)

type Client struct {
	client *minio.Client
	cfg    *config.Config
	logger *zap.Logger
}

func NewClient(cfg *config.Config, logger *zap.Logger) (*Client, error) {
	minioClient, err := minio.New(cfg.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
		Secure: cfg.MinioSSL,
		Region: cfg.MinioRegion,
	})
	if err != nil {
		return nil, fmt.Errorf("create minio client: %w", err)
	}

	logger.Info("MinIO client created", zap.String("endpoint", cfg.MinioEndpoint))

	return &Client{
		client: minioClient,
		cfg:    cfg,
		logger: logger,
	}, nil
}

func (c *Client) EnsureBucket(ctx context.Context) error {
	exists, err := c.client.BucketExists(ctx, c.cfg.MinioBucket)
	if err != nil {
		return fmt.Errorf("check bucket: %w", err)
	}

	if exists {
		c.logger.Info("bucket already exists", zap.String("bucket", c.cfg.MinioBucket))
		return nil
	}

	if err := c.client.MakeBucket(ctx, c.cfg.MinioBucket, minio.MakeBucketOptions{
		Region: c.cfg.MinioRegion,
	}); err != nil {
		return fmt.Errorf("create bucket: %w", err)
	}

	c.logger.Info("bucket created", zap.String("bucket", c.cfg.MinioBucket))
	return nil
}

func (c *Client) Close() error {
	c.logger.Info("MinIO client closed")
	return nil
}
