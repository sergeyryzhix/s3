package minio

import (
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
	"go.uber.org/zap"
)

func (c *Client) CopyFile(ctx context.Context, srcObject, dstObject string) error {
	src := minio.CopySrcOptions{
		Bucket: c.cfg.MinioBucket,
		Object: srcObject,
	}
	dst := minio.CopyDestOptions{
		Bucket: c.cfg.MinioBucket,
		Object: dstObject,
	}

	info, err := c.client.CopyObject(ctx, dst, src)
	if err != nil {
		return fmt.Errorf("copy %q -> %q: %w", srcObject, dstObject, err)
	}

	c.logger.Info(
		"object copied",
		zap.String("from", srcObject),
		zap.String("to", dstObject),
		zap.Int64("size", info.Size),
	)
	return nil
}
