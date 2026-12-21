package s3

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/filmony/filmony/backend-go/internal/platform/config"
)

// ObjectResult is the payload returned from GetObject.
type ObjectResult struct {
	Body        []byte
	ContentType string
}

// Getter fetches objects from RustFS / S3-compatible storage.
type Getter interface {
	GetObject(ctx context.Context, key string) (ObjectResult, error)
}

// ReactionClient loads reaction media using ReactionMedia settings.
type ReactionClient struct {
	endpointURL string
	bucket      string
	accessKey   string
	secretKey   string
	minio       *minio.Client
}

// Bucket returns the configured object bucket name.
func (c *ReactionClient) Bucket() string {
	if c == nil {
		return ""
	}
	return c.bucket
}

// Minio returns the underlying minio client when SigV4 credentials are configured.
func (c *ReactionClient) Minio() *minio.Client {
	if c == nil {
		return nil
	}
	return c.minio
}

// ObjectExists reports whether an object key is present in the bucket.
func (c *ReactionClient) ObjectExists(ctx context.Context, key string) (bool, error) {
	if c == nil || c.minio == nil {
		return false, ErrNotConfigured
	}
	key = strings.TrimLeft(strings.TrimSpace(key), "/")
	_, err := c.minio.StatObject(ctx, c.bucket, key, minio.StatObjectOptions{})
	if err == nil {
		return true, nil
	}
	resp := minio.ToErrorResponse(err)
	if resp.Code == "NoSuchKey" || resp.StatusCode == http.StatusNotFound {
		return false, nil
	}
	return false, err
}

// EnsureBucket creates the bucket when missing.
func (c *ReactionClient) EnsureBucket(ctx context.Context) error {
	if c == nil || c.minio == nil {
		return ErrNotConfigured
	}
	exists, err := c.minio.BucketExists(ctx, c.bucket)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	return c.minio.MakeBucket(ctx, c.bucket, minio.MakeBucketOptions{Region: "us-east-1"})
}

// NewReactionClientFromConfig returns nil when internal base URL is empty.
func NewReactionClientFromConfig(cfg config.ReactionMedia) (*ReactionClient, error) {
	internal := strings.TrimRight(strings.TrimSpace(cfg.RustfsInternalBaseURL), "/")
	if internal == "" {
		return nil, nil
	}
	bucket := strings.TrimSpace(cfg.RustfsBucket)
	if bucket == "" {
		bucket = "filmony-reactions"
	}
	access := strings.TrimSpace(cfg.RustfsAccessKey)
	secret := strings.TrimSpace(cfg.RustfsSecretKey)

	c := &ReactionClient{
		endpointURL: internal,
		bucket:      bucket,
		accessKey:   access,
		secretKey:   secret,
	}
	if access != "" && secret != "" {
		cl, err := minio.New(internal, &minio.Options{
			Creds:  credentials.NewStaticV4(access, secret, ""),
			Secure: strings.HasPrefix(strings.ToLower(internal), "https"),
			Region: "us-east-1",
		})
		if err != nil {
			return nil, err
		}
		c.minio = cl
	}
	return c, nil
}

// GetObject uses SigV4 when credentials are set; otherwise anonymous HTTP GET to endpoint/bucket/key.
func (c *ReactionClient) GetObject(ctx context.Context, key string) (ObjectResult, error) {
	if c == nil {
		return ObjectResult{}, ErrNotConfigured
	}
	safeKey := strings.TrimLeft(strings.TrimSpace(key), "/")
	if c.minio != nil {
		return c.getSigned(ctx, safeKey)
	}
	return c.getHTTP(ctx, safeKey)
}

func (c *ReactionClient) getSigned(ctx context.Context, key string) (ObjectResult, error) {
	obj, err := c.minio.GetObject(ctx, c.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		resp := minio.ToErrorResponse(err)
		if resp.Code == "NoSuchKey" || resp.StatusCode == http.StatusNotFound {
			return ObjectResult{}, ErrNotFound
		}
		return ObjectResult{}, ErrUnreachable
	}
	defer obj.Close()
	info, err := obj.Stat()
	if err != nil {
		resp := minio.ToErrorResponse(err)
		if resp.Code == "NoSuchKey" || resp.StatusCode == http.StatusNotFound {
			return ObjectResult{}, ErrNotFound
		}
		return ObjectResult{}, ErrUnreachable
	}
	body, err := io.ReadAll(obj)
	if err != nil {
		return ObjectResult{}, ErrUnreachable
	}
	ct := strings.TrimSpace(info.ContentType)
	if ct == "" {
		ct = "application/octet-stream"
	}
	return ObjectResult{Body: body, ContentType: ct}, nil
}

func (c *ReactionClient) getHTTP(ctx context.Context, key string) (ObjectResult, error) {
	url := c.endpointURL + "/" + c.bucket + "/" + key
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return ObjectResult{}, ErrUnreachable
	}
	client := &http.Client{Timeout: 18 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return ObjectResult{}, ErrUnreachable
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return ObjectResult{}, ErrNotFound
		}
		return ObjectResult{}, ErrNotFound
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return ObjectResult{}, ErrUnreachable
	}
	ct := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if ct == "" {
		ct = "application/octet-stream"
	}
	return ObjectResult{Body: body, ContentType: ct}, nil
}

// StaticGetter is a test double implementing Getter.
type StaticGetter struct {
	Fn func(ctx context.Context, key string) (ObjectResult, error)
}

func (s StaticGetter) GetObject(ctx context.Context, key string) (ObjectResult, error) {
	if s.Fn == nil {
		return ObjectResult{}, errors.New("no fn")
	}
	return s.Fn(ctx, key)
}
