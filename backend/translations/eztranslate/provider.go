package eztranslate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/bcc-media/wayfarer/common"
	"github.com/bcc-media/wayfarer/translations"
)

// Provider implements translations.TranslationsProvider on top of EZTranslate.
//
// Each Wayfarer collection is one EZTranslate document, identified by the
// external id "<prefix>:<collection>" and stored as "<collection>.json".
type Provider struct {
	client          *Client
	secrets         *webhookSecrets
	targetLanguages []string
	now             func() time.Time
}

var (
	_ translations.TranslationsProvider = (*Provider)(nil)
	_ translations.HashNamespacer       = (*Provider)(nil)
)

// NewProvider creates a provider that uploads to cfg.ProjectID with the given target languages.
//
// The webhook signing secret is cfg.WebhookSecret when set (EZTRANSLATE_WEBHOOK_SECRET),
// otherwise the one stored in the settings table through store. store may be nil.
func NewProvider(client *Client, store SecretStore, targetLanguages []string) *Provider {
	p := &Provider{
		client:          client,
		targetLanguages: targetLanguages,
		now:             time.Now,
	}
	p.secrets = &webhookSecrets{
		static: client.cfg.WebhookSecret,
		store:  store,
		now:    func() time.Time { return p.now() },
	}
	return p
}

// HashNamespace keeps EZTranslate's change-detection hashes apart from Phrase's.
func (p *Provider) HashNamespace() string { return "eztranslate" }

func (p *Provider) externalID(collection string) string {
	return p.client.cfg.ExternalIDPrefix + ":" + collection
}

// collectionFromExternalID returns the collection for one of our external ids, or nil.
func (p *Provider) collectionFromExternalID(externalID string) *translations.TranslatableCollection {
	name, ok := strings.CutPrefix(externalID, p.client.cfg.ExternalIDPrefix+":")
	if !ok {
		return nil
	}
	return translations.TranslatableCollections.Parse(name)
}

// SendToTranslation uploads the collection as a JSON document, creating it on first use
// and replacing its source file afterwards.
func (p *Provider) SendToTranslation(ctx context.Context, collection string, data []common.TranslationData) error {
	projectID := p.client.cfg.ProjectID
	if projectID == "" {
		return errors.New("eztranslate: project id not configured")
	}

	content, err := buildFile(data)
	if err != nil {
		return err
	}
	filename := collection + ".json"
	externalID := p.externalID(collection)

	doc, err := p.client.FindDocumentByExternalID(ctx, projectID, externalID)
	if err != nil {
		return fmt.Errorf("failed to look up document %s: %w", externalID, err)
	}

	if doc == nil {
		created, err := p.client.UploadDocument(ctx, projectID, UploadDocumentInput{
			Filename:     filename,
			Content:      content,
			ExternalID:   externalID,
			Title:        filename,
			TargetLangs:  p.targetLanguages,
			Pretranslate: true,
		})
		if err == nil {
			slog.Info("eztranslate: document created", "collection", collection, "document_id", created.ID)
			return nil
		}

		// Someone created it between our lookup and upload: replace that one instead.
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Code != CodeExternalIDTaken || apiErr.Document == "" {
			return fmt.Errorf("failed to upload document %s: %w", externalID, err)
		}
		doc = &Document{ID: apiErr.Document}
	}

	updated, err := p.client.ReplaceDocumentFile(ctx, doc.ID, filename, content, true)
	if err != nil {
		return fmt.Errorf("failed to update document %s: %w", externalID, err)
	}

	// Documents created before titles carried the extension are renamed to match.
	if doc.Title != nil && *doc.Title != filename {
		if _, err := p.client.UpdateDocumentTitle(ctx, doc.ID, filename); err != nil {
			slog.Warn("eztranslate: failed to rename document", "document_id", doc.ID, "title", filename, "error", err)
		}
	}
	slog.Info("eztranslate: document updated", "collection", collection, "document_id", updated.ID, "version", updated.Version)
	return nil
}

// verify checks the webhook signature. A secret from the settings table is read again
// once when verification fails, so a rotated secret is picked up without a restart.
func (p *Provider) verify(ctx context.Context, header http.Header, body []byte) error {
	secret, err := p.secrets.get(ctx, false)
	if err != nil {
		return fmt.Errorf("eztranslate: %w", err)
	}

	verr := errors.New("webhook secret not configured")
	if secret != "" {
		if verr = verifySignature(secret, header, body, p.now()); verr == nil {
			return nil
		}
	}

	if p.secrets.fromStore() {
		fresh, err := p.secrets.get(ctx, true)
		if err != nil {
			return fmt.Errorf("eztranslate: %w", err)
		}
		if fresh != "" && fresh != secret {
			if verr = verifySignature(fresh, header, body, p.now()); verr == nil {
				return nil
			}
		}
	}

	return fmt.Errorf("%w: %v", translations.ErrInvalidSignature, verr)
}

// buildFile produces the same {"<entityID>": <value>} JSON that Phrase receives.
func buildFile(data []common.TranslationData) ([]byte, error) {
	file := make(map[string]json.RawMessage, len(data))
	for _, d := range data {
		file[d.ID] = d.Value
	}
	out, err := json.MarshalIndent(file, "", "    ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal translation file: %w", err)
	}
	return out, nil
}

// ProcessWebhook verifies an EZTranslate webhook and, for job.completed on one of our
// documents, downloads the translated file. A nil collection means the event was ignored.
func (p *Provider) ProcessWebhook(ctx context.Context, r *http.Request, body []byte) (*translations.TranslatableCollection, []common.TranslationData, error) {
	if err := p.verify(ctx, r.Header, body); err != nil {
		return nil, nil, err
	}

	var event webhookEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, nil, fmt.Errorf("eztranslate: failed to decode webhook: %w", err)
	}

	log := slog.With("event_id", event.ID, "event_type", event.Type)

	if event.Type != EventJobCompleted {
		log.Debug("eztranslate: ignoring webhook event")
		return nil, nil, nil
	}

	data := event.Data
	if data.Project.ID != p.client.cfg.ProjectID {
		log.Debug("eztranslate: ignoring webhook for other project", "project_id", data.Project.ID)
		return nil, nil, nil
	}
	if data.Document.ExternalID == nil {
		log.Debug("eztranslate: ignoring webhook for document without external id", "document_id", data.Document.ID)
		return nil, nil, nil
	}
	collection := p.collectionFromExternalID(*data.Document.ExternalID)
	if collection == nil {
		log.Debug("eztranslate: ignoring webhook for unknown document", "external_id", *data.Document.ExternalID)
		return nil, nil, nil
	}

	lang := data.Job.TargetLang
	if lang == "" {
		return nil, nil, errors.New("eztranslate: job.completed without target language")
	}

	// Import only once the job has passed its last workflow step. The number of steps
	// differs per language, so we rely on the job status (completed = every step done)
	// rather than a step number. The payload status is checked first, then the status
	// the download reports, which is current even if the event arrives late or out of
	// order (e.g. the job was reopened after this event was sent).
	if data.Job.Status != "" && data.Job.Status != JobStatusCompleted {
		log.Info("eztranslate: ignoring job that is not completed", "job_id", data.Job.ID, "job_status", data.Job.Status)
		return nil, nil, nil
	}

	download, err := p.client.DownloadTranslation(ctx, data.Document.ID, lang)
	if err != nil {
		return collection, nil, fmt.Errorf("failed to download %s translation of %s: %w", lang, collection.Value, err)
	}
	if download.JobStatus != "" && download.JobStatus != JobStatusCompleted {
		log.Info("eztranslate: ignoring job that is no longer completed", "job_id", data.Job.ID, "job_status", download.JobStatus)
		return nil, nil, nil
	}

	file := map[string]json.RawMessage{}
	if err := json.Unmarshal(download.Content, &file); err != nil {
		return collection, nil, fmt.Errorf("eztranslate: failed to decode %s translation of %s: %w", lang, collection.Value, err)
	}

	out := make([]common.TranslationData, 0, len(file))
	for id, value := range file {
		out = append(out, common.TranslationData{ID: id, Value: value, Language: lang})
	}

	log.Info("eztranslate: translations downloaded",
		"collection", collection.Value,
		"language", lang,
		"document_version", data.Document.Version,
		"count", len(out),
	)
	return collection, out, nil
}
