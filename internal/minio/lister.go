package minio

import (
	"context"
	"fmt"
	"strings"

	"github.com/minio/minio-go/v7"
	"go.uber.org/zap"
)

func (c *Client) ListFiles(ctx context.Context, prefix string) ([]string, error) {
	var files []string

	for object := range c.client.ListObjects(ctx, c.cfg.MinioBucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	}) {
		if object.Err != nil {
			return nil, fmt.Errorf("list objects: %w", object.Err)
		}
		// Пропускаем псевдопапки - объекты с ключом, оканчивающимся на /
		if strings.HasSuffix(object.Key, "/") || object.Key == "" {
			continue
		}
		files = append(files, object.Key)
		c.logger.Info("found object", zap.String("object", object.Key), zap.Int64("size", object.Size))
	}

	return files, nil
}

func (c *Client) DeleteFile(ctx context.Context, objectName string) error {
	if err := c.client.RemoveObject(ctx, c.cfg.MinioBucket, objectName, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("delete object %q: %w", objectName, err)
	}
	c.logger.Info("object deleted", zap.String("object", objectName))
	return nil
}
