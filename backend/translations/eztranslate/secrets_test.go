package eztranslate

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/bcc-media/wayfarer/translations"
	"github.com/bcc-media/wayfarer/translations/eztranslate/mocks"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func strPtr(s string) *string { return &s }

func TestSaveWebhookSecret(t *testing.T) {
	store := mocks.NewMockSecretStore(t)
	store.EXPECT().SetSettingText(mock.Anything, mock.MatchedBy(func(p sqlc.SetSettingTextParams) bool {
		return p.Key == WebhookSecretSettingKey && p.ValueText == "whsec_abc" && p.Description != ""
	})).Return(nil)

	require.NoError(t, SaveWebhookSecret(context.Background(), store, "whsec_abc"))
}

func TestSaveWebhookSecretError(t *testing.T) {
	store := mocks.NewMockSecretStore(t)
	store.EXPECT().SetSettingText(mock.Anything, mock.Anything).Return(errors.New("db down"))

	assert.Error(t, SaveWebhookSecret(context.Background(), store, "whsec_abc"))
}

func TestLoadWebhookSecret(t *testing.T) {
	ctx := context.Background()

	t.Run("stored", func(t *testing.T) {
		store := mocks.NewMockSecretStore(t)
		store.EXPECT().GetSettingText(ctx, WebhookSecretSettingKey).Return(strPtr("whsec_abc"), nil)
		secret, err := LoadWebhookSecret(ctx, store)
		require.NoError(t, err)
		assert.Equal(t, "whsec_abc", secret)
	})

	t.Run("missing row", func(t *testing.T) {
		store := mocks.NewMockSecretStore(t)
		store.EXPECT().GetSettingText(ctx, WebhookSecretSettingKey).Return(nil, pgx.ErrNoRows)
		secret, err := LoadWebhookSecret(ctx, store)
		require.NoError(t, err)
		assert.Empty(t, secret)
	})

	t.Run("null value", func(t *testing.T) {
		store := mocks.NewMockSecretStore(t)
		store.EXPECT().GetSettingText(ctx, WebhookSecretSettingKey).Return(nil, nil)
		secret, err := LoadWebhookSecret(ctx, store)
		require.NoError(t, err)
		assert.Empty(t, secret)
	})

	t.Run("error", func(t *testing.T) {
		store := mocks.NewMockSecretStore(t)
		store.EXPECT().GetSettingText(ctx, WebhookSecretSettingKey).Return(nil, errors.New("db down"))
		_, err := LoadWebhookSecret(ctx, store)
		assert.Error(t, err)
	})
}

func TestWebhookSecrets_EnvWinsOverStore(t *testing.T) {
	store := mocks.NewMockSecretStore(t) // no expectations: never read
	w := &webhookSecrets{static: "whsec_env", store: store, now: time.Now}

	secret, err := w.get(context.Background(), true)
	require.NoError(t, err)
	assert.Equal(t, "whsec_env", secret)
	assert.False(t, w.fromStore())
}

func TestWebhookSecrets_CachesStoredSecret(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	store := mocks.NewMockSecretStore(t)
	store.EXPECT().GetSettingText(mock.Anything, WebhookSecretSettingKey).Return(strPtr("whsec_one"), nil).Twice()
	w := &webhookSecrets{store: store, now: func() time.Time { return now }}
	ctx := context.Background()

	for range 3 {
		secret, err := w.get(ctx, false)
		require.NoError(t, err)
		assert.Equal(t, "whsec_one", secret)
	}

	now = now.Add(secretCacheTTL + time.Second)
	_, err := w.get(ctx, false)
	require.NoError(t, err)
}

func TestWebhookSecrets_NoStore(t *testing.T) {
	w := &webhookSecrets{now: time.Now}
	secret, err := w.get(context.Background(), false)
	require.NoError(t, err)
	assert.Empty(t, secret)
}

func TestProvider_WebhookVerifiedWithStoredSecret(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	store := mocks.NewMockSecretStore(t)
	store.EXPECT().GetSettingText(mock.Anything, WebhookSecretSettingKey).Return(strPtr(testSecret()), nil).Once()

	p := NewProvider(NewClient(Config{ProjectID: "prj_1"}), store, nil)
	p.now = func() time.Time { return now }

	body := []byte(`{"id":"evt_1","type":"webhook.test","created_at":"2026-12-01T10:00:00Z","data":{}}`)
	collection, _, err := p.ProcessWebhook(context.Background(), signedRequest(t, body, now), body)
	require.NoError(t, err)
	assert.Nil(t, collection)
}

func TestProvider_WebhookPicksUpRotatedSecret(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	oldSecret := "whsec_" + base64.StdEncoding.EncodeToString([]byte("old-secret-key-0123456789abcdef"))

	store := mocks.NewMockSecretStore(t)
	// First read is the cached old secret; the failed verification forces a re-read.
	store.EXPECT().GetSettingText(mock.Anything, WebhookSecretSettingKey).Return(strPtr(oldSecret), nil).Once()
	store.EXPECT().GetSettingText(mock.Anything, WebhookSecretSettingKey).Return(strPtr(testSecret()), nil).Once()

	p := NewProvider(NewClient(Config{ProjectID: "prj_1"}), store, nil)
	p.now = func() time.Time { return now }

	body := []byte(`{"id":"evt_1","type":"webhook.test","created_at":"2026-12-01T10:00:00Z","data":{}}`)
	_, _, err := p.ProcessWebhook(context.Background(), signedRequest(t, body, now), body)
	require.NoError(t, err)
}

func TestProvider_WebhookRejectedWhenNoSecretAnywhere(t *testing.T) {
	store := mocks.NewMockSecretStore(t)
	store.EXPECT().GetSettingText(mock.Anything, WebhookSecretSettingKey).Return(nil, pgx.ErrNoRows).Twice()

	p := NewProvider(NewClient(Config{ProjectID: "prj_1"}), store, nil)
	r := &http.Request{Header: http.Header{}}
	_, _, err := p.ProcessWebhook(context.Background(), r, []byte(`{}`))
	assert.ErrorIs(t, err, translations.ErrInvalidSignature)
}

func TestProvider_WebhookStoreErrorIsNotSignatureError(t *testing.T) {
	store := mocks.NewMockSecretStore(t)
	store.EXPECT().GetSettingText(mock.Anything, WebhookSecretSettingKey).Return(nil, errors.New("db down"))

	p := NewProvider(NewClient(Config{ProjectID: "prj_1"}), store, nil)
	_, _, err := p.ProcessWebhook(context.Background(), &http.Request{Header: http.Header{}}, []byte(`{}`))
	require.Error(t, err)
	// A database outage must answer 500 (EZTranslate retries), not 401.
	assert.NotErrorIs(t, err, translations.ErrInvalidSignature)
}
