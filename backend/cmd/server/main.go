package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/MicahParks/jwkset"
	"github.com/MicahParks/keyfunc/v3"
	"github.com/bcc-media/wayfarer/internal/auth0"
	"github.com/bcc-media/wayfarer/internal/autotls"
	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/config"
	"github.com/bcc-media/wayfarer/internal/database"
	"github.com/bcc-media/wayfarer/internal/firebase"
	"github.com/bcc-media/wayfarer/internal/graph/api"
	"github.com/bcc-media/wayfarer/internal/graph/directives"
	"github.com/bcc-media/wayfarer/internal/handlers"
	"github.com/bcc-media/wayfarer/internal/loaders"
	"github.com/bcc-media/wayfarer/internal/loadtestauth"
	"github.com/bcc-media/wayfarer/internal/logger"
	"github.com/bcc-media/wayfarer/internal/members"
	"github.com/bcc-media/wayfarer/internal/middleware"
	"github.com/bcc-media/wayfarer/internal/otel"
	"github.com/bcc-media/wayfarer/internal/plugins"
	"github.com/bcc-media/wayfarer/internal/plugins/excalibur"
	ssfplugin "github.com/bcc-media/wayfarer/internal/plugins/ssf"
	"github.com/bcc-media/wayfarer/internal/plugins/teams"
	"github.com/bcc-media/wayfarer/internal/reuseport"
	"github.com/bcc-media/wayfarer/internal/services"
	"github.com/bcc-media/wayfarer/internal/services/bulk"
	"github.com/bcc-media/wayfarer/internal/services/email"
	"github.com/bcc-media/wayfarer/internal/services/gdpr"
	"github.com/bcc-media/wayfarer/internal/services/projectbundle"
	"github.com/bcc-media/wayfarer/internal/services/push"
	"github.com/bcc-media/wayfarer/internal/services/webhooks"
	"github.com/bcc-media/wayfarer/internal/ssf"
	"github.com/bcc-media/wayfarer/internal/ulid"
	"github.com/bcc-media/wayfarer/translations"
	"github.com/bcc-media/wayfarer/translations/eztranslate"
	"github.com/bcc-media/wayfarer/translations/phrase"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/ravilushqa/otelgqlgen"
	"github.com/sony/gobreaker/v2"
	"github.com/vektah/gqlparser/v2/ast"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()

	// Before the logger, tracer and pool: each is configured from a value the
	// settings table can override, and db_log_queries is an input to building
	// the pool itself. Opt-in, because a row applies to an instance that is
	// still rolling out as much as to the ones already serving.
	var appliedOverrides []string
	if cfg.Settings.OverrideEnv {
		settingOverrides := config.LoadSettings(ctx, cfg.Database.URL)
		appliedOverrides = config.ApplySettings(cfg, settingOverrides)
	}

	// Initialize structured logger, optionally shipping to VictoriaLogs.
	var (
		lgr         *slog.Logger
		logExporter *logger.Exporter
	)
	if cfg.Log.ExportEnabled && cfg.Log.ExportURL != "" {
		lgr, logExporter = logger.NewWithExport(cfg.Server.Environment, logger.ParseLevel(cfg.Log.Level), logExportConfig(cfg))
	} else {
		lgr = logger.New(cfg.Server.Environment, logger.ParseLevel(cfg.Log.Level))
	}
	slog.SetDefault(lgr)
	if logExporter != nil {
		slog.Info("Log export enabled", "url", cfg.Log.ExportURL, "level", cfg.Log.ExportLevel)
	}

	if len(appliedOverrides) > 0 {
		slog.Info("Configuration overridden from settings table", "keys", appliedOverrides)
	}

	// Initialize OpenTelemetry tracer
	tracerProvider, err := otel.InitTracer(ctx, otel.Config{
		Enabled:          cfg.OTEL.Enabled,
		ServiceName:      cfg.OTEL.ServiceName,
		ServiceVersion:   cfg.OTEL.ServiceVersion,
		ExporterEndpoint: cfg.OTEL.ExporterEndpoint,
		ExporterInsecure: cfg.OTEL.ExporterInsecure,
		SamplingRatio:    cfg.OTEL.SamplingRatio,
	})
	if err != nil {
		slog.Error("Failed to initialize OpenTelemetry tracer", "error", err)
		os.Exit(1)
	}
	if tracerProvider != nil {
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := tracerProvider.Shutdown(shutdownCtx); err != nil {
				slog.Error("Failed to shutdown tracer provider", "error", err)
			}
		}()
	}

	// Run database migrations
	if err := database.Migrate(ctx, cfg.Database.URL); err != nil {
		slog.Error("Failed to run migrations", "error", err)
		os.Exit(1)
	}

	// Connect to database
	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("Connected to database successfully")

	// Initialize JWKS for Brunstad TV JWT validation
	// Use background context to avoid request context deadline issues
	jwks, err := keyfunc.NewDefaultCtx(ctx, []string{cfg.JWT.BrunstadTVJWKSURL})
	if err != nil {
		slog.Error("Failed to initialize Brunstad TV JWKS", "error", err)
		os.Exit(1)
	}
	slog.Info("Brunstad TV JWKS initialized successfully", "url", cfg.JWT.BrunstadTVJWKSURL)

	// Initialize JWKS for Auth0 (login.bcc.no) JWT validation
	// Use custom storage with SkipAll to handle X5T validation issues in Auth0's JWKS
	// Core security (RSA signature verification, expiration) is still enforced by JWT parsing
	auth0Options := jwkset.HTTPClientStorageOptions{
		Ctx: ctx,
		ValidateOptions: jwkset.JWKValidateOptions{
			SkipAll: true, // Skip JWK validation that fails with Auth0's X5T mismatch
		},
	}
	var loadtestJWKS []byte
	if cfg.JWT.Auth0LoadtestKey != "" {
		// Load-test mode: derive the JWKS from the shared load-test key and
		// serve it at /jwks.json ourselves, so the boot-time fetch of
		// Auth0JWKSURL may target this very process. Tolerate the failed
		// first fetch and refresh in the background; the keyfunc client also
		// re-fetches on an unknown kid.
		key, err := loadtestauth.ParsePrivateKey(cfg.JWT.Auth0LoadtestKey)
		if err != nil {
			slog.Error("Failed to parse AUTH0_LOADTEST_PRIVATE_KEY", "error", err)
			os.Exit(1)
		}
		loadtestJWKS, err = loadtestauth.BuildJWKS(&key.PublicKey)
		if err != nil {
			slog.Error("Failed to build load-test JWKS", "error", err)
			os.Exit(1)
		}
		auth0Options.NoErrorReturnFirstHTTPReq = true
		auth0Options.RefreshInterval = 30 * time.Second
	}
	auth0Storage, err := jwkset.NewStorageFromHTTP(cfg.JWT.Auth0JWKSURL, auth0Options)
	if err != nil {
		slog.Error("Failed to create Auth0 JWKS storage", "error", err)
		os.Exit(1)
	}
	auth0JWKS, err := keyfunc.New(keyfunc.Options{
		Ctx:     ctx,
		Storage: auth0Storage,
	})
	if err != nil {
		slog.Error("Failed to initialize Auth0 JWKS", "error", err)
		os.Exit(1)
	}
	slog.Info("Auth0 JWKS initialized successfully", "url", cfg.JWT.Auth0JWKSURL)

	// Initialize Auth0 client for Members API token management
	var membersClient *members.Client
	var maintenanceMembersClient *members.Client
	if cfg.Auth0.Domain != "" && cfg.Auth0.ClientID != "" && cfg.Members.Domain != "" {
		auth0Client := auth0.New(auth0.Config{
			Domain:       cfg.Auth0.Domain,
			ClientID:     cfg.Auth0.ClientID,
			ClientSecret: cfg.Auth0.ClientSecret,
		})

		// Create circuit breaker for Members API
		membersBreaker := gobreaker.NewCircuitBreaker[[]byte](gobreaker.Settings{
			Name:         "members-api",
			Timeout:      2 * time.Second,
			IsSuccessful: members.IsBreakerSuccess,
		})

		// Members API client for interactive paths (login, admin-triggered single-user resync)
		membersClient = members.New(
			members.Config{Domain: cfg.Members.Domain},
			auth0Client,
			membersBreaker,
		)

		// Isolated client + breaker for the batch maintenance sync, so its failures can't trip the breaker interactive logins depend on
		maintenanceMembersBreaker := gobreaker.NewCircuitBreaker[[]byte](gobreaker.Settings{
			Name:         "members-api-maintenance",
			Timeout:      2 * time.Second,
			IsSuccessful: members.IsBreakerSuccess,
		})
		maintenanceMembersClient = members.New(
			members.Config{Domain: cfg.Members.Domain},
			auth0Client,
			maintenanceMembersBreaker,
		)

		slog.Info("Members API clients initialized", "domain", cfg.Members.Domain)
	} else {
		slog.Warn("Members API client not initialized - missing configuration")
	}

	// Initialize SSF client and sync service
	var ssfClient *ssf.Client
	var ssfSyncService *ssf.SyncService
	if cfg.SSF.APIKey != "" {
		ssfClient = ssf.New(ssf.Config{
			BaseURL:   cfg.SSF.BaseURL,
			APIKey:    cfg.SSF.APIKey,
			DebugMode: cfg.SSF.DebugMode,
			Timeout:   cfg.SSF.Timeout,
		}, lgr)
		slog.Info("SSF API client initialized",
			"base_url", cfg.SSF.BaseURL,
			"debug_mode", cfg.SSF.DebugMode,
		)

		ssfSyncService = ssf.NewSyncService(ssfClient, db.Queries, db.Pool, lgr)
	} else {
		slog.Warn("SSF API client not initialized - missing API key")
	}

	// Initialize translations services (Phrase and EZTranslate can run side by side)
	var phraseTranslationsService *translations.Service
	if cfg.Phrase.Enabled && cfg.Phrase.ProjectUID != "" {
		phraseClient := phrase.NewClient(
			db.Queries,
			phrase.Config{
				BaseURL:     cfg.Phrase.BaseURL,
				Username:    cfg.Phrase.Username,
				Password:    cfg.Phrase.Password,
				ProjectUID:  cfg.Phrase.ProjectUID,
				CallbackURL: cfg.Phrase.CallbackURL,
				UserUID:     cfg.Phrase.UserUID,
				Debug:       cfg.Phrase.Debug,
			},
			cfg.Phrase.Languages,
		)
		phraseClient.SetDebug(cfg.Phrase.Debug)
		slog.Info("Phrase translation client initialized",
			"base_url", cfg.Phrase.BaseURL,
			"project_uid", cfg.Phrase.ProjectUID,
			"languages", cfg.Phrase.Languages,
		)

		phraseTranslationsService = translations.NewService(db.Queries, phraseClient)
	} else {
		slog.Warn("Phrase translations not initialized - not enabled or missing configuration")
	}

	var ezTranslationsService *translations.Service
	if cfg.EZTranslate.Enabled && cfg.EZTranslate.ProjectID != "" && cfg.EZTranslate.ClientID != "" {
		ezClient := eztranslate.NewClient(eztranslate.Config{
			BaseURL:          cfg.EZTranslate.BaseURL,
			TokenURL:         cfg.EZTranslate.TokenURL,
			ClientID:         cfg.EZTranslate.ClientID,
			ClientSecret:     cfg.EZTranslate.ClientSecret,
			ProjectID:        cfg.EZTranslate.ProjectID,
			WebhookSecret:    cfg.EZTranslate.WebhookSecret,
			ExternalIDPrefix: cfg.EZTranslate.ExternalIDPrefix,
			Debug:            cfg.EZTranslate.Debug,
		})
		ezTranslationsService = translations.NewService(db.Queries, eztranslate.NewProvider(ezClient, db.Queries, cfg.EZTranslate.Languages))
		slog.Info("EZTranslate translation client initialized",
			"base_url", cfg.EZTranslate.BaseURL,
			"project_id", cfg.EZTranslate.ProjectID,
			"languages", cfg.EZTranslate.Languages,
		)
		if cfg.EZTranslate.WebhookSecret == "" {
			if secret, err := eztranslate.LoadWebhookSecret(ctx, db.Queries); err != nil || secret == "" {
				slog.Warn("No EZTranslate webhook secret in settings or EZTRANSLATE_WEBHOOK_SECRET - run cmd/eztranslate-setup; webhooks are rejected until then", "error", err)
			}
		}
	} else {
		slog.Warn("EZTranslate translations not initialized - not enabled or missing configuration")
	}

	// The export endpoints send to the provider selected by TRANSLATIONS_PROVIDER
	var exportTranslationsService *translations.Service
	switch cfg.Translations.Provider {
	case "eztranslate":
		exportTranslationsService = ezTranslationsService
	case "phrase", "":
		exportTranslationsService = phraseTranslationsService
	default:
		slog.Error("Unknown TRANSLATIONS_PROVIDER, translation export disabled", "provider", cfg.Translations.Provider)
	}

	// Initialize cache with default configuration
	cacheInstance, err := cache.NewCacheWithRegistry(cache.DefaultConfig())
	if err != nil {
		slog.Error("Failed to initialize cache", "error", err)
		os.Exit(1)
	}
	defer cacheInstance.Close()
	slog.Info("Cache initialized", "default_ttl", "15m", "max_cost", "100MB")

	// Initialize DataLoaders (shared globally across all requests)
	// Dataloaders handle request batching while Ristretto cache handles data caching
	loaders.BatchTimeout = cfg.Database.LoaderBatchTimeout
	dataLoaders := loaders.NewLoaders(db, cacheInstance)
	slog.Info("DataLoaders initialized with Ristretto cache integration")

	// Initialize RoleService
	roleService := services.NewRoleService(db.Queries, cacheInstance)
	// Erased (GDPR) users: their access tokens are rejected at runtime. Set on
	// cfg.JWT before anything copies it (the session service, middleware).
	erasedUsers := gdpr.NewErasedUsers(db.Queries.ListErasedUserIDs)
	if err := erasedUsers.Reload(ctx); err != nil {
		slog.Error("Failed to load erased users", "error", err)
		os.Exit(1)
	}
	erasedUsersCtx, stopErasedUsers := context.WithCancel(ctx)
	defer stopErasedUsers()
	go erasedUsers.Run(erasedUsersCtx, time.Minute)
	cfg.JWT.Blocklist = erasedUsers

	authSessionService := services.NewAuthSessionService(db.Queries, roleService, cfg.JWT)
	if n := len(cfg.JWT.RevokedUsers); n > 0 {
		slog.Warn("Emergency token revocation list is active", "users", n)
	}
	slog.Info("RoleService initialized with caching")

	// Initialize LeaderboardService
	leaderboardService := services.NewLeaderboardService(db.Queries, cacheInstance, dataLoaders)
	slog.Info("LeaderboardService initialized with caching and loaders")

	// Initialize SettingsService
	settingsService, err := services.NewSettingsService(ctx, db.Queries, services.NewSettingsTxRunner(db.Pool, db.Queries), lgr, cfg.Settings.OverrideEnv)
	if err != nil {
		slog.Error("Failed to initialize SettingsService", "error", err)
		os.Exit(1)
	}
	defer settingsService.Stop()

	slog.Info("SettingsService initialized with background refresh")

	// Initialize S3 upload service
	s3Service, err := services.NewS3Service(cfg.S3)
	if err != nil {
		slog.Error("Failed to initialize S3 service", "error", err)
		os.Exit(1)
	}
	slog.Info("S3 service initialized", "bucket", cfg.S3.Bucket, "region", cfg.S3.Region)

	// Initialize push notification service
	var pushService *push.Service
	if cfg.VAPID.PublicKey != "" && cfg.VAPID.PrivateKey != "" {
		pushService = push.NewService(db.Queries, cfg.VAPID, lgr)
		slog.Info("Push notification service initialized")
	} else {
		slog.Warn("Push notification service not initialized - VAPID keys not configured")
	}

	// Initialize LanguageService
	languageService := services.NewLanguageService(db.Queries, cacheInstance, dataLoaders.UserByIDLoader, lgr)
	slog.Info("LanguageService initialized")

	// Initialize WebhookService
	webhookService := webhooks.NewService(db.Queries)
	slog.Info("WebhookService initialized")

	// Initialize Firebase service (optional)
	var firebaseService *firebase.Service
	if cfg.Firebase.ServiceAccountJSON != "" {
		var err error
		firebaseService, err = firebase.New(ctx, cfg.Firebase)
		if err != nil {
			slog.Error("Failed to initialize Firebase service", "error", err)
			os.Exit(1)
		}
		slog.Info("Firebase service initialized")
	} else {
		slog.Warn("Firebase service not initialized - missing configuration")
	}

	// Keep a Firebase custom token cached for every user in the current project.
	// Minting is a local RSA-2048 signature (~1ms of CPU); a spike of cold users
	// hitting firebaseToken at once turns that into thousands of signatures per
	// second — a CPU profile of the 10k-user quiz spike attributed ~25% of all
	// server CPU to it. Rotating in the background costs a handful of signatures
	// per second and makes the request path a cache hit.
	var tokenWarmer *services.FirebaseTokenWarmer
	if firebaseService != nil {
		tokenWarmer = services.NewFirebaseTokenWarmer(firebaseService, db.Queries, cacheInstance, settingsService)
		if tokenWarmer != nil {
			tokenWarmer.Start(ctx)
			defer tokenWarmer.Stop()
			slog.Info("Firebase token warmer started")
		}
	}

	// Leaderboard apply worker: drains the score-delta outbox filled by the
	// score_journal INSERT trigger (migration 00101) outside request
	// transactions. Replaces the synchronous 38-statement trigger fan-out.
	// Applied deltas drop the cached leaderboards, which were invalidated
	// when the scores were written but may have been re-read in between.
	leaderboardApplyWorker := services.NewLeaderboardApplyWorker(db.Queries, cacheInstance.InvalidateLeaderboardScores)
	leaderboardApplyWorker.Start(ctx)
	defer leaderboardApplyWorker.Stop()
	slog.Info("Leaderboard apply worker started")

	// Initialize Email service for feedback forwarding
	var emailService *email.Service
	if cfg.Resend.APIKey != "" {
		emailService = email.NewService(cfg.Resend.APIKey, cfg.Resend.AdminBaseURL, cfg.Resend.SSFTicketEmail)
		slog.Info("Email service initialized")
	} else {
		slog.Warn("Email service not configured - RESEND_API_KEY not set")
	}

	// Content achievement service (shared between auth and webhook handlers)
	contentAchievementService := &services.ContentAchievementService{
		DB:             db,
		Cache:          cacheInstance,
		PushService:    pushService,
		Loaders:        dataLoaders,
		WebhookService: webhookService,
	}

	// Church resolver (shared between auth and sync)
	churchResolver := &services.ChurchResolver{
		DB:            db,
		MembersClient: membersClient,
	}

	// Church resolver backed by the isolated maintenance Members client, for the same reason
	maintenanceChurchResolver := &services.ChurchResolver{
		DB:            db,
		MembersClient: maintenanceMembersClient,
	}

	// Member import service, backed by the isolated maintenance Members client since it
	// fetches in bulk (not concurrently) but still shouldn't share a breaker with logins
	memberImportService := &services.MemberImportService{
		DB:            db,
		MembersClient: maintenanceMembersClient,
	}

	// User sync service
	userSyncService := &services.UserSyncService{
		DB:                        db,
		Cache:                     cacheInstance,
		SSFClient:                 ssfClient,
		MembersClient:             membersClient,
		ChurchResolver:            churchResolver,
		ContentAchievementService: contentAchievementService,
	}

	// Initialize bulk operations service
	bulkService := bulk.NewService(
		db,
		cacheInstance,
		dataLoaders,
		pushService,
		firebaseService,
		cfg.Jobs.Sync,
		lgr,
		contentAchievementService,
	)
	slog.Info("Bulk operations service initialized", "sync_jobs", cfg.Jobs.Sync)

	// GDPR erasure. The Members lookup (name of people without a user row)
	// uses the isolated maintenance client; nil when Members is not configured.
	var gdprMembers gdpr.MemberLookup
	if maintenanceMembersClient != nil {
		gdprMembers = maintenanceMembersClient
	}
	gdprService := gdpr.NewService(db.Queries, gdpr.PgxTxRunner(db.Pool, db.Queries), gdprMembers)

	// Initialize GraphQL resolver
	apiResolver := &api.Resolver{
		DB:                 db,
		Loaders:            dataLoaders,
		Cache:              cacheInstance,
		RoleService:        roleService,
		LeaderboardService: leaderboardService,
		SettingsService:    settingsService,
		PushService:        pushService,
		WebhookService:     webhookService,
		FirebaseService:    firebaseService,
		EmailService:       emailService,
		UserSyncService:    userSyncService,
		BulkService:        bulkService,
		GdprService:        gdprService,
		ErasedUsers:        erasedUsers,
		InstanceID:         ulid.NewInstanceID(),
	}

	apiHandler := handler.New(api.NewExecutableSchema(api.Config{
		Resolvers: apiResolver,
		Directives: api.DirectiveRoot{
			RequireRole: directives.NewRequireRole(dataLoaders.RolesByUserLoader),
		},
	}))

	apiHandler.AddTransport(transport.Options{})
	apiHandler.AddTransport(transport.GET{})
	apiHandler.AddTransport(transport.POST{})
	apiHandler.Use(extension.Introspection{})
	apiHandler.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})
	// Whole-response cache for queries whose result is identical for every
	// caller (currently the current-project bootstrap query). 30s TTL bounds
	// staleness after admin edits.
	apiHandler.Use(api.ResponseCache{Cache: cacheInstance, TTL: 30 * time.Second})
	apiHandler.SetQueryCache(lru.New[*ast.QueryDocument](1000))
	if logExporter != nil {
		// Export-only: errored GraphQL responses go to VictoriaLogs, not stdout.
		apiHandler.Use(api.ErrorLogger{Logger: slog.New(logExporter.Handler())})
	}

	// Add OpenTelemetry tracing for GraphQL operations
	if cfg.OTEL.Enabled {
		apiHandler.Use(otelgqlgen.Middleware())
		slog.Info("OpenTelemetry GraphQL instrumentation enabled")
	}

	// Set up Gin router. In production, skip gin's per-request access logger:
	// it writes one line per request to stdout synchronously (release mode
	// does not disable it), which at load-test rates is thousands of journald
	// writes per second.
	var router *gin.Engine
	if cfg.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
		router = gin.New()
		router.Use(gin.Recovery())
	} else {
		router = gin.Default()
	}

	// Aggregated per-route request stats (served at /metrics/http) plus
	// error/slow-request logging — the production replacement for gin's
	// per-request access log.
	httpStats := middleware.NewHTTPStats()
	if logExporter != nil && cfg.Log.AccessLogSampleRatio > 0 {
		// Export-only: sampled access lines go to VictoriaLogs, never stdout.
		httpStats.AccessLog = slog.New(logExporter.Handler())
		httpStats.AccessLogSampleRatio = cfg.Log.AccessLogSampleRatio
		slog.Info("Sampled access log export enabled", "ratio", cfg.Log.AccessLogSampleRatio)
	}
	router.Use(httpStats.Middleware())
	if cfg.Server.HTTPStatsFile != "" {
		httpStats.StartDumper(ctx, cfg.Server.HTTPStatsFile, cfg.Server.HTTPStatsInterval)
		slog.Info("HTTP stats dumper enabled",
			"file", cfg.Server.HTTPStatsFile, "interval", cfg.Server.HTTPStatsInterval)
	}

	// Add OpenTelemetry middleware for HTTP tracing
	if cfg.OTEL.Enabled {
		router.Use(otelgin.Middleware(cfg.OTEL.ServiceName))
		slog.Info("OpenTelemetry HTTP instrumentation enabled")
	}

	// Configure CORS to allow all headers
	router.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*", "Authorization"},
		ExposeHeaders:    []string{"*"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	// Health check endpoint
	// TODO: Actually check things, like DB connection
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Aggregated HTTP request stats (counts, status classes, latency
	// percentiles per route since boot). Loopback-only: the route inventory
	// and traffic volumes are operational data, not public API — read it on
	// the host (curl localhost) or over an SSH tunnel.
	router.GET("/metrics/http", loopbackOnly, func(c *gin.Context) {
		c.JSON(http.StatusOK, httpStats.Snapshot())
	})

	// Log exporter counters (queued/sent/dropped/failed). Loopback-only.
	router.GET("/metrics/logexport", loopbackOnly, func(c *gin.Context) {
		if logExporter == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.JSON(http.StatusOK, logExporter.Stats())
	})

	// Cache hit/miss and eviction counters. Loopback-only.
	router.GET("/metrics/cache", loopbackOnly, func(c *gin.Context) {
		metrics := cacheInstance.Metrics()
		hits := metrics.Hits()
		misses := metrics.Misses()
		total := hits + misses

		var hitRate float64
		if total > 0 {
			hitRate = float64(hits) / float64(total)
		}

		c.JSON(http.StatusOK, gin.H{
			"hits":          hits,
			"misses":        misses,
			"total":         total,
			"hit_rate":      hitRate,
			"hit_rate_pct":  hitRate * 100,
			"cost_added":    metrics.CostAdded(),
			"cost_evicted":  metrics.CostEvicted(),
			"keys_added":    metrics.KeysAdded(),
			"keys_updated":  metrics.KeysUpdated(),
			"keys_evicted":  metrics.KeysEvicted(),
			"sets_dropped":  metrics.SetsDropped(),
			"sets_rejected": metrics.SetsRejected(),
		})
	})

	// Authentication token endpoint (no JWT middleware)
	authHandler := &handlers.AuthHandler{
		DB:                        db,
		Cfg:                       cfg,
		JWKS:                      jwks,
		Auth0JWKS:                 auth0JWKS,
		MembersClient:             membersClient,
		RoleService:               roleService,
		ContentAchievementService: contentAchievementService,
		ChurchResolver:            churchResolver,
		UserSyncService:           userSyncService,
		SessionService:            authSessionService,
	}
	router.GET("/token", authHandler.Callback)
	authGroup := router.Group("/auth", middleware.MaxBodyBytes(handlers.AuthRequestBodyLimit))
	{
		authGroup.POST("/exchange", authHandler.Exchange)
		authGroup.POST("/refresh", authHandler.Refresh)
		authGroup.POST("/logout", authHandler.Logout)
	}

	// Load-test only: serve the simulated-Auth0 JWKS derived from
	// AUTH0_LOADTEST_PRIVATE_KEY, so AUTH0_JWKS_URL can point back at this
	// server (no sidecar or file needed). See internal/loadtestauth.
	if loadtestJWKS != nil {
		slog.Info("Serving load-test JWKS", "route", "/jwks.json")
		router.GET("/jwks.json", func(c *gin.Context) {
			c.Data(http.StatusOK, "application/json", loadtestJWKS)
		})
	}

	// Webhook handler for external content events
	webhookHandler := &handlers.WebhookHandler{
		DB:                        db,
		WebhookService:            webhookService,
		ContentAchievementService: contentAchievementService,
	}
	router.POST("/api/v1/content-events", middleware.APIKeyAuth(cfg.APIKey), webhookHandler.HandleContentEvent)

	// Consent webhook handler for external consent events
	consentWebhookHandler := &handlers.ConsentWebhookHandler{
		DB:              db,
		Cache:           cacheInstance,
		UserSyncService: userSyncService,
	}
	router.POST("/api/v1/consent-events", middleware.APIKeyAuth(cfg.APIKey), consentWebhookHandler.HandleConsentEvent)

	// Register plugins
	pluginDeps := plugins.Dependencies{
		DB:              db,
		Cache:           cacheInstance,
		SettingsService: settingsService,
		JWTConfig:       cfg.JWT,
		Firebase:        firebaseService,
	}
	apiKeyAuth := middleware.APIKeyAuth(cfg.APIKey)

	plugins.RegisterPlugin(router, pluginDeps, apiKeyAuth,
		teams.NewPlugin(teams.Config{
			SecretKey:         cfg.Plugin.TeamsSecretKey,
			RenameChallengeID: cfg.Plugin.TeamsRenameChallengeID,
		}),
	)
	plugins.RegisterPlugin(router, pluginDeps, apiKeyAuth,
		ssfplugin.NewPlugin(ssfplugin.Config{
			AchievementID: cfg.Plugin.SSFAchievementID,
			SecretKey:     cfg.Plugin.SSFSecretKey,
		}),
	)
	plugins.RegisterPlugin(router, pluginDeps, apiKeyAuth,
		excalibur.NewPlugin(excalibur.Config{
			SecretKey: cfg.Plugin.ExcaliburSecretKey,
			BaseURL:   cfg.Plugin.ExcaliburBaseURL,
		}),
	)

	// Maintenance handler for syncing user data from Members API
	maintenanceHandler := &handlers.MaintenanceHandler{
		DB:                        db,
		Cache:                     cacheInstance,
		MembersClient:             maintenanceMembersClient,
		ChurchResolver:            maintenanceChurchResolver,
		AuthHandler:               authHandler,
		ContentAchievementService: contentAchievementService,
		SSFClient:                 ssfClient,
		MemberImportService:       memberImportService,
		AuthSessionService:        authSessionService,
	}
	router.POST("/api/maintenance/sync-user-data", middleware.APIKeyAuth(cfg.APIKey), maintenanceHandler.SyncUserData)
	router.POST("/api/maintenance/sync-user/:user_id", middleware.APIKeyAuth(cfg.APIKey), maintenanceHandler.SyncSingleUser)
	router.POST("/api/maintenance/backfill-ssf-events", middleware.APIKeyAuth(cfg.APIKey), maintenanceHandler.BackfillSSFEvents)
	router.POST("/api/maintenance/import-new-members", middleware.APIKeyAuth(cfg.APIKey), maintenanceHandler.ImportNewMembers)
	router.POST("/api/maintenance/cleanup-auth-sessions", middleware.APIKeyAuth(cfg.APIKey), maintenanceHandler.CleanupAuthSessions)
	slog.Info("Maintenance endpoints registered",
		"batch_sync", "POST /api/maintenance/sync-user-data",
		"single_sync", "POST /api/maintenance/sync-user/:user_id",
		"backfill_ssf", "POST /api/maintenance/backfill-ssf-events",
		"import_new_members", "POST /api/maintenance/import-new-members",
		"cleanup_auth_sessions", "POST /api/maintenance/cleanup-auth-sessions",
	)

	// Quiz scheduler handler for timed session state transitions
	quizSchedulerHandler := &handlers.QuizSchedulerHandler{
		DB:             db,
		Notifier:       firebaseService,
		WebhookService: webhookService,
		Cache:          cacheInstance,
		Settler:        apiResolver,
		OpenNotifier:   apiResolver,
	}
	router.POST("/api/scheduler/quiz-session-transitions", middleware.APIKeyAuth(cfg.APIKey), quizSchedulerHandler.ProcessScheduledTransitions)
	slog.Info("Quiz scheduler endpoint registered",
		"endpoint", "POST /api/scheduler/quiz-session-transitions",
	)
	quizSchedulerLoop := handlers.NewQuizSchedulerLoop(quizSchedulerHandler, handlers.QuizSchedulerInterval)
	quizSchedulerLoop.Start(ctx)
	slog.Info("Quiz scheduler started", "interval", handlers.QuizSchedulerInterval)

	// File upload handler
	uploadHandler := &handlers.UploadHandler{
		DB:        db,
		S3Service: s3Service,
	}
	router.POST("/api/upload", middleware.JWTAuth(cfg.JWT), uploadHandler.HandleFileUpload)

	// Superadmin project export/import. Import is refused in production.
	bundleStore := projectbundle.NewPgStore(db.Pool, db.Queries)
	projectBundleHandler := &handlers.ProjectBundleHandler{
		Roles:          roleService,
		Exporter:       projectbundle.NewExporter(bundleStore, projectbundle.NewHTTPFetcher()),
		Importer:       projectbundle.NewImporter(bundleStore, cfg.Server.Environment),
		Environment:    cfg.Server.Environment,
		MaxImportBytes: cfg.Server.ProjectImportMaxBytes,
		AfterImport: func(projectID string) {
			// The whole project changed under every cache; start clean.
			cacheInstance.Clear()
			go func() { _ = firebaseService.NotifyProjectCurrentProject(context.Background(), projectID) }()
			go func() { _ = firebaseService.NotifyProjectChallenges(context.Background(), projectID) }()
		},
	}
	router.GET("/api/admin/projects/:projectId/export", middleware.JWTAuth(cfg.JWT), projectBundleHandler.HandleExport)
	router.POST("/api/admin/projects/import", middleware.JWTAuth(cfg.JWT), projectBundleHandler.HandleImport)

	// SSF sync endpoint (triggered by external cron/scheduler)
	if ssfSyncService != nil && cfg.SSF.SyncKey != "" {
		ssfHandler := &handlers.SSFHandler{
			SyncService: ssfSyncService,
			SyncKey:     cfg.SSF.SyncKey,
		}
		router.POST("/ssf/sync/:slug", ssfHandler.HandleSyncPlan)
		slog.Info("SSF sync endpoint registered at POST /ssf/sync/:slug")
	}

	// Translation endpoints (export and webhooks)
	if cfg.Phrase.ExportKey != "" {
		if phraseTranslationsService != nil {
			phraseHandler := handlers.NewTranslationsHandler(phraseTranslationsService, cfg.Phrase.ExportKey)
			router.POST("/api/translations/webhook", phraseHandler.HandleWebhook)
			slog.Info("Phrase translation webhook registered", "webhook", "POST /api/translations/webhook")
		}
		if ezTranslationsService != nil {
			ezHandler := handlers.NewTranslationsHandler(ezTranslationsService, cfg.Phrase.ExportKey)
			router.POST("/api/translations/eztranslate/webhook", ezHandler.HandleWebhook)
			slog.Info("EZTranslate translation webhook registered", "webhook", "POST /api/translations/eztranslate/webhook")
		}
		if exportTranslationsService != nil {
			exportHandler := handlers.NewTranslationsHandler(exportTranslationsService, cfg.Phrase.ExportKey)
			router.POST("/api/translations/export/all", exportHandler.HandleExportAll)
			router.POST("/api/translations/export/:collection", exportHandler.HandleExport)
			slog.Info("Translation export endpoints registered",
				"provider", cfg.Translations.Provider,
				"export_all", "POST /api/translations/export/all",
				"export_collection", "POST /api/translations/export/:collection",
			)
		}
	}

	// GraphQL API endpoint
	router.POST("/graphql", middleware.LanguageExtractor(), middleware.JWTAuth(cfg.JWT), graphqlHandler(apiHandler, languageService))
	if cfg.Server.Environment != "production" {
		router.GET("/graphql", gin.WrapH(playground.Handler("GraphQL API", "/graphql")))
	}

	// Serve frontend static files if configured
	if cfg.Server.StaticFilesPath != "" {
		staticPath := cfg.Server.StaticFilesPath
		indexPath := filepath.Join(staticPath, "index.html")

		if _, err := os.Stat(indexPath); err == nil {
			slog.Info("Serving static files", "path", staticPath)

			// Serve Nuxt build output directories
			router.Static("/_nuxt", filepath.Join(staticPath, "_nuxt"))
			router.Static("/_fonts", filepath.Join(staticPath, "_fonts"))
			router.Static("/images", filepath.Join(staticPath, "images"))

			// Serve root static files
			router.StaticFile("/favicon.ico", filepath.Join(staticPath, "favicon.ico"))
			router.StaticFile("/favicon.svg", filepath.Join(staticPath, "favicon.svg"))
			router.StaticFile("/manifest.webmanifest", filepath.Join(staticPath, "manifest.webmanifest"))
			router.StaticFile("/robots.txt", filepath.Join(staticPath, "robots.txt"))
			router.StaticFile("/apple-touch-icon-180x180.png", filepath.Join(staticPath, "apple-touch-icon-180x180.png"))
			router.StaticFile("/pwa-64x64.png", filepath.Join(staticPath, "pwa-64x64.png"))
			router.StaticFile("/pwa-192x192.png", filepath.Join(staticPath, "pwa-192x192.png"))
			router.StaticFile("/pwa-512x512.png", filepath.Join(staticPath, "pwa-512x512.png"))
			router.StaticFile("/maskable-icon-512x512.png", filepath.Join(staticPath, "maskable-icon-512x512.png"))
			router.StaticFile("/service-worker.js", filepath.Join(staticPath, "service-worker.js"))

			// SPA fallback: serve index.html for unmatched routes
			router.NoRoute(func(c *gin.Context) {
				// Only serve index.html for GET requests
				if c.Request.Method != http.MethodGet {
					c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
					return
				}

				// Skip API paths that weren't matched
				path := c.Request.URL.Path
				if strings.HasPrefix(path, "/api/") ||
					strings.HasPrefix(path, "/graphql") ||
					strings.HasPrefix(path, "/debug/") ||
					strings.HasPrefix(path, "/metrics/") ||
					strings.HasPrefix(path, "/ssf/") {
					c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
					return
				}

				c.File(indexPath)
			})
		} else {
			slog.Warn("Static files not found, frontend serving disabled", "path", staticPath)
		}
	}

	// Create HTTP server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:           addr,
		Handler:        router,
		ReadTimeout:    cfg.Server.ReadTimeout,
		WriteTimeout:   cfg.Server.WriteTimeout,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Native TLS modes (no fronting proxy): ACME with automatic issuance and
	// renewal (TLS_AUTO_DOMAINS), or static cert files (TLS_CERT_FILE/KEY).
	tlsMode := "off"
	switch {
	case len(cfg.Server.TLSAutoDomains) > 0:
		tlsMode = "acme"
		acmeManager, err := autotls.New(cfg.Server.TLSAutoDomains, cfg.Server.TLSAutoCacheDir, cfg.Server.TLSAutoEmail)
		if err != nil {
			slog.Error("Failed to configure ACME TLS", "error", err)
			os.Exit(1)
		}
		srv.TLSConfig = acmeManager.TLSConfig()
		slog.Info("ACME TLS enabled",
			"domains", cfg.Server.TLSAutoDomains,
			"cache", cfg.Server.TLSAutoCacheDir,
		)
		if cfg.Server.TLSAutoHTTPAddr != "" {
			// http-01 fallback + HTTPS redirect.
			go func() {
				httpSrv := &http.Server{
					Addr:         cfg.Server.TLSAutoHTTPAddr,
					Handler:      acmeManager.HTTPHandler(),
					ReadTimeout:  10 * time.Second,
					WriteTimeout: 10 * time.Second,
				}
				if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					slog.Error("ACME HTTP challenge listener failed", "error", err)
				}
			}()
		}
	case cfg.Server.TLSCertFile != "" && cfg.Server.TLSKeyFile != "":
		tlsMode = "static"
	}

	// SO_REUSEPORT for blue/green deploys: a second instance binds the same
	// port during the overlap and the kernel splits new connections.
	var listener net.Listener
	if cfg.Server.ReusePort {
		listener, err = reuseport.Listen(ctx, addr)
		if err != nil {
			slog.Error("Failed to bind with SO_REUSEPORT", "error", err)
			os.Exit(1)
		}
	}

	// Per-instance admin listener (deploy health gate): /health with a real
	// DB ping. Private (bind to loopback); never routed through the shared port.
	if cfg.Server.AdminAddr != "" {
		adminMux := http.NewServeMux()
		adminMux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := db.Pool.Ping(pingCtx); err != nil {
				http.Error(w, fmt.Sprintf(`{"status":"db unreachable: %v"}`, err), http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"status":"ok"}`)
		})
		adminSrv := &http.Server{Addr: cfg.Server.AdminAddr, Handler: adminMux, ReadTimeout: 5 * time.Second}
		go func() {
			slog.Info("Admin listener started", "address", cfg.Server.AdminAddr)
			if err := adminSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				slog.Error("Admin listener failed", "error", err)
			}
		}()
	}

	// Start server in a goroutine
	go func() {
		slog.Info("Starting server",
			"address", addr,
			"environment", cfg.Server.Environment,
			"tls", tlsMode,
			"reuseport", cfg.Server.ReusePort,
		)
		var err error
		switch {
		case listener != nil && tlsMode == "acme":
			err = srv.ServeTLS(listener, "", "") // certs come from srv.TLSConfig
		case listener != nil && tlsMode == "static":
			err = srv.ServeTLS(listener, cfg.Server.TLSCertFile, cfg.Server.TLSKeyFile)
		case listener != nil:
			err = srv.Serve(listener)
		case tlsMode == "acme":
			err = srv.ListenAndServeTLS("", "")
		case tlsMode == "static":
			err = srv.ListenAndServeTLS(cfg.Server.TLSCertFile, cfg.Server.TLSKeyFile)
		default:
			err = srv.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	slog.Info("Server started successfully",
		"graphql_api", fmt.Sprintf("http://%s/graphql", addr),
	)

	// Wait for interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server...")

	// First, so no new scheduler run starts that systemd could kill mid-settlement
	quizSchedulerLoop.Stop()

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	// Let background bulk jobs finish
	jobsCtx, jobsCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer jobsCancel()
	if err := bulkService.Runner.Wait(jobsCtx); err != nil {
		slog.Warn("Bulk jobs still running at shutdown", "error", err)
	}

	slog.Info("Server exited")

	if logExporter != nil {
		flushCtx, flushCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer flushCancel()
		if err := logExporter.Shutdown(flushCtx); err != nil {
			fmt.Fprintf(os.Stderr, "log export flush incomplete: %v\n", err)
		}
	}
}

// graphqlHandler wraps a GraphQL handler for use with Gin
func graphqlHandler(h *handler.Server, languageService *services.LanguageService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Transfer Gin context values to request context for GraphQL resolvers
		ctx := c.Request.Context()

		// Transfer user_id if present
		var userID string
		if uid, exists := c.Get("user_id"); exists {
			userID = uid.(string)
			ctx = context.WithValue(ctx, middleware.UserIDKey, uid)
		}

		// Transfer user_roles if present
		var userRoles []string
		if roles, exists := c.Get("user_roles"); exists {
			userRoles = roles.([]string)
			ctx = context.WithValue(ctx, middleware.UserRolesKey, roles)
		}

		// Transfer session_id if present (empty for legacy and m2m tokens)
		if sid, exists := c.Get("session_id"); exists {
			ctx = context.WithValue(ctx, middleware.SessionIDKey, sid)
		}

		// Transfer language if present
		var requestedLang string
		if language, exists := c.Get("language"); exists {
			requestedLang = language.(string)
			ctx = context.WithValue(ctx, middleware.LanguageKey, language)
		}

		// Transfer User-Agent header
		userAgent := c.GetHeader("User-Agent")
		ctx = context.WithValue(ctx, middleware.UserAgentKey, userAgent)

		// Sync language preference asynchronously (fire-and-forget)
		// Skip M2M users as they don't exist in the database
		isM2MUser := false
		for _, role := range userRoles {
			if role == "m2m" {
				isM2MUser = true
				break
			}
		}
		if userID != "" && requestedLang != "" && languageService != nil && !isM2MUser {
			go languageService.SyncUserLanguage(context.Background(), userID, requestedLang)
		}

		// Create new request with updated context
		r := c.Request.WithContext(ctx)
		h.ServeHTTP(c.Writer, r)
	}
}
