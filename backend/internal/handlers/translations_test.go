package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bcc-media/wayfarer/common"
	"github.com/bcc-media/wayfarer/translations"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type stubTranslationsProvider struct {
	err error
}

func (stubTranslationsProvider) SendToTranslation(context.Context, string, []common.TranslationData) error {
	return nil
}

func (p stubTranslationsProvider) ProcessWebhook(context.Context, *http.Request, []byte) (*translations.TranslatableCollection, []common.TranslationData, error) {
	return nil, nil, p.err
}

func TestTranslationsHandler_HandleWebhookStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name   string
		err    error
		status int
	}{
		{"ignored", nil, http.StatusOK},
		{"invalid signature", fmt.Errorf("%w: no match", translations.ErrInvalidSignature), http.StatusUnauthorized},
		{"other error", errors.New("download failed"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewTranslationsHandler(translations.NewService(nil, stubTranslationsProvider{err: tt.err}), "key")
			router := gin.New()
			router.POST("/webhook", h.HandleWebhook)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBufferString(`{}`))
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.status, w.Code)
		})
	}
}
