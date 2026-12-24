package config

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func setDefaults(t *testing.T) {
	t.Helper()
	for _, key := range []string{"HTTP_ADDR", "APP_ENV", "APP_ORIGIN", "SESSION_TTL",
		"COOKIE_SECURE", "LOG_LEVEL"} {
		t.Setenv(key, "")
	}
	t.Setenv("DATABASE_URL", "postgres://user:secret@db:5432/ambulance?sslmode=disable")
}

func TestLoadDefaults(t *testing.T) {
	setDefaults(t)
	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, ":8080", cfg.HTTPAddr)
	require.Equal(t, "local", cfg.AppEnv)
	require.Equal(t, "http://localhost:8080", cfg.AppOrigin)
	require.Equal(t, 24*time.Hour, cfg.SessionTTL)
	require.False(t, cfg.CookieSecure)
	require.Equal(t, slog.LevelInfo, cfg.LogLevel)
}

func TestLoadOverrides(t *testing.T) {
	setDefaults(t)
	t.Setenv("HTTP_ADDR", "127.0.0.1:9090")
	t.Setenv("APP_ORIGIN", "https://localhost:9090")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("SESSION_TTL", "90m")
	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1:9090", cfg.HTTPAddr)
	require.Equal(t, "https://localhost:9090", cfg.AppOrigin)
	require.True(t, cfg.CookieSecure)
	require.Equal(t, 90*time.Minute, cfg.SessionTTL)
	require.Equal(t, slog.LevelDebug, cfg.LogLevel)
}

func TestLoadRejectsInvalidSettings(t *testing.T) {
	setDefaults(t)
	for _, tc := range []struct{ key, value string }{
		{"HTTP_ADDR", "localhost"},
		{"HTTP_ADDR", ":65536"},
		{"APP_ORIGIN", "http://localhost/path"},
		{"APP_ORIGIN", "https://user:secret@localhost"},
		{"DATABASE_URL", ""},
		{"DATABASE_URL", " "},
		{"SESSION_TTL", "0s"},
		{"SESSION_TTL", "tomorrow"},
		{"COOKIE_SECURE", "invalid"},
		{"COOKIE_SECURE", "true"},
		{"LOG_LEVEL", "invalid"},
	} {
		t.Run(tc.key, func(t *testing.T) {
			t.Setenv(tc.key, tc.value)
			_, err := Load()
			require.ErrorContains(t, err, tc.key)
			require.NotContains(t, err.Error(), "secret")
		})
	}
}
