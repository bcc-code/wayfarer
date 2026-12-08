package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	// Save original env vars
	originalEnv := make(map[string]string)
	envVars := []string{
		"SERVER_HOST", "SERVER_PORT", "DATABASE_URL", "LOG_LEVEL", "LOG_FORMAT",
	}
	for _, key := range envVars {
		originalEnv[key] = os.Getenv(key)
	}

	// Restore env vars after test
	defer func() {
		for key, value := range originalEnv {
			if value == "" {
				_ = os.Unsetenv(key)
			} else {
				_ = os.Setenv(key, value)
			}
		}
	}()

	t.Run("loads config with defaults", func(t *testing.T) {
		_ = os.Setenv("DATABASE_URL", "postgresql://localhost/test")

		cfg, err := Load()
		require.NoError(t, err)
		require.NotNil(t, cfg)

		assert.Equal(t, "0.0.0.0", cfg.Server.Host)
		assert.Equal(t, 8080, cfg.Server.Port)
		assert.Equal(t, "postgresql://localhost/test", cfg.Database.URL)
		assert.Equal(t, "info", cfg.Log.Level)
		assert.Equal(t, "json", cfg.Log.Format)
	})

	t.Run("loads config from environment", func(t *testing.T) {
		_ = os.Setenv("SERVER_HOST", "localhost")
		_ = os.Setenv("SERVER_PORT", "3000")
		_ = os.Setenv("DATABASE_URL", "postgresql://localhost/wayfarer")
		_ = os.Setenv("LOG_LEVEL", "debug")
		_ = os.Setenv("LOG_FORMAT", "text")

		cfg, err := Load()
		require.NoError(t, err)
		require.NotNil(t, cfg)

		assert.Equal(t, "localhost", cfg.Server.Host)
		assert.Equal(t, 3000, cfg.Server.Port)
		assert.Equal(t, "postgresql://localhost/wayfarer", cfg.Database.URL)
		assert.Equal(t, "debug", cfg.Log.Level)
		assert.Equal(t, "text", cfg.Log.Format)
	})

	t.Run("returns error when DATABASE_URL is missing", func(t *testing.T) {
		_ = os.Unsetenv("DATABASE_URL")

		cfg, err := Load()
		assert.Error(t, err)
		assert.Nil(t, cfg)
		assert.Contains(t, err.Error(), "DATABASE_URL")
	})
}

func TestGetEnvAsInt(t *testing.T) {
	tests := []struct {
		name         string
		envValue     string
		defaultValue int
		expected     int
	}{
		{"returns default when not set", "", 100, 100},
		{"returns parsed value", "200", 100, 200},
		{"returns default on invalid value", "invalid", 100, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := "TEST_INT_VAR"
			if tt.envValue != "" {
				_ = os.Setenv(key, tt.envValue)
				defer func() { _ = os.Unsetenv(key) }()
			}

			result := getEnvAsInt(key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnvAsDuration(t *testing.T) {
	tests := []struct {
		name         string
		envValue     string
		defaultValue time.Duration
		expected     time.Duration
	}{
		{"returns default when not set", "", 5 * time.Second, 5 * time.Second},
		{"returns parsed value", "10s", 5 * time.Second, 10 * time.Second},
		{"returns default on invalid value", "invalid", 5 * time.Second, 5 * time.Second},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := "TEST_DURATION_VAR"
			if tt.envValue != "" {
				_ = os.Setenv(key, tt.envValue)
				defer func() { _ = os.Unsetenv(key) }()
			}

			result := getEnvAsDuration(key, tt.defaultValue)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetEnvAsPositiveDuration(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		expected time.Duration
		wantErr  bool
	}{
		{"returns default when not set", "", 10 * time.Second, false},
		{"returns parsed value", "3s", 3 * time.Second, false},
		{"rejects zero", "0", 0, true},
		{"rejects zero with unit", "0s", 0, true},
		{"rejects negative", "-5s", 0, true},
		{"rejects invalid value", "ten", 0, true},
		{"rejects value without unit", "10", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := "TEST_POSITIVE_DURATION_VAR"
			if tt.envValue != "" {
				t.Setenv(key, tt.envValue)
			}

			result, err := getEnvAsPositiveDuration(key, 10*time.Second)
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), key)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestLoad_RejectsInvalidDataloaderBatchTimeout(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/test")

	for _, value := range []string{"0", "-1s", "soon"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("DATALOADER_BATCH_TIMEOUT", value)

			cfg, err := Load()
			require.Error(t, err)
			assert.Nil(t, cfg)
			assert.Contains(t, err.Error(), "DATALOADER_BATCH_TIMEOUT")
		})
	}

	t.Run("valid value is used", func(t *testing.T) {
		t.Setenv("DATALOADER_BATCH_TIMEOUT", "4s")

		cfg, err := Load()
		require.NoError(t, err)
		assert.Equal(t, 4*time.Second, cfg.Database.LoaderBatchTimeout)
	})
}

func TestParseRevokedUsers(t *testing.T) {
	cutoff := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)

	t.Run("empty", func(t *testing.T) {
		assert.Empty(t, parseRevokedUsers(""))
	})

	t.Run("with and without cutoff", func(t *testing.T) {
		got := parseRevokedUsers(" USAAA:2026-10-01T12:00:00Z , USBBB ,,")
		require.Len(t, got, 2)
		assert.True(t, got["USAAA"].Equal(cutoff))
		assert.True(t, got["USBBB"].IsZero())
	})

	t.Run("invalid cutoff blocks entirely", func(t *testing.T) {
		got := parseRevokedUsers("USAAA:not-a-date")
		require.Contains(t, got, "USAAA")
		assert.True(t, got["USAAA"].IsZero())
	})
}

func TestJWTConfig_IsRevoked(t *testing.T) {
	cutoff := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	cfg := JWTConfig{RevokedUsers: map[string]time.Time{
		"USCUTOFF": cutoff,
		"USBLOCK":  {},
	}}

	assert.False(t, cfg.IsRevoked("USOTHER", cutoff.Add(-time.Hour)), "unlisted user")
	assert.True(t, cfg.IsRevoked("USCUTOFF", cutoff.Add(-time.Second)), "issued before cutoff")
	assert.False(t, cfg.IsRevoked("USCUTOFF", cutoff), "issued at cutoff")
	assert.False(t, cfg.IsRevoked("USCUTOFF", cutoff.Add(time.Hour)), "issued after cutoff")
	assert.True(t, cfg.IsRevoked("USBLOCK", time.Now()), "zero cutoff blocks everything")

	assert.False(t, JWTConfig{}.IsRevoked("USANY", time.Now()), "nil map")
}

type fakeBlocklist map[string]bool

func (f fakeBlocklist) Contains(userID string) bool { return f[userID] }

func TestJWTConfig_IsRevoked_Blocklist(t *testing.T) {
	cfg := JWTConfig{Blocklist: fakeBlocklist{"USERASED": true}}

	assert.True(t, cfg.IsRevoked("USERASED", time.Now()), "blocklisted user")
	assert.True(t, cfg.IsRevoked("USERASED", time.Now().Add(time.Hour)), "blocklist ignores issue time")
	assert.False(t, cfg.IsRevoked("USOTHER", time.Now()), "other user")
}

func TestJobsSyncDefault(t *testing.T) {
	tests := []struct {
		name        string
		kService    string
		cloudRunJob string
		override    string
		want        bool
	}{
		{name: "not on cloud run", want: false},
		{name: "cloud run service", kService: "wayfarer", want: true},
		{name: "cloud run job", cloudRunJob: "wayfarer-jobs", want: true},
		{name: "override off on cloud run", kService: "wayfarer", override: "false", want: false},
		{name: "override on off cloud run", override: "true", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("K_SERVICE", tt.kService)
			t.Setenv("CLOUD_RUN_JOB", tt.cloudRunJob)
			t.Setenv("BULK_JOBS_SYNC", tt.override)
			assert.Equal(t, tt.want, getEnvAsBool("BULK_JOBS_SYNC", isCloudRun()))
		})
	}
}
