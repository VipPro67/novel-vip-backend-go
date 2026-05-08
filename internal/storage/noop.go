package storage

import (
	"fmt"
	"io"
)

// NoopProvider is a no-op storage backend used when no provider is configured.
type NoopProvider struct{}

func NewNoopProvider() *NoopProvider { return &NoopProvider{} }

func (n *NoopProvider) Upload(data []byte, fileName, contentType, folder string) (string, string, error) {
	return "", "", fmt.Errorf("no storage provider configured")
}

func (n *NoopProvider) UploadWithKey(data []byte, key, fileName, contentType string) (string, error) {
	return "", fmt.Errorf("no storage provider configured")
}

func (n *NoopProvider) Delete(key string) error {
	return nil
}

func (n *NoopProvider) Download(key string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("no storage provider configured")
}

func (n *NoopProvider) GetSignedURL(key string, expireSeconds int) (string, error) {
	return "", fmt.Errorf("no storage provider configured")
}
