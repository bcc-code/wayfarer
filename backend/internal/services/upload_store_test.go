package services_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"strings"
	"testing"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/internal/services"
	"github.com/bcc-media/wayfarer/internal/services/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func uploadTestPNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 3))))
	return buf.Bytes()
}

func TestDetectUploadType(t *testing.T) {
	img := uploadTestPNG(t)

	mime, ext, matches, err := services.DetectUploadType(img, "Logo.PNG")
	require.NoError(t, err)
	assert.Equal(t, "image/png", mime)
	assert.Equal(t, ".png", ext)
	assert.True(t, matches)

	_, ext, matches, err = services.DetectUploadType(img, "logo.jpg")
	require.NoError(t, err)
	assert.Equal(t, ".png", ext, "falls back to the canonical extension")
	assert.False(t, matches)

	_, _, _, err = services.DetectUploadType([]byte("plain text"), "notes.txt")
	assert.ErrorIs(t, err, services.ErrUnsupportedUploadType)
}

func TestUploadStore_Store(t *testing.T) {
	img := uploadTestPNG(t)
	queries := mocks.NewMockFileUploadCreator(t)
	uploader := mocks.NewMockObjectUploader(t)

	var storedName string
	uploader.EXPECT().UploadFile(mock.Anything, mock.Anything, mock.Anything, "image/png", int64(len(img))).
		RunAndReturn(func(_ context.Context, _ io.Reader, name, _ string, _ int64) (string, error) {
			storedName = name
			return "https://cdn.example/" + name, nil
		})
	queries.EXPECT().CreateFileUpload(mock.Anything, mock.MatchedBy(func(p sqlc.CreateFileUploadParams) bool {
		return p.Filename == "logo" &&
			strings.HasPrefix(p.ID, "FL") && p.StoredFilename == p.ID+".png" &&
			p.PublicUrl == "https://cdn.example/"+p.StoredFilename &&
			p.UploadedBy == "US1" && p.MimeType == "image/png" &&
			p.Width != nil && *p.Width == 4 && p.Height != nil && *p.Height == 3 && p.Blurhash != nil
	})).RunAndReturn(func(_ context.Context, p sqlc.CreateFileUploadParams) (*sqlc.FileUpload, error) {
		return &sqlc.FileUpload{ID: p.ID, PublicUrl: p.PublicUrl}, nil
	})

	rec, err := services.NewUploadStore(queries, uploader).Store(context.Background(), img, "logo", ".png", "image/png", "US1")
	require.NoError(t, err)
	assert.Equal(t, "https://cdn.example/"+storedName, rec.PublicUrl)
}

func TestUploadStore_UploadFailure(t *testing.T) {
	uploader := mocks.NewMockObjectUploader(t)
	uploader.EXPECT().UploadFile(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("", errors.New("denied"))
	_, err := services.NewUploadStore(mocks.NewMockFileUploadCreator(t), uploader).
		Store(context.Background(), uploadTestPNG(t), "a.png", ".png", "image/png", "US1")
	assert.ErrorContains(t, err, "denied")
}
