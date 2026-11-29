package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	// Server
	Port     string
	LogLevel string

	// Auth
	APIKey string

	// AnarCry backend
	AnarcryJar        string
	AnarcryJava       string
	AnarcryTimeout    time.Duration
	AnarcryMaxRetries int

	// Rate limiting
	ScanRatePerSecond float64
	ScanRateBurst     int
	ScanRatePerMinute int
	ScanMaxConcurrent int

	// Cache
	CacheEnabled  bool
	CacheL1MaxSize int
	RedisURL      string

	// Circuit breaker
	CBThreshold int
	CBTimeout   time.Duration
	CBCooldown  time.Duration

	// OAST
	OastEnabled     bool
	OastExternalURL string
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:              envOr("GATEWAY_PORT", "9090"),
		LogLevel:          envOr("LOG_LEVEL", "info"),
		APIKey:            os.Getenv("GATEWAY_API_KEY"),
		AnarcryJar:        envOr("ANARCRY_JAR", "/opt/anarcry/anarcry.jar"),
		AnarcryJava:       envOr("ANARCRY_JAVA", "java"),
		RedisURL:          envOr("REDIS_URL", "redis://localhost:6379/2"),
		OastEnabled:       envBool("OAST_ENABLED", true),
		OastExternalURL:   os.Getenv("OAST_EXTERNAL_URL"),
		CacheEnabled:      envBool("CACHE_ENABLED", true),
	}

	var err error

	cfg.AnarcryTimeout, err = envDuration("ANARCRY_TIMEOUT", 120*time.Second)
	if err != nil {
		return nil, fmt.Errorf("ANARCRY_TIMEOUT: %w", err)
	}

	cfg.AnarcryMaxRetries, err = envInt("ANARCRY_MAX_RETRIES", 3)
	if err != nil {
		return nil, fmt.Errorf("ANARCRY_MAX_RETRIES: %w", err)
	}

	cfg.ScanRatePerSecond, err = envFloat("SCAN_RATE_PER_SECOND", 4.0)
	if err != nil {
		return nil, fmt.Errorf("SCAN_RATE_PER_SECOND: %w", err)
	}

	cfg.ScanRateBurst, err = envInt("SCAN_RATE_BURST", 4)
	if err != nil {
		return nil, fmt.Errorf("SCAN_RATE_BURST: %w", err)
	}

	cfg.ScanRatePerMinute, err = envInt("SCAN_RATE_PER_MINUTE", 60)
	if err != nil {
		return nil, fmt.Errorf("SCAN_RATE_PER_MINUTE: %w", err)
	}

	cfg.ScanMaxConcurrent, err = envInt("SCAN_MAX_CONCURRENT", 4)
	if err != nil {
		return nil, fmt.Errorf("SCAN_MAX_CONCURRENT: %w", err)
	}

	cfg.CacheL1MaxSize, err = envInt("CACHE_L1_MAX_SIZE", 5000)
	if err != nil {
		return nil, fmt.Errorf("CACHE_L1_MAX_SIZE: %w", err)
	}

	cfg.CBThreshold, err = envInt("CB_THRESHOLD", 3)
	if err != nil {
		return nil, fmt.Errorf("CB_THRESHOLD: %w", err)
	}

	cfg.CBTimeout, err = envDuration("CB_TIMEOUT", 60*time.Second)
	if err != nil {
		return nil, fmt.Errorf("CB_TIMEOUT: %w", err)
	}

	cfg.CBCooldown, err = envDuration("CB_COOLDOWN", 30*time.Second)
	if err != nil {
		return nil, fmt.Errorf("CB_COOLDOWN: %w", err)
	}

	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	return strconv.Atoi(v)
}

func envFloat(key string, fallback float64) (float64, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	return strconv.ParseFloat(v, 64)
}

func envBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	return time.ParseDuration(v)
}
