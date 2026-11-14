package objectstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/minio/minio-go/v7"
)

const checkTimeout = 10 * time.Second

func EnsureBuckets(ctx context.Context, client *minio.Client, cfg Config) (created []string, err error) {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	for _, name := range []string{cfg.PublicBucket, cfg.PrivateBucket} {
		exists, err := client.BucketExists(ctx, name)
		if err != nil {
			return created, fmt.Errorf("check bucket %q on MinIO at %s: %w", name, cfg.Endpoint, err)
		}
		if exists {
			continue
		}
		if err := client.MakeBucket(ctx, name, minio.MakeBucketOptions{}); err != nil {
			return created, fmt.Errorf("create bucket %q: %w", name, err)
		}
		created = append(created, name)
	}

	policy, err := publicReadPolicy(cfg.PublicBucket)
	if err != nil {
		return created, err
	}
	if err := client.SetBucketPolicy(ctx, cfg.PublicBucket, policy); err != nil {
		return created, fmt.Errorf("make bucket %q publicly readable: %w", cfg.PublicBucket, err)
	}
	return created, nil
}

func CheckBuckets(ctx context.Context, client *minio.Client, cfg Config) error {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	for _, name := range []string{cfg.PublicBucket, cfg.PrivateBucket} {
		exists, err := client.BucketExists(ctx, name)
		if err != nil {
			return fmt.Errorf("connect to MinIO at %s: %w", cfg.Endpoint, err)
		}
		if !exists {
			return fmt.Errorf("bucket %q does not exist on MinIO at %s (run go run ./cmd/migrate)", name, cfg.Endpoint)
		}
	}
	return nil
}

func publicReadPolicy(bucket string) (string, error) {
	type statement struct {
		Effect    string              `json:"Effect"`
		Principal map[string][]string `json:"Principal"`
		Action    []string            `json:"Action"`
		Resource  []string            `json:"Resource"`
	}
	policy := struct {
		Version   string      `json:"Version"`
		Statement []statement `json:"Statement"`
	}{
		Version: "2012-10-17",
		Statement: []statement{{
			Effect:    "Allow",
			Principal: map[string][]string{"AWS": {"*"}},
			Action:    []string{"s3:GetObject"},
			Resource:  []string{"arn:aws:s3:::" + bucket + "/*"},
		}},
	}
	b, err := json.Marshal(policy)
	if err != nil {
		return "", fmt.Errorf("build policy for bucket %q: %w", bucket, err)
	}
	return string(b), nil
}
