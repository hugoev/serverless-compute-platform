// =============================================================================
// Serverless Compute Platform (SCP) - MinIO Storage Client
// =============================================================================
package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/rs/zerolog/log"
	"github.com/scp/backend/internal/config"
)

// MinIOClient wraps the MinIO SDK for function code storage
type MinIOClient struct {
	client *minio.Client
	bucket string
}

// NewMinIOClient creates a new MinIO client
func NewMinIOClient(ctx context.Context, cfg *config.MinIOConfig) (*MinIOClient, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	// Ensure bucket exists
	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		err = client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
		log.Info().Str("bucket", cfg.Bucket).Msg("Created MinIO bucket")
	}

	return &MinIOClient{
		client: client,
		bucket: cfg.Bucket,
	}, nil
}

// UploadCode uploads function code to MinIO
func (m *MinIOClient) UploadCode(ctx context.Context, functionID string, version int, codeZip []byte) (string, error) {
	objectName := fmt.Sprintf("functions/%s/v%d/code.zip", functionID, version)

	reader := bytes.NewReader(codeZip)

	info, err := m.client.PutObject(ctx, m.bucket, objectName, reader, int64(len(codeZip)), minio.PutObjectOptions{
		ContentType: "application/zip",
		UserMetadata: map[string]string{
			"function-id": functionID,
			"version":     fmt.Sprintf("%d", version),
			"uploaded-at": time.Now().UTC().Format(time.RFC3339),
		},
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload code: %w", err)
	}

	log.Info().
		Str("function_id", functionID).
		Int("version", version).
		Int64("size", info.Size).
		Str("path", objectName).
		Msg("Uploaded function code")

	return objectName, nil
}

// DownloadCode downloads function code from MinIO
func (m *MinIOClient) DownloadCode(ctx context.Context, path string) ([]byte, error) {
	object, err := m.client.GetObject(ctx, m.bucket, path, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get object: %w", err)
	}
	defer object.Close()

	data, err := io.ReadAll(object)
	if err != nil {
		return nil, fmt.Errorf("failed to read object data: %w", err)
	}

	log.Debug().
		Str("path", path).
		Int("size", len(data)).
		Msg("Downloaded function code")

	return data, nil
}

// DeleteCode deletes function code from MinIO
func (m *MinIOClient) DeleteCode(ctx context.Context, functionID string) error {
	prefix := fmt.Sprintf("functions/%s/", functionID)

	objectsCh := m.client.ListObjects(ctx, m.bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	})

	for object := range objectsCh {
		if object.Err != nil {
			return fmt.Errorf("error listing objects: %w", object.Err)
		}

		err := m.client.RemoveObject(ctx, m.bucket, object.Key, minio.RemoveObjectOptions{})
		if err != nil {
			return fmt.Errorf("failed to delete object %s: %w", object.Key, err)
		}

		log.Debug().Str("object", object.Key).Msg("Deleted object")
	}

	log.Info().Str("function_id", functionID).Msg("Deleted all function code versions")
	return nil
}

// GetCodeURL returns a presigned URL for downloading code
func (m *MinIOClient) GetCodeURL(ctx context.Context, path string, expiry time.Duration) (string, error) {
	url, err := m.client.PresignedGetObject(ctx, m.bucket, path, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}
	return url.String(), nil
}

// ListVersions lists all versions of a function's code
func (m *MinIOClient) ListVersions(ctx context.Context, functionID string) ([]string, error) {
	prefix := fmt.Sprintf("functions/%s/", functionID)

	var versions []string
	objectsCh := m.client.ListObjects(ctx, m.bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	})

	for object := range objectsCh {
		if object.Err != nil {
			return nil, fmt.Errorf("error listing objects: %w", object.Err)
		}
		versions = append(versions, object.Key)
	}

	return versions, nil
}

// HealthCheck verifies MinIO connectivity
func (m *MinIOClient) HealthCheck(ctx context.Context) error {
	_, err := m.client.BucketExists(ctx, m.bucket)
	return err
}
