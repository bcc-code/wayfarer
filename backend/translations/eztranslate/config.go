// Package eztranslate implements a translations provider backed by the
// EZTranslate API (https://eztranslate.org/docs/api).
package eztranslate

const (
	DefaultBaseURL          = "https://api.eztranslate.org/v1"
	DefaultTokenURL         = "https://api.eztranslate.org/oauth/token"
	DefaultExternalIDPrefix = "wayfarer"

	// DefaultScopes are the scopes the integration needs for export, import and webhook setup.
	DefaultScopes = "projects:read jobs:read files:read documents:write webhooks:read webhooks:write"
)

// Config holds the EZTranslate client configuration.
type Config struct {
	BaseURL      string // API base URL, e.g. https://api.eztranslate.org/v1
	TokenURL     string // OAuth token endpoint
	ClientID     string // Integration client ID
	ClientSecret string // Integration client secret
	Scopes       string // Space separated OAuth scopes; DefaultScopes if empty

	ProjectID     string // EZTranslate project id (prj_...)
	WebhookSecret string // Signing secret of the registered webhook (whsec_...)

	// ExternalIDPrefix namespaces our documents inside the project
	// (e.g. "wayfarer" → "wayfarer:quizzes"), so several environments can share one project.
	ExternalIDPrefix string

	Debug bool
}

func (c Config) withDefaults() Config {
	if c.BaseURL == "" {
		c.BaseURL = DefaultBaseURL
	}
	if c.TokenURL == "" {
		c.TokenURL = DefaultTokenURL
	}
	if c.Scopes == "" {
		c.Scopes = DefaultScopes
	}
	if c.ExternalIDPrefix == "" {
		c.ExternalIDPrefix = DefaultExternalIDPrefix
	}
	return c
}
