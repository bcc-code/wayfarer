package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
// All environment variables are loaded once at startup
type Config struct {
	Server       ServerConfig
	Database     DatabaseConfig
	JWT          JWTConfig
	APIKey       APIKeyConfig
	Log          LogConfig
	Members      MembersConfig
	Auth0        Auth0Config
	OTEL         OTELConfig
	SSF          SSFConfig
	S3           S3Config
	VAPID        VAPIDConfig
	Phrase       PhraseConfig
	EZTranslate  EZTranslateConfig
	Translations TranslationsConfig
	Plugin       PluginConfig
	Firebase     FirebaseConfig
	Resend       ResendConfig
	Jobs         JobsConfig
	Settings     SettingsConfig
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Host            string
	Port            int
	Environment     string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	StaticFilesPath string // Path to frontend static files (empty to disable)

	// ProjectImportMaxBytes caps the size of an uploaded project bundle
	// (POST /api/admin/projects/import).
	ProjectImportMaxBytes int64

	// TLSCertFile/TLSKeyFile: when both set, the server terminates TLS itself
	// (ListenAndServeTLS) instead of expecting a fronting proxy.
	TLSCertFile string
	TLSKeyFile  string

	// TLSAutoDomains: when non-empty, the server terminates TLS with ACME
	// (Let's Encrypt) certificates for these domains, issued and renewed
	// automatically (internal/autotls). Takes precedence over
	// TLSCertFile/TLSKeyFile. The listener must be reachable on port 443
	// for tls-alpn-01 challenges. TLSAutoCacheDir persists certificates
	// across restarts (required); TLSAutoEmail receives CA expiry notices
	// (optional). TLSAutoHTTPAddr, when set (e.g. ":80"), serves http-01
	// challenges and redirects everything else to HTTPS.
	TLSAutoDomains  []string
	TLSAutoCacheDir string
	TLSAutoEmail    string
	TLSAutoHTTPAddr string

	// ReusePort: bind the listener with SO_REUSEPORT so a second instance
	// (blue/green deploy) can bind the same port concurrently; the kernel
	// splits new connections between them during the overlap.
	ReusePort bool
	// AdminAddr: when set (e.g. 127.0.0.1:9441), serves /health with a real
	// DB ping on a private per-instance listener — the deploy health gate;
	// the shared public port can't target one instance during an overlap.
	AdminAddr string

	// HTTPStatsFile, when non-empty, enables periodic JSONL dumps of the
	// aggregated per-route HTTP stats (the /metrics/http snapshot) to disk.
	HTTPStatsFile     string
	HTTPStatsInterval time.Duration
}

// DatabaseConfig holds database connection configuration
type DatabaseConfig struct {
	URL                string
	MaxOpenConns       int
	MaxIdleConns       int
	ConnMaxLifetime    time.Duration
	ConnMaxIdleTime    time.Duration
	LogQueries         bool // Enable query logging for debugging
	LoaderBatchTimeout time.Duration
}

// JWTConfig holds JWT authentication configuration
type JWTConfig struct {
	Secret string
	// PreviousSecret is still accepted for verification (selected by the
	// token's kid) so JWT_SECRET can be rotated without logging users out.
	PreviousSecret    string
	Issuer            string
	AccessTokenTTL    time.Duration // Lifetime of Wayfarer access tokens
	RefreshTokenTTL   time.Duration // Sliding lifetime of refresh tokens
	Auth0Audience     string        // Expected aud of login.bcc.no tokens (empty = not checked)
	BrunstadTVJWKSURL string
	BrunstadTVIssuer  string
	Auth0JWKSURL      string
	Auth0Issuer       string
	// Auth0LoadtestKey: RSA private key (PEM or base64 PEM) used by
	// cmd/loadtest/tokengen to sign simulated Auth0 tokens. When set, the
	// server derives the matching JWKS and serves it at GET /jwks.json, and
	// tolerates a failed boot-time fetch of Auth0JWKSURL — so Auth0JWKSURL
	// can point at the server itself. Load-test only; never set in production.
	Auth0LoadtestKey string
	// RevokedUsers is the emergency kill switch (AUTH_REVOKED_USERS). Maps a
	// user ID to a cutoff: tokens issued before it are rejected. A zero
	// cutoff rejects every token for that user. Normally empty.
	RevokedUsers map[string]time.Time
	// Blocklist rejects every token of the users it contains, at runtime
	// (erased users, see services/gdpr.ErasedUsers). Nil means none.
	Blocklist UserBlocklist
}

// UserBlocklist reports users whose tokens are no longer accepted.
type UserBlocklist interface {
	Contains(userID string) bool
}

// IsRevoked reports whether a token for userID issued at issuedAt is blocked
// by the emergency revocation list. It is on the per-request path, so it is
// a single map lookup.
func (c JWTConfig) IsRevoked(userID string, issuedAt time.Time) bool {
	if c.Blocklist != nil && c.Blocklist.Contains(userID) {
		return true
	}
	cutoff, ok := c.RevokedUsers[userID]
	if !ok {
		return false
	}
	return cutoff.IsZero() || issuedAt.Before(cutoff)
}

// APIKeyConfig holds API key authentication configuration for external systems
type APIKeyConfig struct {
	Keys map[string]string // map[source_identifier]api_key
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level  string // debug, info, warn, error
	Format string // json, text

	// Export ships logs asynchronously to a VictoriaLogs-compatible NDJSON
	// endpoint (VictoriaLogs /insert/jsonline or a local Vector agent).
	// Best effort: records are dropped rather than slowing the app down.
	ExportEnabled        bool
	ExportURL            string
	ExportLevel          string        // minimum exported level (default info)
	ExportBufferSize     int           // queued records before dropping
	ExportBatchSize      int           // records per POST
	ExportFlushInterval  time.Duration // max wait before a partial batch is sent
	ExportInstance       string        // e.g. blue/green; becomes the "instance" field
	AccessLogSampleRatio float64       // fraction of requests exported as access log lines (0 = off)
}

// MembersConfig holds BCC Members API configuration
type MembersConfig struct {
	Domain string // Members API domain
}

// Auth0Config holds Auth0 client credentials configuration
type Auth0Config struct {
	Domain       string // Auth0 domain
	ClientID     string // Auth0 client ID
	ClientSecret string // Auth0 client secret
}

// OTELConfig holds OpenTelemetry configuration
type OTELConfig struct {
	Enabled          bool    // Enable/disable tracing
	ServiceName      string  // Service name for traces
	ServiceVersion   string  // Service version
	ExporterEndpoint string  // OTLP exporter endpoint (e.g., "localhost:4317")
	ExporterInsecure bool    // Use insecure connection (no TLS)
	SamplingRatio    float64 // Sampling ratio (0.0 to 1.0)
}

// SSFConfig holds SSF API configuration
type SSFConfig struct {
	BaseURL   string        // SSF API base URL
	APIKey    string        // Bearer token for authentication
	DebugMode bool          // Enable verbose request/response logging
	Timeout   time.Duration // Request timeout
	SyncKey   string        // Static key for sync endpoint authentication
}

// S3Config holds AWS S3 configuration for file uploads
type S3Config struct {
	Bucket          string // S3 bucket name
	Region          string // AWS region
	AccessKeyID     string // AWS access key ID
	SecretAccessKey string // AWS secret access key
	PublicBaseURL   string // Public base URL for uploaded files
}

// VAPIDConfig holds VAPID keys for web push notifications
type VAPIDConfig struct {
	PublicKey  string // VAPID public key (base64 URL-safe)
	PrivateKey string // VAPID private key (base64 URL-safe)
	Subject    string // Contact email (mailto:admin@example.com)
}

// PhraseConfig holds Phrase TMS (Translation Management System) configuration
type PhraseConfig struct {
	Enabled     bool     // Enable/disable Phrase integration
	BaseURL     string   // Phrase API base URL
	Username    string   // Phrase username for authentication
	Password    string   // Phrase password for authentication
	ProjectUID  string   // Phrase project UID (separate project for Wayfarer)
	CallbackURL string   // Webhook callback URL for completed translations
	UserUID     string   // Phrase user UID for notifications
	Debug       bool     // Enable verbose request/response logging
	Languages   []string // Target languages for translation (configurable list)
	ExportKey   string   // Static key for export endpoint authentication (like SSF.SyncKey)
}

// EZTranslateConfig holds EZTranslate (translation management) configuration
type EZTranslateConfig struct {
	Enabled          bool     // Enable/disable EZTranslate integration
	BaseURL          string   // API base URL
	TokenURL         string   // OAuth token endpoint
	ClientID         string   // Integration client ID
	ClientSecret     string   // Integration client secret
	ProjectID        string   // EZTranslate project id (prj_...)
	ProjectName      string   // Project name used by the setup command to find the project
	WebhookSecret    string   // Webhook signing secret override (whsec_...); normally read from the settings table
	CallbackURL      string   // Public webhook URL, used by the setup command
	ExternalIDPrefix string   // Prefix of document external ids, e.g. "wayfarer" → "wayfarer:quizzes"
	Debug            bool     // Enable verbose request/response logging
	Languages        []string // Target languages for translation
}

// TranslationsConfig holds provider-independent translation settings
type TranslationsConfig struct {
	Provider string // Provider used by the export endpoints: "phrase" or "eztranslate"
}

// PluginConfig holds configuration for plugins
type PluginConfig struct {
	TeamsSecretKey         string // Secret key for teams webhook signature verification
	TeamsRenameChallengeID string // Challenge ID to complete when a team renames (empty = disabled)
	SSFAchievementID       string // Achievement whose content items earn SSF deadline bonus points (empty = disabled)
	SSFSecretKey           string // Secret key for SSF webhook signature verification
	ExcaliburSecretKey     string // Secret key for Excalibur JWT token signing (empty = endpoint disabled)
	ExcaliburBaseURL       string // Base URL for Excalibur user login (e.g., https://dev.excalibur.bcc.media)
}

// FirebaseConfig holds Firebase Admin SDK configuration
type FirebaseConfig struct {
	ServiceAccountJSON string // Path to service account JSON file or base64-encoded JSON content
	DatabaseName       string // Firestore database name (default: "(default)")
}

// ResendConfig holds Resend email service configuration
type ResendConfig struct {
	APIKey         string // Resend API key for sending emails
	AdminBaseURL   string // Base URL for admin panel links (e.g., "https://admin.example.com")
	SSFTicketEmail string // Email address for SSF ticket forwarding
}

// JobsConfig controls how bulk jobs are executed
type JobsConfig struct {
	// Sync runs bulk jobs inside the request that created them instead of in a
	// background goroutine. Defaults to true on Cloud Run: services (K_SERVICE)
	// throttle CPU once a response has been sent, and jobs (CLOUD_RUN_JOB) kill
	// leftover goroutines when the process exits.
	Sync bool
}

// SettingsConfig controls how much authority the `settings` table has over the
// environment.
type SettingsConfig struct {
	// OverrideEnv lets rows in the settings table win over the environment
	// variables they shadow. Off by default: a bad row reaches every instance
	// at once, including one that is only being rolled out, so the override is
	// opted into per deployment rather than assumed.
	OverrideEnv bool
}

// Load reads all environment variables and returns a Config struct
// This should be called once at application startup
func Load() (*Config, error) {
	// Load .env file if it exists (ignore error if file doesn't exist)
	_ = godotenv.Load()

	// A zero or negative batch timeout gives every dataloader batch an already
	// expired context, which fails every load that misses the cache.
	loaderBatchTimeout, err := getEnvAsPositiveDuration("DATALOADER_BATCH_TIMEOUT", 10*time.Second)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Server: ServerConfig{
			Host:                  getEnv("SERVER_HOST", "0.0.0.0"),
			Port:                  getEnvAsInt("SERVER_PORT", 8080),
			Environment:           getEnv("ENVIRONMENT", "development"),
			ReadTimeout:           getEnvAsDuration("SERVER_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:          getEnvAsDuration("SERVER_WRITE_TIMEOUT", 5*time.Minute),
			IdleTimeout:           getEnvAsDuration("SERVER_IDLE_TIMEOUT", 120*time.Second),
			StaticFilesPath:       getEnv("STATIC_FILES_PATH", ""),
			ProjectImportMaxBytes: int64(getEnvAsInt("PROJECT_IMPORT_MAX_BYTES", 500*1024*1024)),
			TLSCertFile:           getEnv("TLS_CERT_FILE", ""),
			TLSKeyFile:            getEnv("TLS_KEY_FILE", ""),
			TLSAutoDomains:        splitNonEmpty(getEnv("TLS_AUTO_DOMAINS", ""), ","),
			TLSAutoCacheDir:       getEnv("TLS_AUTO_CACHE_DIR", "/var/lib/wayfarer/autocert"),
			TLSAutoEmail:          getEnv("TLS_AUTO_EMAIL", ""),
			TLSAutoHTTPAddr:       getEnv("TLS_AUTO_HTTP_ADDR", ""),
			ReusePort:             getEnvAsBool("SERVER_REUSEPORT", false),
			AdminAddr:             getEnv("ADMIN_ADDR", ""),

			HTTPStatsFile:     getEnv("HTTP_STATS_FILE", ""),
			HTTPStatsInterval: getEnvAsDuration("HTTP_STATS_INTERVAL", time.Minute),
		},
		Settings: SettingsConfig{
			OverrideEnv: getEnvAsBool("SETTINGS_OVERRIDE_ENV", false),
		},
		Database: DatabaseConfig{
			URL:                getEnv("DATABASE_URL", ""),
			MaxOpenConns:       getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:       getEnvAsInt("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime:    getEnvAsDuration("DB_CONN_MAX_LIFETIME", 10*time.Minute),
			ConnMaxIdleTime:    getEnvAsDuration("DB_CONN_MAX_IDLE_TIME", 1*time.Minute),
			LogQueries:         getEnvAsBool("DB_LOG_QUERIES", false),
			LoaderBatchTimeout: loaderBatchTimeout,
		},
		JWT: JWTConfig{
			Secret:            getEnv("JWT_SECRET", ""),
			PreviousSecret:    getEnv("JWT_SECRET_PREVIOUS", ""),
			Issuer:            getEnv("JWT_ISSUER", "wayfarer"),
			AccessTokenTTL:    getEnvAsDuration("JWT_ACCESS_TOKEN_TTL", 7*24*time.Hour),
			RefreshTokenTTL:   getEnvAsDuration("JWT_REFRESH_TOKEN_TTL", 183*24*time.Hour),
			Auth0Audience:     getEnv("AUTH0_AUDIENCE", ""),
			RevokedUsers:      parseRevokedUsers(getEnv("AUTH_REVOKED_USERS", "")),
			BrunstadTVJWKSURL: getEnv("BRUNSTAD_TV_JWKS_URL", "https://api.brunstad.tv/.well-known/jwks.json"),
			BrunstadTVIssuer:  getEnv("BRUNSTAD_TV_JWT_ISSUER", "https://api.brunstad.tv/"),
			Auth0JWKSURL:      getEnv("AUTH0_JWKS_URL", "https://login.bcc.no/.well-known/jwks.json"),
			Auth0Issuer:       getEnv("AUTH0_JWT_ISSUER", "https://login.bcc.no/"),
			Auth0LoadtestKey:  getEnv("AUTH0_LOADTEST_PRIVATE_KEY", ""),
		},
		APIKey: APIKeyConfig{
			Keys: parseAPIKeys(getEnv("EXTERNAL_API_KEYS", "")),
		},
		Log: LogConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),

			ExportEnabled:        getEnvAsBool("LOG_EXPORT_ENABLED", false),
			ExportURL:            getEnv("LOG_EXPORT_URL", ""),
			ExportLevel:          getEnv("LOG_EXPORT_LEVEL", "info"),
			ExportBufferSize:     getEnvAsInt("LOG_EXPORT_BUFFER_SIZE", 10000),
			ExportBatchSize:      getEnvAsInt("LOG_EXPORT_BATCH_SIZE", 1000),
			ExportFlushInterval:  getEnvAsDuration("LOG_EXPORT_FLUSH_INTERVAL", 2*time.Second),
			ExportInstance:       getEnv("LOG_EXPORT_INSTANCE", ""),
			AccessLogSampleRatio: getEnvAsFloat("LOG_ACCESS_SAMPLE_RATIO", 0),
		},
		Members: MembersConfig{
			Domain: getEnv("MEMBERS_API_DOMAIN", ""),
		},
		Auth0: Auth0Config{
			Domain:       getEnv("AUTH0_DOMAIN", ""),
			ClientID:     getEnv("AUTH0_CLIENT_ID", ""),
			ClientSecret: getEnv("AUTH0_CLIENT_SECRET", ""),
		},
		OTEL: OTELConfig{
			Enabled:          getEnvAsBool("OTEL_ENABLED", false),
			ServiceName:      getEnv("OTEL_SERVICE_NAME", "wayfarer-backend"),
			ServiceVersion:   getEnv("OTEL_SERVICE_VERSION", "dev"),
			ExporterEndpoint: getEnv("OTEL_EXPORTER_ENDPOINT", "localhost:4317"),
			ExporterInsecure: getEnvAsBool("OTEL_EXPORTER_INSECURE", true),
			SamplingRatio:    getEnvAsFloat("OTEL_SAMPLING_RATIO", 1.0),
		},
		SSF: SSFConfig{
			BaseURL:   getEnv("SSF_API_BASE_URL", "https://api.sssf.life"),
			APIKey:    getEnv("SSF_API_KEY", ""),
			DebugMode: getEnvAsBool("SSF_DEBUG_MODE", false),
			Timeout:   getEnvAsDuration("SSF_API_TIMEOUT", 10*time.Second),
			SyncKey:   getEnv("SSF_SYNC_KEY", ""),
		},
		S3: S3Config{
			Bucket:          getEnv("AWS_S3_BUCKET", ""),
			Region:          getEnv("AWS_S3_REGION", "us-east-1"),
			AccessKeyID:     getEnv("AWS_S3_ACCESS_KEY_ID", ""),
			SecretAccessKey: getEnv("AWS_S3_SECRET_ACCESS_KEY", ""),
			PublicBaseURL:   getEnv("AWS_S3_PUBLIC_BASE_URL", ""),
		},
		VAPID: VAPIDConfig{
			PublicKey:  getEnv("VAPID_PUBLIC_KEY", ""),
			PrivateKey: getEnv("VAPID_PRIVATE_KEY", ""),
			Subject:    getEnv("VAPID_SUBJECT", ""),
		},
		Phrase: PhraseConfig{
			Enabled:     getEnvAsBool("PHRASE_ENABLED", false),
			BaseURL:     getEnv("PHRASE_BASE_URL", "https://cloud.memsource.com/web/api2"),
			Username:    getEnv("PHRASE_USERNAME", ""),
			Password:    getEnv("PHRASE_PASSWORD", ""),
			ProjectUID:  getEnv("PHRASE_PROJECT_UID", ""),
			CallbackURL: getEnv("PHRASE_CALLBACK_URL", ""),
			UserUID:     getEnv("PHRASE_USER_UID", ""),
			Debug:       getEnvAsBool("PHRASE_DEBUG", false),
			Languages:   parseLanguages(getEnv("PHRASE_TARGET_LANGUAGES", "da,de,en,fr,fi,hu,it,nl,pl,pt,ro,es,ru")),
			ExportKey:   getEnv("TRANSLATIONS_EXPORT_KEY", ""),
		},
		EZTranslate: EZTranslateConfig{
			Enabled:          getEnvAsBool("EZTRANSLATE_ENABLED", false),
			BaseURL:          getEnv("EZTRANSLATE_BASE_URL", "https://api.eztranslate.org/v1"),
			TokenURL:         getEnv("EZTRANSLATE_TOKEN_URL", "https://api.eztranslate.org/oauth/token"),
			ClientID:         getEnv("EZTRANSLATE_CLIENT_ID", ""),
			ClientSecret:     getEnv("EZTRANSLATE_CLIENT_SECRET", ""),
			ProjectID:        getEnv("EZTRANSLATE_PROJECT_ID", ""),
			ProjectName:      getEnv("EZTRANSLATE_PROJECT_NAME", "Wayfarer"),
			WebhookSecret:    getEnv("EZTRANSLATE_WEBHOOK_SECRET", ""),
			CallbackURL:      getEnv("EZTRANSLATE_CALLBACK_URL", ""),
			ExternalIDPrefix: getEnv("EZTRANSLATE_EXTERNAL_ID_PREFIX", "wayfarer"),
			Debug:            getEnvAsBool("EZTRANSLATE_DEBUG", false),
			Languages:        parseLanguages(getEnv("EZTRANSLATE_TARGET_LANGUAGES", getEnv("PHRASE_TARGET_LANGUAGES", "da,de,en,fr,fi,hu,it,nl,pl,pt,ro,es,ru"))),
		},
		Translations: TranslationsConfig{
			Provider: strings.ToLower(getEnv("TRANSLATIONS_PROVIDER", "phrase")),
		},
		Plugin: PluginConfig{
			// The old Ladder to Heaven names still work, so existing deployments keep the feature
			TeamsSecretKey:         getEnv("PLUGIN_TEAMS_SECRET_KEY", getEnv("PLUGIN_LADDER_TO_HEAVEN_SECRET_KEY", "")),
			TeamsRenameChallengeID: getEnv("PLUGIN_TEAMS_RENAME_CHALLENGE_ID", getEnv("PLUGIN_LADDER_TO_HEAVEN_TEAM_RENAME_CHALLENGE_ID", "")),
			// The old Ladder to Heaven names still work, so existing deployments keep the feature
			SSFAchievementID:   getEnv("PLUGIN_SSF_ACHIEVEMENT_ID", getEnv("PLUGIN_LADDER_TO_HEAVEN_ACHIEVEMENT_ID", "")),
			SSFSecretKey:       getEnv("PLUGIN_SSF_SECRET_KEY", getEnv("PLUGIN_LADDER_TO_HEAVEN_SECRET_KEY", "")),
			ExcaliburSecretKey: getEnv("PLUGIN_EXCALIBUR_SECRET_KEY", getEnv("PLUGIN_LADDER_TO_HEAVEN_CRYPTEX_SECRET_KEY", "")),
			ExcaliburBaseURL:   getEnv("PLUGIN_EXCALIBUR_BASE_URL", getEnv("PLUGIN_LADDER_TO_HEAVEN_EXCALIBUR_BASE_URL", "")),
		},
		Firebase: FirebaseConfig{
			ServiceAccountJSON: getEnv("FIREBASE_SERVICE_ACCOUNT", ""),
			DatabaseName:       getEnv("FIREBASE_DATABASE_NAME", "(default)"),
		},
		Resend: ResendConfig{
			APIKey:         getEnv("RESEND_API_KEY", ""),
			AdminBaseURL:   getEnv("ADMIN_BASE_URL", ""),
			SSFTicketEmail: getEnv("SSF_TICKET_EMAIL", ""),
		},
		Jobs: JobsConfig{
			Sync: getEnvAsBool("BULK_JOBS_SYNC", isCloudRun()),
		},
	}

	// Validate required fields
	if cfg.Database.URL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	return cfg, nil
}

// Helper functions to read environment variables with defaults

// splitNonEmpty splits s by sep, trims whitespace, and drops empty entries.
func splitNonEmpty(s, sep string) []string {
	var out []string
	for _, part := range strings.Split(s, sep) {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// getEnvAsPositiveDuration is like getEnvAsDuration, but returns an error for
// a value that does not parse or is not greater than zero instead of falling
// back to the default.
func getEnvAsPositiveDuration(key string, defaultValue time.Duration) (time.Duration, error) {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue, nil
	}
	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid duration %q: %w", key, valueStr, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero, got %q", key, valueStr)
	}
	return value, nil
}

// isCloudRun reports whether we're running on Cloud Run, either as a service
// (K_SERVICE) or as a job (CLOUD_RUN_JOB).
func isCloudRun() bool {
	return os.Getenv("K_SERVICE") != "" || os.Getenv("CLOUD_RUN_JOB") != ""
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func getEnvAsFloat(key string, defaultValue float64) float64 {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return defaultValue
	}
	return value
}

// parseAPIKeys parses API keys from environment variable format
// Format: "source1:key1,source2:key2,source3:key3"
// Returns a map of source identifier to API key
func parseAPIKeys(value string) map[string]string {
	keys := make(map[string]string)
	if value == "" {
		return keys
	}

	pairs := strings.Split(value, ",")
	for _, pair := range pairs {
		parts := strings.SplitN(strings.TrimSpace(pair), ":", 2)
		if len(parts) == 2 {
			source := strings.TrimSpace(parts[0])
			key := strings.TrimSpace(parts[1])
			if source != "" && key != "" {
				keys[source] = key
			}
		}
	}

	return keys
}

// parseRevokedUsers parses the emergency revocation list.
// Format: "US01...:2026-10-01T12:00:00Z,US01..." (the cutoff is optional).
// An entry whose cutoff can't be parsed blocks the user entirely, so a typo
// never silently lets a revoked user through.
func parseRevokedUsers(value string) map[string]time.Time {
	revoked := make(map[string]time.Time)
	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		userID, cutoffStr, hasCutoff := strings.Cut(entry, ":")
		userID = strings.TrimSpace(userID)
		if userID == "" {
			continue
		}
		var cutoff time.Time
		if hasCutoff {
			if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(cutoffStr)); err == nil {
				cutoff = parsed
			} else {
				fmt.Fprintf(os.Stderr, "config: invalid cutoff in AUTH_REVOKED_USERS for %s, blocking all tokens: %v\n", userID, err)
			}
		}
		revoked[userID] = cutoff
	}
	return revoked
}

// parseLanguages parses comma-separated language codes
// Format: "da,de,en,fr"
// Returns a slice of language codes
func parseLanguages(value string) []string {
	if value == "" {
		return []string{}
	}
	parts := strings.Split(value, ",")
	languages := make([]string, 0, len(parts))
	for _, part := range parts {
		if lang := strings.TrimSpace(part); lang != "" {
			languages = append(languages, lang)
		}
	}
	return languages
}
