package eztranslate

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testSecretKey = []byte("super-secret-signing-key-0123456")

func testSecret() string {
	return "whsec_" + base64.StdEncoding.EncodeToString(testSecretKey)
}

func signedHeaders(key []byte, msgID string, ts time.Time, body []byte) http.Header {
	timestamp := strconv.FormatInt(ts.Unix(), 10)
	h := http.Header{}
	h.Set("webhook-id", msgID)
	h.Set("webhook-timestamp", timestamp)
	h.Set("webhook-signature", "v1,"+sign(key, msgID, timestamp, body))
	return h
}

func TestVerifySignature(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	body := []byte(`{"id":"evt_1","type":"webhook.test"}`)

	t.Run("valid", func(t *testing.T) {
		h := signedHeaders(testSecretKey, "evt_1", now, body)
		assert.NoError(t, verifySignature(testSecret(), h, body, now))
	})

	t.Run("valid without whsec prefix", func(t *testing.T) {
		h := signedHeaders(testSecretKey, "evt_1", now, body)
		assert.NoError(t, verifySignature(base64.StdEncoding.EncodeToString(testSecretKey), h, body, now))
	})

	t.Run("tampered body", func(t *testing.T) {
		h := signedHeaders(testSecretKey, "evt_1", now, body)
		assert.ErrorIs(t, verifySignature(testSecret(), h, []byte(`{"id":"evt_2"}`), now), errNoMatchingSignature)
	})

	t.Run("wrong secret", func(t *testing.T) {
		h := signedHeaders([]byte("another-key"), "evt_1", now, body)
		assert.ErrorIs(t, verifySignature(testSecret(), h, body, now), errNoMatchingSignature)
	})

	t.Run("stale timestamp", func(t *testing.T) {
		h := signedHeaders(testSecretKey, "evt_1", now.Add(-10*time.Minute), body)
		assert.ErrorIs(t, verifySignature(testSecret(), h, body, now), errTimestampOutOfRange)
	})

	t.Run("future timestamp", func(t *testing.T) {
		h := signedHeaders(testSecretKey, "evt_1", now.Add(10*time.Minute), body)
		assert.ErrorIs(t, verifySignature(testSecret(), h, body, now), errTimestampOutOfRange)
	})

	t.Run("invalid timestamp", func(t *testing.T) {
		h := signedHeaders(testSecretKey, "evt_1", now, body)
		h.Set("webhook-timestamp", "yesterday")
		assert.ErrorIs(t, verifySignature(testSecret(), h, body, now), errInvalidTimestamp)
	})

	t.Run("missing headers", func(t *testing.T) {
		assert.ErrorIs(t, verifySignature(testSecret(), http.Header{}, body, now), errMissingSignatureHeaders)
	})

	t.Run("invalid secret", func(t *testing.T) {
		h := signedHeaders(testSecretKey, "evt_1", now, body)
		assert.ErrorIs(t, verifySignature("whsec_!!!", h, body, now), errInvalidSecret)
	})

	t.Run("multiple signatures during rotation", func(t *testing.T) {
		h := signedHeaders(testSecretKey, "evt_1", now, body)
		good := h.Get("webhook-signature")
		h.Set("webhook-signature", "v1,b2xkLXNpZ25hdHVyZQ== v2,ignored "+good)
		require.NoError(t, verifySignature(testSecret(), h, body, now))
	})
}
