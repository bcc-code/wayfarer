package handlers

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/bcc-media/wayfarer/internal/database"
	"github.com/bcc-media/wayfarer/internal/services"
	"github.com/gin-gonic/gin"
)

const (
	maxFileSize = 30 * 1024 * 1024 // 30MB in bytes
)

// UploadHandler handles file upload requests
type UploadHandler struct {
	DB        *database.DB
	S3Service *services.S3Service
}

func (h *UploadHandler) store() *services.UploadStore {
	return services.NewUploadStore(h.DB.Queries, h.S3Service)
}

type uploadResponse struct {
	ID             string  `json:"id"`
	Filename       string  `json:"filename"`
	StoredFilename string  `json:"storedFilename"`
	FileSize       int     `json:"fileSize"`
	MimeType       string  `json:"mimeType"`
	PublicURL      string  `json:"publicUrl"`
	UploadedBy     string  `json:"uploadedBy"`
	CreatedAt      string  `json:"createdAt"`
	Width          *int32  `json:"width,omitempty"`
	Height         *int32  `json:"height,omitempty"`
	Blurhash       *string `json:"blurhash,omitempty"`
}

// HandleFileUpload handles the file upload endpoint
func (h *UploadHandler) HandleFileUpload(c *gin.Context) {
	ctx := c.Request.Context()

	// Get user ID from context (set by JWT middleware)
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return
	}
	userID, ok := userIDValue.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user ID"})
		return
	}

	// Check user roles (must be admin, superadmin, project_admin, or church_admin)
	rolesValue, exists := c.Get("user_roles")
	if !exists {
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		return
	}
	roles, ok := rolesValue.([]string)
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "invalid roles"})
		return
	}

	hasAdminRole := false
	for _, role := range roles {
		if role == "admin" || role == "superadmin" || role == "project_admin" || role == "church_admin" {
			hasAdminRole = true
			break
		}
	}
	if !hasAdminRole {
		c.JSON(http.StatusForbidden, gin.H{"error": "admin, superadmin, project_admin, or church_admin role required"})
		return
	}

	// Parse multipart form with size limit
	if err := c.Request.ParseMultipartForm(maxFileSize); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse multipart form"})
		return
	}

	// Get file from form
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file field is required"})
		return
	}
	defer file.Close()

	// Check file size
	if header.Size > maxFileSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("file size exceeds maximum of %d bytes", maxFileSize)})
		return
	}

	// Read file into buffer to detect MIME type
	buffer := &bytes.Buffer{}
	fileSize, err := io.Copy(buffer, file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read file"})
		return
	}

	// Detect and validate the MIME type from the content, and require the
	// filename's extension to match it.
	mimeType, ext, extMatches, err := services.DetectUploadType(buffer.Bytes(), header.Filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("unsupported file type: %s", mimeType)})
		return
	}
	if !extMatches {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("file extension %s does not match MIME type %s", strings.ToLower(filepath.Ext(header.Filename)), mimeType)})
		return
	}

	uploadRecord, err := h.store().Store(ctx, buffer.Bytes(), header.Filename, ext, mimeType, userID)
	if err != nil {
		slog.Error("Failed to store uploaded file", "error", err, "filename", header.Filename, "size", fileSize)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to store file"})
		return
	}

	// Return success response
	c.JSON(http.StatusOK, uploadResponse{
		ID:             uploadRecord.ID,
		Filename:       uploadRecord.Filename,
		StoredFilename: uploadRecord.StoredFilename,
		FileSize:       int(uploadRecord.FileSize),
		MimeType:       uploadRecord.MimeType,
		PublicURL:      uploadRecord.PublicUrl,
		UploadedBy:     uploadRecord.UploadedBy,
		CreatedAt:      uploadRecord.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00"),
		Width:          uploadRecord.Width,
		Height:         uploadRecord.Height,
		Blurhash:       uploadRecord.Blurhash,
	})
}
