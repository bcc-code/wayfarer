package main

import (
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

// loopbackOnly answers 404 unless the TCP peer is loopback. It checks
// RemoteIP, not ClientIP: with gin's default trusted proxies ClientIP takes a
// client-sent X-Forwarded-For, so "X-Forwarded-For: 127.0.0.1" would pass.
func loopbackOnly(c *gin.Context) {
	if ip := net.ParseIP(c.RemoteIP()); ip == nil || !ip.IsLoopback() {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "not found"})
	}
}
