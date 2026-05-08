package storage

import "io"

// Provider is the interface all storage backends implement.
type Provider interface {
	// Upload stores the file and returns its public URL and storage key.
	Upload(data []byte, fileName, contentType, folder string) (url, key string, err error)
	// UploadWithKey stores the file under a specific key/publicID.
	UploadWithKey(data []byte, key, fileName, contentType string) (url string, err error)
	// Delete removes a file by its storage key.
	Delete(key string) error
	// Download retrieves a file by its storage key.
	Download(key string) (io.ReadCloser, error)
	// GetSignedURL generates a short-lived URL for secure access.
	GetSignedURL(key string, expireSeconds int) (string, error)
}
