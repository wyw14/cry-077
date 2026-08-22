package platform

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/domain"
)

type LocalFileStore struct {
	root         string
	allowedTypes map[string]struct{}
}

func NewLocalFileStore(root string) (*LocalFileStore, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve file root: %w", err)
	}
	if err := os.MkdirAll(absolute, 0o750); err != nil {
		return nil, fmt.Errorf("create file root: %w", err)
	}
	return &LocalFileStore{root: absolute, allowedTypes: map[string]struct{}{
		"image/png": {}, "image/jpeg": {}, "image/webp": {}, "application/json": {},
		"text/csv": {}, "text/plain": {}, "application/pdf": {},
	}}, nil
}

func (s *LocalFileStore) Put(ctx context.Context, projectID domain.ID, name, mediaType string, reader io.Reader, maxBytes int64) (application.AttachmentMeta, error) {
	if err := ctx.Err(); err != nil {
		return application.AttachmentMeta{}, err
	}
	mediaType, _, _ = mime.ParseMediaType(mediaType)
	if _, ok := s.allowedTypes[mediaType]; !ok {
		return application.AttachmentMeta{}, domain.NewValidationError("MEDIA_TYPE_NOT_ALLOWED", "文件类型不允许", "media_type", mediaType)
	}
	if maxBytes <= 0 {
		maxBytes = 16 << 20
	}
	safeName := sanitizeFileName(name)
	if safeName == "" {
		return application.AttachmentMeta{}, domain.NewValidationError("FILE_NAME_INVALID", "文件名无效", "name", name)
	}
	projectDir := filepath.Join(s.root, projectID.String())
	if err := os.MkdirAll(projectDir, 0o750); err != nil {
		return application.AttachmentMeta{}, err
	}
	temporary, err := os.CreateTemp(projectDir, ".upload-*")
	if err != nil {
		return application.AttachmentMeta{}, err
	}
	temporaryName := temporary.Name()
	defer func() { _ = temporary.Close(); _ = os.Remove(temporaryName) }()
	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(temporary, hash), io.LimitReader(reader, maxBytes+1))
	if err != nil {
		return application.AttachmentMeta{}, fmt.Errorf("write local file: %w", err)
	}
	if written > maxBytes {
		return application.AttachmentMeta{}, domain.NewValidationError("FILE_TOO_LARGE", "文件超过大小限制", "file", fmt.Sprintf("maximum %d bytes", maxBytes))
	}
	if err := temporary.Sync(); err != nil {
		return application.AttachmentMeta{}, err
	}
	if err := temporary.Close(); err != nil {
		return application.AttachmentMeta{}, err
	}
	checksum := hex.EncodeToString(hash.Sum(nil))
	key := filepath.ToSlash(filepath.Join(projectID.String(), checksum[:16]+"-"+safeName))
	destination := filepath.Join(s.root, filepath.FromSlash(key))
	if err := os.Rename(temporaryName, destination); err != nil {
		return application.AttachmentMeta{}, err
	}
	return application.AttachmentMeta{Key: key, MediaType: mediaType, Size: written, Checksum: checksum}, nil
}

func (s *LocalFileStore) Open(ctx context.Context, key string) (io.ReadCloser, application.AttachmentMeta, error) {
	if err := ctx.Err(); err != nil {
		return nil, application.AttachmentMeta{}, err
	}
	path, err := s.resolveKey(key)
	if err != nil {
		return nil, application.AttachmentMeta{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, application.AttachmentMeta{}, domain.ErrNotFound
		}
		return nil, application.AttachmentMeta{}, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, application.AttachmentMeta{}, err
	}
	return file, application.AttachmentMeta{Key: key, Size: info.Size(), MediaType: mime.TypeByExtension(filepath.Ext(path))}, nil
}

func (s *LocalFileStore) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := s.resolveKey(key)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *LocalFileStore) resolveKey(key string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(key))
	if clean == "." || filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
		return "", domain.ErrForbidden
	}
	path := filepath.Join(s.root, clean)
	relative, err := filepath.Rel(s.root, path)
	if err != nil || strings.HasPrefix(relative, "..") {
		return "", domain.ErrForbidden
	}
	return path, nil
}

func sanitizeFileName(value string) string {
	value = filepath.Base(strings.TrimSpace(value))
	var result strings.Builder
	for _, char := range value {
		if char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '.' || char == '-' || char == '_' {
			result.WriteRune(char)
		}
	}
	return strings.Trim(result.String(), ".")
}
