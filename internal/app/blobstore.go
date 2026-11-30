package app

import (
	"fmt"
	"path/filepath"

	"github.com/0funct0ry/clawhammer/internal/blob"
	"github.com/0funct0ry/clawhammer/internal/blob/s3"
	"github.com/0funct0ry/clawhammer/internal/config"
)

// NewBlobStore builds the blob store selected by storage.kind. Switching kind after data exists
// is unsupported: existing blobs stay in the old store (M14 ELABORATION §4).
func NewBlobStore(cfg *config.Config) (blob.Store, error) {
	if cfg.Storage.Kind != "s3" {
		return blob.NewLocal(filepath.Join(cfg.Server.DataDir, "blobs")), nil
	}
	s := cfg.Storage.S3
	st, err := s3.New(s3.Config{Endpoint: s.Endpoint, Bucket: s.Bucket, Region: s.Region, AccessKey: s.AccessKey, SecretKey: s.SecretKey, Prefix: s.Prefix, PathStyle: s.PathStyle})
	if err != nil {
		return nil, fmt.Errorf("storage.s3: %w", err)
	}
	return st, nil
}
