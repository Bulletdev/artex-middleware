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
		Port:            envOr("GATEWAY_PORT", "9090"),
		LogLevel:        envOr("LOG_LEVEL", "info"),
		APIKey:          os.Getenv("GATEWAY_API_KEY"),
		AnarcryJar:      envOr("ANARCRY_JAR", "/opt/anarcry/anarcry.jar"),
		AnarcryJava:     envOr("ANARCRY_JAVA", "java"),
		RedisURL:        envOr("REDIS_URL", "redis://localhost:6379/2"),
		OastEnabled:     envBool("OAST_ENABLED", true),
		OastExternalURL: os.Getenv("OAST_EXTERNAL_URL"),
		CacheEnabled:    envBool("CACHE_ENABLED", true),
	}

	if err := cfg.loadNumericEnv(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (cfg *Config) loadNumericEnv() error {
	var err error
	set := func(name string, fn func() error) {
		if err != nil {
			return
		}
		if e := fn(); e != nil {
			err = fmt.Errorf("%s: %w", name, e)
		}
	}

	set("ANARCRY_TIMEOUT", func() error { cfg.AnarcryTimeout, err = envDuration("ANARCRY_TIMEOUT", 120*time.Second); return err })
	set("ANARCRY_MAX_RETRIES", func() error { cfg.AnarcryMaxRetries, err = envInt("ANARCRY_MAX_RETRIES", 3); return err })
	set("SCAN_RATE_PER_SECOND", func() error { cfg.ScanRatePerSecond, err = envFloat("SCAN_RATE_PER_SECOND", 4.0); return err })
	set("SCAN_RATE_BURST", func() error { cfg.ScanRateBurst, err = envInt("SCAN_RATE_BURST", 4); return err })
	set("SCAN_RATE_PER_MINUTE", func() error { cfg.ScanRatePerMinute, err = envInt("SCAN_RATE_PER_MINUTE", 60); return err })
	set("SCAN_MAX_CONCURRENT", func() error { cfg.ScanMaxConcurrent, err = envInt("SCAN_MAX_CONCURRENT", 4); return err })
	set("CACHE_L1_MAX_SIZE", func() error { cfg.CacheL1MaxSize, err = envInt("CACHE_L1_MAX_SIZE", 5000); return err })
	set("CB_THRESHOLD", func() error { cfg.CBThreshold, err = envInt("CB_THRESHOLD", 3); return err })
	set("CB_TIMEOUT", func() error { cfg.CBTimeout, err = envDuration("CB_TIMEOUT", 60*time.Second); return err })
	set("CB_COOLDOWN", func() error { cfg.CBCooldown, err = envDuration("CB_COOLDOWN", 30*time.Second); return err })

	return err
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
