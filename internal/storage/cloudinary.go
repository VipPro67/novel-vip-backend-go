package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

// CloudinaryProvider implements Provider using Cloudinary.
type CloudinaryProvider struct {
	cld *cloudinary.Cloudinary
}

func NewCloudinaryProvider(cloudName, apiKey, apiSecret string) (*CloudinaryProvider, error) {
	cld, err := cloudinary.NewFromParams(cloudName, apiKey, apiSecret)
	if err != nil {
		return nil, fmt.Errorf("cloudinary init: %w", err)
	}
	return &CloudinaryProvider{cld: cld}, nil
}

func (c *CloudinaryProvider) Upload(data []byte, fileName, contentType, folder string) (string, string, error) {
	ctx := context.Background()
	resp, err := c.cld.Upload.Upload(ctx, bytes.NewReader(data), uploader.UploadParams{
		Folder:      folder,
		DisplayName: fileName,
	})
	if err != nil {
		return "", "", fmt.Errorf("cloudinary upload: %w", err)
	}
	return resp.SecureURL, resp.PublicID, nil
}

func (c *CloudinaryProvider) UploadWithKey(data []byte, key, fileName, contentType string) (string, error) {
	ctx := context.Background()
	resp, err := c.cld.Upload.Upload(ctx, bytes.NewReader(data), uploader.UploadParams{
		PublicID:    key,
		DisplayName: fileName,
	})
	if err != nil {
		return "", fmt.Errorf("cloudinary upload: %w", err)
	}
	return resp.SecureURL, nil
}

func (c *CloudinaryProvider) Delete(key string) error {
	ctx := context.Background()
	_, err := c.cld.Upload.Destroy(ctx, uploader.DestroyParams{PublicID: key})
	return err
}

func (c *CloudinaryProvider) Download(key string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("cloudinary: direct download not supported, use URL")
}
