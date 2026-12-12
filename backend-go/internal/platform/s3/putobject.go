package s3

import (
	"bytes"
	"context"
	"strings"

	"github.com/minio/minio-go/v7"
)

// PutObject stores bytes and returns a public URL.
func (c *ReactionClient) PutObject(ctx context.Context, key, contentType string, data []byte) (string, error) {
	if c == nil || c.minio == nil {
		return "", ErrNotConfigured
	}
	key = strings.TrimLeft(strings.TrimSpace(key), "/")
	if key == "" {
		return "", ErrNotConfigured
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	_, err := c.minio.PutObject(ctx, c.bucket, key, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", ErrUnreachable
	}
	return c.endpointURL + "/" + c.bucket + "/" + key, nil
}
