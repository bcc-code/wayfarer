package eztranslate

import (
	"fmt"
	"time"
)

// Page is the envelope of every list response.
type page[T any] struct {
	Data       []T     `json:"data"`
	NextCursor *string `json:"next_cursor"`
}

// Project is the subset of the EZTranslate project we use.
type Project struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	SourceLang        string   `json:"source_lang"`
	TargetLangs       []string `json:"target_langs"`
	Status            string   `json:"status"`
	IntegrationAccess *string  `json:"integration_access"`
}

// CanUpload reports whether the integration may upload documents to the project.
func (p Project) CanUpload() bool {
	return p.IntegrationAccess != nil && (*p.IntegrationAccess == "upload" || *p.IntegrationAccess == "owner")
}

// Translation is one target language of a document.
type Translation struct {
	TargetLang     string `json:"target_lang"`
	JobID          string `json:"job_id"`
	Status         string `json:"status"`
	PipelineStatus string `json:"pipeline_status"`
}

// Document is one uploaded file.
type Document struct {
	ID           string        `json:"id"`
	ProjectID    string        `json:"project_id"`
	Filename     string        `json:"filename"`
	Title        *string       `json:"title"`
	ExternalID   *string       `json:"external_id"`
	Status       string        `json:"status"`
	Version      int           `json:"version"`
	Translations []Translation `json:"translations"`
}

// Webhook is a registered webhook.
type Webhook struct {
	ID            string   `json:"id"`
	CallbackURL   string   `json:"callback_url"`
	Events        []string `json:"events"`
	ProjectID     *string  `json:"project_id"`
	Status        string   `json:"status"`
	Description   *string  `json:"description,omitempty"`
	SigningSecret string   `json:"signing_secret,omitempty"`
}

// WebhookInput is the body of POST/PUT /webhooks.
type WebhookInput struct {
	CallbackURL string   `json:"callback_url"`
	Events      []string `json:"events"`
	ProjectID   *string  `json:"project_id,omitempty"`
	Status      string   `json:"status,omitempty"`
	Description *string  `json:"description,omitempty"`
}

// WebhookDelivery is the result of a test or a delivery listing.
type WebhookDelivery struct {
	ID             string  `json:"id"`
	EventID        string  `json:"event_id"`
	EventType      string  `json:"event_type"`
	Status         string  `json:"status"`
	ResponseStatus *int    `json:"response_status"`
	Error          *string `json:"error"`
}

// JobStatusCompleted is the status of a job whose whole workflow (every step) is done.
const JobStatusCompleted = "completed"

// Event types we care about.
const (
	EventJobCompleted = "job.completed"
	EventWebhookTest  = "webhook.test"
)

// webhookEvent is the envelope of every webhook delivery.
type webhookEvent struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	CreatedAt time.Time `json:"created_at"`
	Data      jobEvent  `json:"data"`
}

// jobEvent is the data of job.completed / job.translated.
type jobEvent struct {
	Job struct {
		ID         string `json:"id"`
		SourceLang string `json:"source_lang"`
		TargetLang string `json:"target_lang"`
		FileName   string `json:"file_name"`
		Status     string `json:"status"`
		Completion int    `json:"completion"`
	} `json:"job"`
	Document struct {
		ID         string  `json:"id"`
		ExternalID *string `json:"external_id"`
		Version    int     `json:"version"`
	} `json:"document"`
	Project struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"project"`
}

// APIError is an application/problem+json error returned by the API.
type APIError struct {
	Status   int                 `json:"status"`
	Code     string              `json:"code"`
	Title    string              `json:"title"`
	Detail   string              `json:"detail"`
	Errors   map[string][]string `json:"errors,omitempty"`
	Document string              `json:"document_id,omitempty"` // set on external_id_taken
}

func (e *APIError) Error() string {
	msg := e.Detail
	if msg == "" {
		msg = e.Title
	}
	return fmt.Sprintf("eztranslate: %d %s: %s", e.Status, e.Code, msg)
}

// Error codes we handle explicitly.
const (
	CodeTranslationInProgress = "translation_in_progress"
	CodeExternalIDTaken       = "external_id_taken"
	CodeUnauthenticated       = "unauthenticated"
)
