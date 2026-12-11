package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestLoopbackOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/metrics/test", loopbackOnly, func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"secret": "stats"})
	})

	tests := []struct {
		name   string
		remote string
		header map[string]string
		want   int
	}{
		{"IPv4 loopback", "127.0.0.1:50000", nil, http.StatusOK},
		{"IPv6 loopback", "[::1]:50000", nil, http.StatusOK},
		{"public client", "203.0.113.7:50000", nil, http.StatusNotFound},
		{"public client spoofing X-Forwarded-For", "203.0.113.7:50000",
			map[string]string{"X-Forwarded-For": "127.0.0.1"}, http.StatusNotFound},
		{"public client spoofing X-Real-IP", "203.0.113.7:50000",
			map[string]string{"X-Real-IP": "127.0.0.1"}, http.StatusNotFound},
		{"public client spoofing a proxy chain", "203.0.113.7:50000",
			map[string]string{"X-Forwarded-For": "127.0.0.1, 10.0.0.1"}, http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/metrics/test", nil)
			req.RemoteAddr = tt.remote
			for k, v := range tt.header {
				req.Header.Set(k, v)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.want, w.Code)
			if tt.want != http.StatusOK {
				assert.NotContains(t, w.Body.String(), "stats", "a refused request must not reach the handler")
			}
		})
	}
}
