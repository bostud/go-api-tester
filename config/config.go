package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the API tester
type Config struct {
	// TestsDir is the directory containing YAML test files
	TestsDir string

	// HTTPTimeout is the timeout for HTTP requests
	HTTPTimeout time.Duration

	// BaseURL is an optional base URL prepended to all test addresses
	BaseURL string

	// LogLevel controls verbosity (debug, info, warn, error)
	LogLevel LogLevel
}

// LogLevel represents the logging verbosity
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// FromEnv creates a Config from environment variables with sensible defaults
func FromEnv() *Config {
	cfg := &Config{
		TestsDir:    getEnv("GO_API_TESTER_TESTS_DIR", "./tests"),
		HTTPTimeout: getDurationEnv("GO_API_TESTER_TIMEOUT", 30*time.Second),
		BaseURL:     getEnv("GO_API_TESTER_BASE_URL", ""),
		LogLevel:    LogLevel(getEnv("GO_API_TESTER_LOG_LEVEL", "info")),
	}

	log.Printf("[CONFIG] TestsDir=%s, HTTPTimeout=%v, BaseURL=%s, LogLevel=%s",
		cfg.TestsDir, cfg.HTTPTimeout, cfg.BaseURL, cfg.LogLevel)

	return cfg
}

// FromFile creates a Config from a YAML file (for future expansion)
func FromFile(filePath string) (*Config, error) {
	// Future implementation
	return nil, nil
}

// getEnv retrieves an environment variable with a default fallback
func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

// getDurationEnv retrieves a duration environment variable with a default fallback
func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		// Try to parse as seconds first (most common)
		if seconds, err := strconv.Atoi(value); err == nil {
			return time.Duration(seconds) * time.Second
		}
		// Try to parse as Go duration string (e.g., "30s", "1m")
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
		// Fall back to default if parsing fails
		log.Printf("WARN: Could not parse duration from %s=%s, using default %v", key, value, defaultValue)
	}
	return defaultValue
}

// IsDebug returns true if log level is debug
func (c *Config) IsDebug() bool {
	return c.LogLevel == LogLevelDebug
}
