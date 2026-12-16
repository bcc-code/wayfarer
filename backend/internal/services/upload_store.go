package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/ulid"
)

// AllowedUploadMimeTypes maps the MIME types accepted for uploads to their
// allowed extensions. The first extension is the canonical one.
var AllowedUploadMimeTypes = map[string][]string{
	"image/jpeg":      {".jpg", ".jpeg"},
	"image/png":       {".png"},
	"image/gif":       {".gif"},
	"image/webp":      {".webp"},
	"video/mp4":       {".mp4"},
	"video/webm":      {".webm"},
	"video/quicktime": {".mov"},
	"application/pdf": {".pdf"},
}

// ErrUnsupportedUploadType is returned when the content is not an accepted type.
var ErrUnsupportedUploadType = errors.New("unsupported file type")

// DetectUploadType sniffs the MIME type of data and checks it is accepted.
// It returns the MIME type and the extension to store the file under: the
// filename's own extension when it matches the type, otherwise the canonical
// one for the type. extMatches reports whether the filename's extension
// matched, for callers that want to reject a mismatch.
func DetectUploadType(data []byte, filename string) (mimeType, ext string, extMatches bool, err error) {
	mimeType = http.DetectContentType(data)
	allowed, ok := AllowedUploadMimeTypes[mimeType]
	if !ok {
		return mimeType, "", false, fmt.Errorf("%w: %s", ErrUnsupportedUploadType, mimeType)
	}
	fileExt := strings.ToLower(filepath.Ext(filename))
	for _, a := range allowed {
		if fileExt == a {
			return mimeType, fileExt, true, nil
		}
	}
	return mimeType, allowed[0], false, nil
}

// FileUploadCreator records an uploaded file.
type FileUploadCreator interface {
	CreateFileUpload(ctx context.Context, arg sqlc.CreateFileUploadParams) (*sqlc.FileUpload, error)
}

// ObjectUploader puts bytes into object storage and returns the public URL.
type ObjectUploader interface {
	UploadFile(ctx context.Context, file io.Reader, filename string, contentType string, fileSize int64) (string, error)
}

// UploadStore stores a file the way /api/upload does: under a fresh FL ULID
// name in object storage, with image metadata, recorded in file_uploads.
type UploadStore struct {
	Queries  FileUploadCreator
	Uploader ObjectUploader
}

// NewUploadStore creates an UploadStore.
func NewUploadStore(queries FileUploadCreator, uploader ObjectUploader) *UploadStore {
	return &UploadStore{Queries: queries, Uploader: uploader}
}

// Store uploads data and records it. ext must include the leading dot.
func (s *UploadStore) Store(ctx context.Context, data []byte, originalFilename, ext, mimeType, uploadedBy string) (*sqlc.FileUpload, error) {
	fileID := ulid.NewFileUploadID()
	storedFilename := fileID + ext
	size := int64(len(data))

	publicURL, err := s.Uploader.UploadFile(ctx, bytes.NewReader(data), storedFilename, mimeType, size)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	var width, height *int32
	var blurhash *string
	if IsImageMimeType(mimeType) {
		meta, err := ProcessImage(data, mimeType)
		if err != nil {
			// Not fatal: the file is stored, it just has no metadata.
			slog.Warn("Failed to process image metadata", "error", err, "filename", storedFilename)
		} else {
			w, h := int32(meta.Width), int32(meta.Height)
			width, height, blurhash = &w, &h, &meta.Blurhash
		}
	}

	record, err := s.Queries.CreateFileUpload(ctx, sqlc.CreateFileUploadParams{
		ID:             fileID,
		Filename:       originalFilename,
		StoredFilename: storedFilename,
		FileSize:       int32(size),
		MimeType:       mimeType,
		PublicUrl:      publicURL,
		UploadedBy:     uploadedBy,
		Width:          width,
		Height:         height,
		Blurhash:       blurhash,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to save file record: %w", err)
	}
	return record, nil
}

// StoreFile detects the type of data, then stores it. Unlike /api/upload it
// does not reject a filename whose extension does not match the content; the
// canonical extension for the detected type is used instead.
func (s *UploadStore) StoreFile(ctx context.Context, data []byte, filename, uploadedBy string) (*sqlc.FileUpload, error) {
	mimeType, ext, _, err := DetectUploadType(data, filename)
	if err != nil {
		return nil, err
	}
	return s.Store(ctx, data, filename, ext, mimeType, uploadedBy)
}
