package eztranslate

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// signatureTolerance is how far a webhook timestamp may be from now.
const signatureTolerance = 5 * time.Minute

var (
	errMissingSignatureHeaders = errors.New("missing webhook signature headers")
	errInvalidTimestamp        = errors.New("invalid webhook timestamp")
	errTimestampOutOfRange     = errors.New("webhook timestamp outside tolerance")
	errInvalidSecret           = errors.New("invalid webhook signing secret")
	errNoMatchingSignature     = errors.New("no matching webhook signature")
)

// verifySignature checks a Standard Webhooks signature:
// base64(HMAC-SHA256(secret, "{webhook-id}.{webhook-timestamp}.{body}")),
// sent as one or more space separated "v1,<sig>" entries in webhook-signature.
func verifySignature(secret string, header http.Header, body []byte, now time.Time) error {
	msgID := header.Get("webhook-id")
	timestamp := header.Get("webhook-timestamp")
	signatures := header.Get("webhook-signature")
	if msgID == "" || timestamp == "" || signatures == "" {
		return errMissingSignatureHeaders
	}

	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return errInvalidTimestamp
	}
	sent := time.Unix(ts, 0)
	if now.Sub(sent) > signatureTolerance || sent.Sub(now) > signatureTolerance {
		return errTimestampOutOfRange
	}

	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if err != nil || len(key) == 0 {
		return errInvalidSecret
	}

	expected := sign(key, msgID, timestamp, body)
	for _, entry := range strings.Fields(signatures) {
		version, sig, ok := strings.Cut(entry, ",")
		if !ok || version != "v1" {
			continue
		}
		if hmac.Equal([]byte(sig), []byte(expected)) {
			return nil
		}
	}
	return errNoMatchingSignature
}

func sign(key []byte, msgID, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(msgID + "." + timestamp + "."))
	mac.Write(body)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
