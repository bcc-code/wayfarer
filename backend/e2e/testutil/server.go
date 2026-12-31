package testutil

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/bcc-media/wayfarer/internal/cache"
	"github.com/bcc-media/wayfarer/internal/config"
	"github.com/bcc-media/wayfarer/internal/database"
	"github.com/bcc-media/wayfarer/internal/graph/api"
	"github.com/bcc-media/wayfarer/internal/graph/directives"
	"github.com/bcc-media/wayfarer/internal/handlers"
	"github.com/bcc-media/wayfarer/internal/loaders"
	"github.com/bcc-media/wayfarer/internal/middleware"
	"github.com/bcc-media/wayfarer/internal/plugins"
	"github.com/bcc-media/wayfarer/internal/plugins/teams"
	"github.com/bcc-media/wayfarer/internal/services"
	"github.com/bcc-media/wayfarer/internal/services/bulk"
	"github.com/bcc-media/wayfarer/internal/services/gdpr"
	"github.com/bcc-media/wayfarer/internal/services/push"
	"github.com/gin-gonic/gin"
)

// TestServerConfig holds configuration for the test server
type TestServerConfig struct {
	DB                 *database.DB
	Cache              *cache.CacheWithRegistry
	RoleService        *services.RoleService
	LeaderboardService *services.LeaderboardService
	SettingsService    *services.SettingsService
	LanguageService    *services.LanguageService
	BulkService        *bulk.Service
	Loaders            *loaders.Loaders
	PushService        *push.Service
}

// TestJWTConfig is the JWT configuration used by the test server.
func TestJWTConfig() config.JWTConfig {
	return config.JWTConfig{
		Secret:          TestJWTSecret,
		Issuer:          TestJWTIssuer,
		AccessTokenTTL:  7 * 24 * time.Hour,
		RefreshTokenTTL: 183 * 24 * time.Hour,
	}
}

// NewTestCache creates a cache instance for testing
func NewTestCache() (*cache.CacheWithRegistry, error) {
	return cache.NewCacheWithRegistry(cache.Config{
		NumCounters: 10_000,
		MaxCost:     10_000_000, // 10MB
		BufferItems: 64,
		DefaultTTL:  cache.DefaultConfig().DefaultTTL,
	})
}

// NewTestRouter creates a Gin router configured for testing
func NewTestRouter(cfg TestServerConfig) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	// GDPR erasure. The blocklist is loaded per router; erasures through this
	// router add to it directly.
	erasedUsers := gdpr.NewErasedUsers(cfg.DB.Queries.ListErasedUserIDs)
	_ = erasedUsers.Reload(context.Background())
	gdprService := gdpr.NewService(cfg.DB.Queries, gdpr.PgxTxRunner(cfg.DB.Pool, cfg.DB.Queries), nil)

	// Create GraphQL handler
	resolver := &api.Resolver{
		DB:                 cfg.DB,
		Loaders:            cfg.Loaders,
		Cache:              cfg.Cache,
		RoleService:        cfg.RoleService,
		LeaderboardService: cfg.LeaderboardService,
		SettingsService:    cfg.SettingsService,
		BulkService:        cfg.BulkService,
		PushService:        cfg.PushService,
		GdprService:        gdprService,
		ErasedUsers:        erasedUsers,
		InstanceID:         "test-instance",
	}

	gqlConfig := api.Config{
		Resolvers: resolver,
		Directives: api.DirectiveRoot{
			RequireRole: directives.NewRequireRole(cfg.Loaders.RolesByUserLoader),
		},
	}

	gqlHandler := handler.New(api.NewExecutableSchema(gqlConfig))
	gqlHandler.AddTransport(transport.POST{})

	// JWT config for testing
	jwtConfig := TestJWTConfig()
	jwtConfig.Blocklist = erasedUsers

	// GraphQL endpoint with language and JWT middleware. In production a
	// background worker (services.LeaderboardApplyWorker) drains the score
	// outbox queue (migration 00101); tests need deterministic reads, so the
	// queue is drained synchronously after every request instead — same SQL
	// path (drain_leaderboard_apply_queue), no async race in assertions.
	router.POST("/graphql",
		middleware.LanguageExtractor(),
		middleware.JWTAuth(jwtConfig),
		drainLeaderboardApplyQueue(cfg.DB),
		graphqlHandlerWithLanguage(gqlHandler, cfg.LanguageService),
	)

	// Session endpoints. /auth/exchange needs a real identity provider, so
	// tests open sessions through AuthSessionService.StartSession directly.
	authHandler := &handlers.AuthHandler{
		DB:             cfg.DB,
		SessionService: services.NewAuthSessionService(cfg.DB.Queries, cfg.RoleService, jwtConfig),
	}
	authGroup := router.Group("/auth", middleware.MaxBodyBytes(handlers.AuthRequestBodyLimit))
	authGroup.POST("/refresh", authHandler.Refresh)
	authGroup.POST("/logout", authHandler.Logout)

	// Quiz scheduler, without API key auth. Finished sessions are settled by
	// the same resolver the GraphQL endpoint uses.
	quizScheduler := &handlers.QuizSchedulerHandler{
		DB:           cfg.DB,
		Cache:        cfg.Cache,
		Settler:      resolver,
		OpenNotifier: resolver,
	}
	router.POST("/api/scheduler/quiz-session-transitions",
		drainLeaderboardApplyQueue(cfg.DB),
		quizScheduler.ProcessScheduledTransitions,
	)

	// Register plugins
	pluginDeps := plugins.Dependencies{
		DB:              cfg.DB,
		Cache:           cfg.Cache,
		SettingsService: cfg.SettingsService,
		JWTConfig:       jwtConfig,
	}
	plugins.RegisterPlugin(router, pluginDeps, nil, teams.NewPlugin(teams.Config{}))

	return router
}

// drainLeaderboardApplyQueue applies all queued leaderboard score deltas
// after the request completes, so a subsequent read sees them (see the
// comment at the /graphql route registration).
func drainLeaderboardApplyQueue(db *database.DB) gin.HandlerFunc {
	drain := func(c *gin.Context) {
		for {
			applied, err := db.Queries.DrainLeaderboardApplyQueue(c.Request.Context(), 500)
			if err != nil || applied < 500 {
				return
			}
		}
	}
	return func(c *gin.Context) {
		// Before: apply score rows tests inserted directly into the DB.
		drain(c)
		c.Next()
		// After: apply rows this request's mutations enqueued.
		drain(c)
	}
}

// graphqlHandlerWithLanguage wraps a GraphQL handler for use with Gin, including language sync
func graphqlHandlerWithLanguage(h *handler.Server, languageService *services.LanguageService) gin.HandlerFunc {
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
		if userRoles, exists := c.Get("user_roles"); exists {
			ctx = context.WithValue(ctx, middleware.UserRolesKey, userRoles)
		}

		// Transfer language if present
		var requestedLang string
		if language, exists := c.Get("language"); exists {
			requestedLang = language.(string)
			ctx = context.WithValue(ctx, middleware.LanguageKey, language)
		}

		// Sync language preference synchronously for testing (not fire-and-forget)
		if userID != "" && requestedLang != "" && languageService != nil {
			languageService.SyncUserLanguage(ctx, userID, requestedLang)
		}

		// Create new request with updated context
		r := c.Request.WithContext(ctx)
		h.ServeHTTP(c.Writer, r)
	}
}

// SetupTestServer creates a complete test environment
// Returns the router, cleanup function, and seeded data
func SetupTestServer(ctx context.Context, dbMgr *TestDBManager) (*gin.Engine, func(), error) {
	return SetupTestServerWithPush(ctx, dbMgr, nil)
}

// SetupTestServerWithPush is SetupTestServer with push notifications sent through pushService
func SetupTestServerWithPush(ctx context.Context, dbMgr *TestDBManager, pushService *push.Service) (*gin.Engine, func(), error) {
	// Create cache
	testCache, err := NewTestCache()
	if err != nil {
		return nil, nil, err
	}

	// Create loaders
	dataLoaders := loaders.NewLoaders(dbMgr.DB, testCache)

	// Create logger for test (discard output)
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))

	// Create services
	roleService := services.NewRoleService(dbMgr.DB.Queries, testCache)
	leaderboardService := services.NewLeaderboardService(dbMgr.DB.Queries, testCache, dataLoaders)
	languageService := services.NewLanguageService(dbMgr.DB.Queries, testCache, dataLoaders.UserByIDLoader, logger)

	// Create settings service
	settingsService, err := services.NewSettingsService(ctx, dbMgr.DB.Queries, services.NewSettingsTxRunner(dbMgr.DB.Pool, dbMgr.DB.Queries), logger, true)
	if err != nil {
		testCache.Close()
		return nil, nil, err
	}

	// Create content achievement service for tests (without push or webhooks)
	contentAchievementService := &services.ContentAchievementService{
		DB:      dbMgr.DB,
		Cache:   testCache,
		Loaders: dataLoaders,
	}

	// Create bulk service (jobs run synchronously in tests)
	bulkService := bulk.NewService(
		dbMgr.DB,
		testCache,
		dataLoaders,
		pushService,
		nil,  // FirebaseService
		true, // syncJobs
		logger,
		contentAchievementService,
	)

	// Create router
	router := NewTestRouter(TestServerConfig{
		DB:                 dbMgr.DB,
		Cache:              testCache,
		RoleService:        roleService,
		LeaderboardService: leaderboardService,
		SettingsService:    settingsService,
		LanguageService:    languageService,
		BulkService:        bulkService,
		PushService:        pushService,
		Loaders:            dataLoaders,
	})

	cleanup := func() {
		settingsService.Stop()
		testCache.Close()
	}

	return router, cleanup, nil
}

// SetupTestServerWithCache creates a complete test environment and returns the cache for testing
// Returns the router, cache, cleanup function, and error
func SetupTestServerWithCache(ctx context.Context, dbMgr *TestDBManager) (*gin.Engine, *cache.CacheWithRegistry, func(), error) {
	// Create cache
	testCache, err := NewTestCache()
	if err != nil {
		return nil, nil, nil, err
	}

	// Create loaders
	dataLoaders := loaders.NewLoaders(dbMgr.DB, testCache)

	// Create logger for test (discard output)
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))

	// Create services
	roleService := services.NewRoleService(dbMgr.DB.Queries, testCache)
	leaderboardService := services.NewLeaderboardService(dbMgr.DB.Queries, testCache, dataLoaders)
	languageService := services.NewLanguageService(dbMgr.DB.Queries, testCache, dataLoaders.UserByIDLoader, logger)

	// Create settings service
	settingsService, err := services.NewSettingsService(ctx, dbMgr.DB.Queries, services.NewSettingsTxRunner(dbMgr.DB.Pool, dbMgr.DB.Queries), logger, true)
	if err != nil {
		testCache.Close()
		return nil, nil, nil, err
	}

	// Create content achievement service for tests (without push or webhooks)
	contentAchievementService := &services.ContentAchievementService{
		DB:      dbMgr.DB,
		Cache:   testCache,
		Loaders: dataLoaders,
	}

	// Create bulk service (jobs run synchronously in tests)
	bulkService := bulk.NewService(
		dbMgr.DB,
		testCache,
		dataLoaders,
		nil,  // PushService
		nil,  // FirebaseService
		true, // syncJobs
		logger,
		contentAchievementService,
	)

	// Create router
	router := NewTestRouter(TestServerConfig{
		DB:                 dbMgr.DB,
		Cache:              testCache,
		RoleService:        roleService,
		LeaderboardService: leaderboardService,
		SettingsService:    settingsService,
		LanguageService:    languageService,
		BulkService:        bulkService,
		Loaders:            dataLoaders,
	})

	cleanup := func() {
		settingsService.Stop()
		testCache.Close()
	}

	return router, testCache, cleanup, nil
}

// NewTestContentAchievementService creates a ContentAchievementService for testing
// without push notifications or webhook dispatching
func NewTestContentAchievementService(dbMgr *TestDBManager) (*services.ContentAchievementService, func(), error) {
	testCache, err := NewTestCache()
	if err != nil {
		return nil, nil, err
	}

	dataLoaders := loaders.NewLoaders(dbMgr.DB, testCache)

	service := &services.ContentAchievementService{
		DB:             dbMgr.DB,
		Cache:          testCache,
		PushService:    nil, // No push notifications in tests
		Loaders:        dataLoaders,
		WebhookService: nil, // No webhook dispatch in tests
	}

	cleanup := func() {
		testCache.Close()
	}

	return service, cleanup, nil
}
