package objectstore

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"

	"ogs/internal/storage"

	"github.com/minio/minio-go/v7"
)

const streamPartSize = 16 << 20

var (
	_ storage.Store       = (*Bucket)(nil)
	_ storage.PublicStore = (*PublicBucket)(nil)
)

type Bucket struct {
	client *minio.Client
	name   string
}

type PublicBucket struct {
	*Bucket
	baseURL string
}

func NewPrivateBucket(client *minio.Client, cfg Config) *Bucket {
	return &Bucket{client: client, name: cfg.PrivateBucket}
}

func NewPublicBucket(client *minio.Client, cfg Config) *PublicBucket {
	return &PublicBucket{
		Bucket:  &Bucket{client: client, name: cfg.PublicBucket},
		baseURL: strings.TrimRight(cfg.PublicURL, "/") + "/" + url.PathEscape(cfg.PublicBucket),
	}
}

func (b *Bucket) Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	opts := minio.PutObjectOptions{ContentType: contentType}
	if size < 0 {
		opts.PartSize = streamPartSize
	}
	_, err := b.client.PutObject(ctx, b.name, key, body, size, opts)
	if err != nil {
		return fmt.Errorf("upload %q to bucket %q: %w", key, b.name, err)
	}
	return nil
}

func (b *Bucket) Open(ctx context.Context, key string) (io.ReadSeekCloser, error) {
	obj, err := b.client.GetObject(ctx, b.name, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("open %q in bucket %q: %w", key, b.name, err)
	}
	if _, err := obj.Stat(); err != nil {
		obj.Close()
		if minio.ToErrorResponse(err).Code == minio.NoSuchKey {
			return nil, storage.ErrObjectNotFound
		}
		return nil, fmt.Errorf("open %q in bucket %q: %w", key, b.name, err)
	}
	return obj, nil
}

func (b *Bucket) Delete(ctx context.Context, key string) error {
	if err := b.client.RemoveObject(ctx, b.name, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("delete %q from bucket %q: %w", key, b.name, err)
	}
	return nil
}

func (b *PublicBucket) URL(key string) string {
	parts := strings.Split(key, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return b.baseURL + "/" + strings.Join(parts, "/")
}
