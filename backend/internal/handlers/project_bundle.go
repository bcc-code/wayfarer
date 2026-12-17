package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/bcc-media/wayfarer/internal/services/projectbundle"
	"github.com/gin-gonic/gin"
)

// projectBundleTimeout bounds one export or import, which may move hundreds
// of megabytes of images. It overrides the server's read/write timeouts for
// these routes only.
const projectBundleTimeout = 30 * time.Minute

// SuperAdminChecker reports whether a user is a superadmin.
type SuperAdminChecker interface {
	IsSuperAdmin(ctx context.Context, userID string) bool
}

// ProjectExporter builds a project bundle.
type ProjectExporter interface {
	Export(ctx context.Context, projectID string, opts projectbundle.ExportOptions) (*projectbundle.Bundle, error)
}

// ProjectImporter imports a project bundle.
type ProjectImporter interface {
	Import(ctx context.Context, b *projectbundle.Bundle, opts projectbundle.ImportOptions) (*projectbundle.ImportResult, error)
}

// ProjectBundleHandler serves the superadmin project export and import.
type ProjectBundleHandler struct {
	Roles          SuperAdminChecker
	Exporter       ProjectExporter
	Importer       ProjectImporter
	Environment    string
	MaxImportBytes int64
	// AfterImport runs after a committed import, to drop caches and notify
	// clients. May be nil.
	AfterImport func(projectID string)
}

// requireSuperAdmin writes an error response and returns "" unless the
// caller is a superadmin.
func (h *ProjectBundleHandler) requireSuperAdmin(c *gin.Context) string {
	userID, _ := c.Get("user_id")
	id, _ := userID.(string)
	if id == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
		return ""
	}
	if !h.Roles.IsSuperAdmin(c.Request.Context(), id) {
		c.JSON(http.StatusForbidden, gin.H{"error": "superadmin role required"})
		return ""
	}
	return id
}

// extendDeadlines lifts the server's read and write timeouts for this request.
func extendDeadlines(c *gin.Context) {
	rc := http.NewResponseController(c.Writer)
	deadline := time.Now().Add(projectBundleTimeout)
	if err := rc.SetReadDeadline(deadline); err != nil {
		slog.Debug("Could not extend read deadline", "error", err)
	}
	if err := rc.SetWriteDeadline(deadline); err != nil {
		slog.Debug("Could not extend write deadline", "error", err)
	}
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 60 {
		s = strings.Trim(s[:60], "-")
	}
	if s == "" {
		return "project"
	}
	return s
}

// HandleExport serves GET /api/admin/projects/:projectId/export. With
// ?images=true the zip also carries copies of the image files; the import
// does not need them.
func (h *ProjectBundleHandler) HandleExport(c *gin.Context) {
	userID := h.requireSuperAdmin(c)
	if userID == "" {
		return
	}
	extendDeadlines(c)

	projectID := c.Param("projectId")
	scheme := "https"
	if c.Request.TLS == nil && c.GetHeader("X-Forwarded-Proto") != "https" {
		scheme = "http"
	}
	sourceURL := scheme + "://" + c.Request.Host

	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), projectBundleTimeout)
	defer cancel()

	bundle, err := h.Exporter.Export(ctx, projectID, projectbundle.ExportOptions{
		SourceURL:     sourceURL,
		IncludeImages: c.Query("images") == "true",
	})
	if errors.Is(err, projectbundle.ErrProjectNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	if err != nil {
		slog.Error("Project export failed", "projectId", projectID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "export failed"})
		return
	}

	var buf bytes.Buffer
	if err := bundle.Write(&buf); err != nil {
		slog.Error("Project export: failed to write bundle", "projectId", projectID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "export failed"})
		return
	}

	slog.Info("Project exported", "projectId", projectID, "by", userID,
		"bytes", buf.Len(), "images", len(bundle.Manifest.Images), "warnings", len(bundle.Manifest.Warnings))

	filename := fmt.Sprintf("project-%s-%s.zip", slugify(bundle.Manifest.ProjectName), bundle.Manifest.ExportedAt.Format("20060102-1504"))
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Header("Access-Control-Expose-Headers", "Content-Disposition")
	c.Data(http.StatusOK, "application/zip", buf.Bytes())
}

// HandleImport serves POST /api/admin/projects/import. The bundle is the
// multipart field "file". With ?dryRun=true everything is checked and rolled
// back.
func (h *ProjectBundleHandler) HandleImport(c *gin.Context) {
	// Refuse before reading anything, so prod never even parses a bundle.
	if projectbundle.IsProduction(h.Environment) {
		c.JSON(http.StatusForbidden, gin.H{"error": projectbundle.ErrProductionRefused.Error(), "code": "PRODUCTION"})
		return
	}
	userID := h.requireSuperAdmin(c)
	if userID == "" {
		return
	}
	extendDeadlines(c)

	dryRun := c.Query("dryRun") == "true"

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.MaxImportBytes)
	if err := c.Request.ParseMultipartForm(32 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("failed to read upload (limit %d bytes)", h.MaxImportBytes)})
		return
	}
	defer func() {
		if c.Request.MultipartForm != nil {
			_ = c.Request.MultipartForm.RemoveAll()
		}
	}()

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file field is required"})
		return
	}
	defer func() { _ = file.Close() }()

	bundle, err := projectbundle.Read(file, header.Size)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), projectBundleTimeout)
	defer cancel()

	result, err := h.Importer.Import(ctx, bundle, projectbundle.ImportOptions{UserID: userID, DryRun: dryRun})
	if err != nil {
		status := http.StatusInternalServerError
		msg := "import failed"
		switch {
		case errors.Is(err, projectbundle.ErrProductionRefused):
			status, msg = http.StatusForbidden, err.Error()
		case errors.Is(err, projectbundle.ErrInvalidBundle), errors.Is(err, projectbundle.ErrSchemaMismatch):
			status, msg = http.StatusBadRequest, err.Error()
		case errors.Is(err, projectbundle.ErrConflict):
			status, msg = http.StatusConflict, err.Error()
		}
		slog.Error("Project import failed", "projectId", bundle.Manifest.ProjectID, "dryRun", dryRun, "by", userID, "error", err)
		c.JSON(status, gin.H{"error": msg})
		return
	}

	slog.Info("Project imported", "projectId", result.ProjectID, "dryRun", dryRun, "by", userID,
		"replaced", result.ReplacedProject, "images", result.Images, "warnings", len(result.Warnings))

	if !dryRun && h.AfterImport != nil {
		h.AfterImport(result.ProjectID)
	}
	c.JSON(http.StatusOK, gin.H{"result": result, "manifest": bundle.Manifest})
}
