package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bcc-media/wayfarer/internal/services/projectbundle"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeRoles struct{ superAdmins map[string]bool }

func (f fakeRoles) IsSuperAdmin(_ context.Context, id string) bool { return f.superAdmins[id] }

type fakeExporter struct {
	bundle *projectbundle.Bundle
	err    error
	opts   projectbundle.ExportOptions
}

func (f *fakeExporter) Export(_ context.Context, _ string, opts projectbundle.ExportOptions) (*projectbundle.Bundle, error) {
	f.opts = opts
	return f.bundle, f.err
}

type fakeImporter struct {
	called bool
	opts   projectbundle.ImportOptions
	err    error
}

func (f *fakeImporter) Import(_ context.Context, b *projectbundle.Bundle, opts projectbundle.ImportOptions) (*projectbundle.ImportResult, error) {
	f.called, f.opts = true, opts
	if f.err != nil {
		return nil, f.err
	}
	return &projectbundle.ImportResult{ProjectID: b.Manifest.ProjectID, DryRun: opts.DryRun}, nil
}

const bundleTestProject = "PR01ARZ3NDEKTSV4RRFFQ69G5FAV"

func testBundle() *projectbundle.Bundle {
	return &projectbundle.Bundle{
		Manifest: projectbundle.Manifest{
			FormatVersion: projectbundle.FormatVersion, ProjectID: bundleTestProject, ProjectName: "Sommer Camp 2026!",
			ExportedAt: time.Date(2026, 7, 1, 12, 30, 0, 0, time.UTC),
		},
		Data:  map[string][]projectbundle.Row{projectbundle.TableProjects: {{"id": bundleTestProject}}},
		Files: map[string][]byte{},
	}
}

func bundleRouter(h *ProjectBundleHandler, userID string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	auth := func(c *gin.Context) {
		if userID != "" {
			c.Set("user_id", userID)
		}
	}
	r.GET("/export/:projectId", auth, h.HandleExport)
	r.POST("/import", auth, h.HandleImport)
	return r
}

func multipartBundle(t *testing.T, b *projectbundle.Bundle) (*bytes.Buffer, string) {
	t.Helper()
	var zipBuf bytes.Buffer
	require.NoError(t, b.Write(&zipBuf))
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", "bundle.zip")
	require.NoError(t, err)
	_, err = fw.Write(zipBuf.Bytes())
	require.NoError(t, err)
	require.NoError(t, mw.Close())
	return &body, mw.FormDataContentType()
}

func TestHandleImport_RefusedInProductionBeforeAuth(t *testing.T) {
	imp := &fakeImporter{}
	h := &ProjectBundleHandler{Roles: fakeRoles{}, Importer: imp, Environment: "production", MaxImportBytes: 1 << 20}
	w := httptest.NewRecorder()
	bundleRouter(h, "").ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/import", strings.NewReader("x")))
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), "PRODUCTION")
	assert.False(t, imp.called)
}

func TestHandleImport_RefusedForProductionSpellings(t *testing.T) {
	for _, env := range []string{"Production", " prod "} {
		imp := &fakeImporter{}
		h := &ProjectBundleHandler{Roles: fakeRoles{superAdmins: map[string]bool{"US_SUPER": true}}, Importer: imp, Environment: env, MaxImportBytes: 1 << 20}
		w := httptest.NewRecorder()
		bundleRouter(h, "US_SUPER").ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/import", strings.NewReader("x")))
		assert.Equal(t, http.StatusForbidden, w.Code, env)
		assert.False(t, imp.called, env)
	}
}

func TestHandleImport_RequiresSuperAdmin(t *testing.T) {
	imp := &fakeImporter{}
	h := &ProjectBundleHandler{Roles: fakeRoles{superAdmins: map[string]bool{}}, Importer: imp, Environment: "staging", MaxImportBytes: 1 << 20}

	w := httptest.NewRecorder()
	bundleRouter(h, "").ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/import", nil))
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	w = httptest.NewRecorder()
	bundleRouter(h, "US_ADMIN").ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/import", nil))
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.False(t, imp.called)
}

func TestHandleImport_DryRun(t *testing.T) {
	imp := &fakeImporter{}
	var after []string
	h := &ProjectBundleHandler{
		Roles: fakeRoles{superAdmins: map[string]bool{"US_SUPER": true}}, Importer: imp, Environment: "staging",
		MaxImportBytes: 10 << 20, AfterImport: func(id string) { after = append(after, id) },
	}
	body, ct := multipartBundle(t, testBundle())
	req := httptest.NewRequest(http.MethodPost, "/import?dryRun=true", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	bundleRouter(h, "US_SUPER").ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, projectbundle.ImportOptions{UserID: "US_SUPER", DryRun: true}, imp.opts)
	assert.Empty(t, after, "a dry run changes nothing, so nothing is invalidated")

	var resp struct {
		Result projectbundle.ImportResult `json:"result"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.True(t, resp.Result.DryRun)
}

func TestHandleImport_RunsAfterImport(t *testing.T) {
	var after []string
	h := &ProjectBundleHandler{
		Roles: fakeRoles{superAdmins: map[string]bool{"US_SUPER": true}}, Importer: &fakeImporter{}, Environment: "staging",
		MaxImportBytes: 10 << 20, AfterImport: func(id string) { after = append(after, id) },
	}
	body, ct := multipartBundle(t, testBundle())
	req := httptest.NewRequest(http.MethodPost, "/import", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	bundleRouter(h, "US_SUPER").ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	assert.Equal(t, []string{bundleTestProject}, after)
}

func TestHandleImport_ErrorStatuses(t *testing.T) {
	tests := []struct {
		err    error
		status int
	}{
		{projectbundle.ErrConflict, http.StatusConflict},
		{projectbundle.ErrSchemaMismatch, http.StatusBadRequest},
		{projectbundle.ErrInvalidBundle, http.StatusBadRequest},
		{assert.AnError, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		h := &ProjectBundleHandler{
			Roles: fakeRoles{superAdmins: map[string]bool{"US_SUPER": true}}, Importer: &fakeImporter{err: tt.err},
			Environment: "staging", MaxImportBytes: 10 << 20,
		}
		body, ct := multipartBundle(t, testBundle())
		req := httptest.NewRequest(http.MethodPost, "/import", body)
		req.Header.Set("Content-Type", ct)
		w := httptest.NewRecorder()
		bundleRouter(h, "US_SUPER").ServeHTTP(w, req)
		assert.Equal(t, tt.status, w.Code, tt.err.Error())
	}
}

func TestHandleImport_RejectsGarbage(t *testing.T) {
	h := &ProjectBundleHandler{Roles: fakeRoles{superAdmins: map[string]bool{"US_SUPER": true}}, Importer: &fakeImporter{}, Environment: "staging", MaxImportBytes: 10 << 20}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "x.zip")
	_, _ = fw.Write([]byte("not a zip"))
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/import", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	bundleRouter(h, "US_SUPER").ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandleExport(t *testing.T) {
	exp := &fakeExporter{bundle: testBundle()}
	h := &ProjectBundleHandler{Roles: fakeRoles{superAdmins: map[string]bool{"US_SUPER": true}}, Exporter: exp, Environment: "production"}
	w := httptest.NewRecorder()
	bundleRouter(h, "US_SUPER").ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/export/"+bundleTestProject, nil))
	assert.False(t, exp.opts.IncludeImages, "images are off by default")

	require.Equal(t, http.StatusOK, w.Code, "export is allowed in production")
	assert.Equal(t, "application/zip", w.Header().Get("Content-Type"))
	assert.Equal(t, `attachment; filename="project-sommer-camp-2026-20260701-1230.zip"`, w.Header().Get("Content-Disposition"))

	b, err := projectbundle.Read(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	require.NoError(t, err)
	assert.Equal(t, bundleTestProject, b.Manifest.ProjectID)
}

func TestHandleExport_WithImages(t *testing.T) {
	exp := &fakeExporter{bundle: testBundle()}
	h := &ProjectBundleHandler{Roles: fakeRoles{superAdmins: map[string]bool{"US_SUPER": true}}, Exporter: exp}
	w := httptest.NewRecorder()
	bundleRouter(h, "US_SUPER").ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/export/"+bundleTestProject+"?images=true", nil))
	require.Equal(t, http.StatusOK, w.Code)
	assert.True(t, exp.opts.IncludeImages)
}

func TestHandleExport_Errors(t *testing.T) {
	h := &ProjectBundleHandler{Roles: fakeRoles{superAdmins: map[string]bool{"US_SUPER": true}}, Exporter: &fakeExporter{err: projectbundle.ErrProjectNotFound}}
	w := httptest.NewRecorder()
	bundleRouter(h, "US_SUPER").ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/export/PRX", nil))
	assert.Equal(t, http.StatusNotFound, w.Code)

	w = httptest.NewRecorder()
	bundleRouter(h, "US_OTHER").ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/export/PRX", nil))
	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestSlugify(t *testing.T) {
	assert.Equal(t, "bibelstudie-r-2026", slugify("Bibelstudie – År 2026"))
	assert.Equal(t, "project", slugify("!!!"))
}
