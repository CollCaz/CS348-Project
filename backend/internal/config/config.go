package config

import (
	"errors"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr     string
	AppEnv       string
	AppOrigin    string
	DatabaseURL  string
	SessionTTL   time.Duration
	CookieSecure bool
	OSRMBaseURL  string
	OSRMTimeout  time.Duration
	LogLevel     slog.Level
}

func Load() (Config, error) {
	cfg := Config{
		HTTPAddr:    env("HTTP_ADDR", ":8080"),
		AppEnv:      env("APP_ENV", "local"),
		AppOrigin:   env("APP_ORIGIN", "http://localhost:8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		OSRMBaseURL: strings.TrimRight(strings.TrimSpace(os.Getenv("OSRM_BASE_URL")), "/"),
	}

	_, port, err := net.SplitHostPort(cfg.HTTPAddr)
	if err != nil || !validPort(port) {
		return Config{}, errors.New("HTTP_ADDR must include a valid port")
	}
	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	origin, err := url.Parse(cfg.AppOrigin)
	if err != nil || !validOrigin(origin) {
		return Config{}, errors.New("APP_ORIGIN must be an HTTP or HTTPS origin without a path")
	}

	cfg.SessionTTL, err = time.ParseDuration(env("SESSION_TTL", "24h"))
	if err != nil || cfg.SessionTTL <= 0 {
		return Config{}, errors.New("SESSION_TTL must be a positive duration")
	}
	cfg.CookieSecure, err = strconv.ParseBool(env("COOKIE_SECURE", "false"))
	if err != nil || cfg.CookieSecure != (origin.Scheme == "https") {
		return Config{}, errors.New("COOKIE_SECURE must be true for HTTPS and false for HTTP")
	}
	if err := cfg.LogLevel.UnmarshalText([]byte(env("LOG_LEVEL", "info"))); err != nil {
		return Config{}, errors.New("invalid LOG_LEVEL")
	}
	cfg.OSRMTimeout, err = time.ParseDuration(env("OSRM_TIMEOUT", "3s"))
	if err != nil || cfg.OSRMTimeout <= 0 {
		return Config{}, errors.New("OSRM_TIMEOUT must be a positive duration")
	}
	if cfg.OSRMBaseURL != "" {
		provider, err := url.Parse(cfg.OSRMBaseURL)
		if err != nil || (provider.Scheme != "http" && provider.Scheme != "https") ||
			provider.Hostname() == "" || provider.User != nil || provider.RawQuery != "" ||
			provider.ForceQuery || provider.Fragment != "" {
			return Config{}, errors.New("OSRM_BASE_URL must be an HTTP or HTTPS URL without credentials, query or fragment")
		}
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func validPort(port string) bool {
	n, err := strconv.ParseUint(port, 10, 16)
	return err == nil && n != 0
}

func validOrigin(u *url.URL) bool {
	return (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != "" &&
		(u.Port() == "" || validPort(u.Port())) && u.User == nil &&
		u.Path == "" && u.RawQuery == "" && !u.ForceQuery && u.Fragment == ""
}
