package eztranslate

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/bcc-media/wayfarer/internal/database/sqlc"
	"github.com/jackc/pgx/v5"
)

// WebhookSecretSettingKey is the settings row holding the webhook signing secret.
// cmd/eztranslate-setup writes it when it creates the webhook or rotates its secret.
const WebhookSecretSettingKey = "eztranslate_webhook_secret"

// secretCacheTTL bounds how long a stored secret is reused before it is read again.
const secretCacheTTL = time.Minute

// SecretStore reads and writes the webhook signing secret. *sqlc.Queries implements it
// through the settings table.
type SecretStore interface {
	GetSettingText(ctx context.Context, key string) (*string, error)
	SetSettingText(ctx context.Context, arg sqlc.SetSettingTextParams) error
}

// SaveWebhookSecret stores the webhook signing secret in the settings table.
func SaveWebhookSecret(ctx context.Context, store SecretStore, secret string) error {
	err := store.SetSettingText(ctx, sqlc.SetSettingTextParams{
		Key:         WebhookSecretSettingKey,
		ValueText:   secret,
		Description: "EZTranslate webhook signing secret (written by cmd/eztranslate-setup; EZTRANSLATE_WEBHOOK_SECRET overrides it)",
	})
	if err != nil {
		return fmt.Errorf("failed to store webhook secret: %w", err)
	}
	return nil
}

// LoadWebhookSecret reads the stored webhook signing secret; "" if none is stored.
func LoadWebhookSecret(ctx context.Context, store SecretStore) (string, error) {
	value, err := store.GetSettingText(ctx, WebhookSecretSettingKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to read webhook secret: %w", err)
	}
	if value == nil {
		return "", nil
	}
	return *value, nil
}

// webhookSecrets resolves the signing secret: the configured (env) secret wins,
// otherwise the stored one is used, cached for secretCacheTTL.
type webhookSecrets struct {
	static string
	store  SecretStore
	now    func() time.Time

	mu        sync.Mutex
	cached    string
	fetchedAt time.Time
}

// fromStore reports whether the secret comes from the store (and so can change at runtime).
func (w *webhookSecrets) fromStore() bool {
	return w.static == "" && w.store != nil
}

// get returns the secret, re-reading the store when the cache is stale or refresh is set.
func (w *webhookSecrets) get(ctx context.Context, refresh bool) (string, error) {
	if w.static != "" {
		return w.static, nil
	}
	if w.store == nil {
		return "", nil
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	if !refresh && w.cached != "" && w.now().Sub(w.fetchedAt) < secretCacheTTL {
		return w.cached, nil
	}

	secret, err := LoadWebhookSecret(ctx, w.store)
	if err != nil {
		return "", err
	}
	w.cached = secret
	w.fetchedAt = w.now()
	return secret, nil
}
