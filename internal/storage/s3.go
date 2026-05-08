package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Provider struct {
	client    *s3.Client
	presigner *s3.PresignClient
	bucket    string
	region    string
	endpoint  string
}

func NewS3Provider(region, accessKey, secretKey, endpoint, bucket string) (*S3Provider, error) {
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion(region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load S3 config: %w", err)
	}

	if endpoint != "" {
		cfg.BaseEndpoint = aws.String(endpoint)
	}

	client := s3.NewFromConfig(cfg)
	presigner := s3.NewPresignClient(client)

	return &S3Provider{
		client:    client,
		presigner: presigner,
		bucket:    bucket,
		region:    region,
		endpoint:  endpoint,
	}, nil
}

func (s *S3Provider) Upload(data []byte, fileName, contentType, folder string) (string, string, error) {
	key := fmt.Sprintf("%s/%s", strings.Trim(folder, "/"), fileName)
	url, err := s.UploadWithKey(data, key, fileName, contentType)
	return url, key, err
}

func (s *S3Provider) UploadWithKey(data []byte, key, fileName, contentType string) (string, error) {
	_, err := s.client.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("s3 upload failed: %w", err)
	}

	// Generate a generic S3 URL (unsigned)
	fileURL := fmt.Sprintf("https://s3.%s.amazonaws.com/%s/%s", s.region, s.bucket, key)
	if s.endpoint != "" {
		fileURL = fmt.Sprintf("%s/%s/%s", s.endpoint, s.bucket, key)
	}

	return fileURL, nil
}

func (s *S3Provider) Delete(key string) error {
	_, err := s.client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	return err
}

func (s *S3Provider) Download(key string) (io.ReadCloser, error) {
	out, err := s.client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("s3 download failed: %w", err)
	}
	return out.Body, nil
}

func (s *S3Provider) GetSignedURL(key string, expireSeconds int) (string, error) {
	// If the passed key is already an S3 URL, we extract the key from it
	if strings.HasPrefix(key, "http") {
		parsedURL, err := url.Parse(key)
		if err == nil {
			// Extract path (e.g. /novelvip/novels/cau-ma/chapters/chap-2.json)
			path := parsedURL.Path
			// Remove leading slash and bucket name if it's a path-style URL
			parts := strings.SplitN(strings.TrimPrefix(path, "/"), "/", 2)
			if len(parts) == 2 && parts[0] == s.bucket {
				key = parts[1]
			} else {
				// Assume the rest of the path is the key
				key = strings.TrimPrefix(path, "/")
			}
		}
	}

	req, err := s.presigner.PresignGetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(time.Duration(expireSeconds)*time.Second))

	if err != nil {
		return "", fmt.Errorf("failed to presign S3 url: %w", err)
	}

	return req.URL, nil
}
