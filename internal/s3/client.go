package s3

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"telegram-file-proxy/pkg/logger"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"go.uber.org/zap"
)

// Client wraps S3 operations
type Client struct {
	s3Client        *s3.Client
	bucket          string
	region          string
	presignClient   *s3.PresignClient
	signedURLExpiry time.Duration
}

// Config holds S3 configuration
type Config struct {
	Bucket          string
	Region          string
	AccessKey       string
	SecretKey       string
	Endpoint        string
	SignedURLExpiry time.Duration
}

// New creates a new S3 client
func New(ctx context.Context, cfg *Config) (*Client, error) {
	var awsCfg aws.Config
	var err error

	if cfg.Endpoint != "" {
		// Use custom endpoint (e.g., MinIO, LocalStack)
		customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
			return aws.Endpoint{
				URL: cfg.Endpoint,
			}, nil
		})

		awsCfg, err = config.LoadDefaultConfig(ctx,
			config.WithEndpointResolverWithOptions(customResolver),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
				cfg.AccessKey,
				cfg.SecretKey,
				"",
			)),
			config.WithRegion(cfg.Region),
		)
	} else {
		// Use AWS S3
		awsCfg, err = config.LoadDefaultConfig(ctx,
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
				cfg.AccessKey,
				cfg.SecretKey,
				"",
			)),
			config.WithRegion(cfg.Region),
		)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to load aws config: %w", err)
	}

	s3Client := s3.NewFromConfig(awsCfg)
	presignClient := s3.NewPresignClient(s3Client)

	client := &Client{
		s3Client:        s3Client,
		bucket:          cfg.Bucket,
		region:          cfg.Region,
		presignClient:   presignClient,
		signedURLExpiry: cfg.SignedURLExpiry,
	}

	// Verify bucket exists
	if err := client.verifyBucket(ctx); err != nil {
		return nil, fmt.Errorf("failed to verify bucket: %w", err)
	}

	logger.Info("S3 client initialized", zap.String("bucket", cfg.Bucket), zap.String("region", cfg.Region))

	return client, nil
}

// verifyBucket checks if the bucket exists and is accessible
func (c *Client) verifyBucket(ctx context.Context) error {
	_, err := c.s3Client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(c.bucket),
	})

	if err != nil {
		return fmt.Errorf("bucket verification failed: %w", err)
	}

	return nil
}

// UploadFile uploads a file to S3
func (c *Client) UploadFile(ctx context.Context, localPath, s3Key string) (string, error) {
	file, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	// Get file info for metadata
	fileInfo, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to stat file: %w", err)
	}

	// Upload to S3
	_, err = c.s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(s3Key),
		Body:   file,
		Metadata: map[string]string{
			"uploaded-at": time.Now().Format(time.RFC3339),
		},
	})

	if err != nil {
		return "", fmt.Errorf("failed to upload file to S3: %w", err)
	}

	logger.Info("File uploaded to S3",
		zap.String("bucket", c.bucket),
		zap.String("key", s3Key),
		zap.Int64("size", fileInfo.Size()),
	)

	return s3Key, nil
}

// GenerateSignedURL generates a signed URL for downloading a file
func (c *Client) GenerateSignedURL(ctx context.Context, s3Key string) (string, error) {
	getObjectInput := &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(s3Key),
	}

	presignRequest, err := c.presignClient.PresignGetObject(ctx, getObjectInput,
		func(opts *s3.PresignOptions) {
			opts.Expires = c.signedURLExpiry
		},
	)

	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	logger.Info("Signed URL generated",
		zap.String("key", s3Key),
		zap.Duration("expires", c.signedURLExpiry),
	)

	return presignRequest.URL, nil
}

// DeleteFile deletes a file from S3
func (c *Client) DeleteFile(ctx context.Context, s3Key string) error {
	_, err := c.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(s3Key),
	})

	if err != nil {
		return fmt.Errorf("failed to delete file from S3: %w", err)
	}

	logger.Info("File deleted from S3",
		zap.String("bucket", c.bucket),
		zap.String("key", s3Key),
	)

	return nil
}

// ListFiles lists all objects with a given prefix
func (c *Client) ListFiles(ctx context.Context, prefix string) ([]string, error) {
	var files []string

	paginator := s3.NewListObjectsV2Paginator(c.s3Client, &s3.ListObjectsV2Input{
		Bucket: aws.String(c.bucket),
		Prefix: aws.String(prefix),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list files: %w", err)
		}

		for _, obj := range page.Contents {
			files = append(files, *obj.Key)
		}
	}

	return files, nil
}

// GetFileMetadata gets metadata about a file
func (c *Client) GetFileMetadata(ctx context.Context, s3Key string) (*s3.HeadObjectOutput, error) {
	output, err := c.s3Client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(s3Key),
	})

	if err != nil {
		return nil, fmt.Errorf("failed to get metadata: %w", err)
	}

	return output, nil
}

// GetBucket returns the bucket name
func (c *Client) GetBucket() string {
	return c.bucket
}

// DeleteFilesByPrefix deletes all files with a given prefix
func (c *Client) DeleteFilesByPrefix(ctx context.Context, prefix string) (int, error) {
	files, err := c.ListFiles(ctx, prefix)
	if err != nil {
		return 0, err
	}

	if len(files) == 0 {
		return 0, nil
	}

	// Delete using batch delete
	deleteObjects := make([]types.ObjectIdentifier, len(files))
	for i, file := range files {
		deleteObjects[i] = types.ObjectIdentifier{
			Key: aws.String(file),
		}
	}

	_, err = c.s3Client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
		Bucket: aws.String(c.bucket),
		Delete: &types.Delete{
			Objects: deleteObjects,
		},
	})

	if err != nil {
		return 0, fmt.Errorf("failed to delete files: %w", err)
	}

	logger.Info("Files deleted by prefix",
		zap.String("prefix", prefix),
		zap.Int("count", len(files)),
	)

	return len(files), nil
}

// DownloadFile downloads a file from S3
func (c *Client) DownloadFile(ctx context.Context, s3Key, localPath string) error {
	result, err := c.s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(s3Key),
	})

	if err != nil {
		return fmt.Errorf("failed to get file from S3: %w", err)
	}
	defer result.Body.Close()

	file, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	_, err = io.Copy(file, result.Body)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	logger.Info("File downloaded from S3",
		zap.String("key", s3Key),
		zap.String("local_path", localPath),
	)

	return nil
}
