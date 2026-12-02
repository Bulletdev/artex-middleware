package haunter

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	BaseURL        string
	APIKey         string
	Timeout        time.Duration
	MaxRetries     int
	RatePerSecond  float64
	RateBurst      int
	MaxConcurrent  int
}

func LoadConfig() Config {
	c := Config{
		BaseURL:       envOr("HAUNTER_BASE_URL", ""),
		APIKey:        envOr("HAUNTER_API_KEY", ""),
		Timeout:       envDuration("HAUNTER_TIMEOUT", 30*time.Second),
		MaxRetries:    envInt("HAUNTER_MAX_RETRIES", 3),
		RatePerSecond: envFloat("HAUNTER_RATE_PER_SECOND", 10),
		RateBurst:     envInt("HAUNTER_RATE_BURST", 10),
		MaxConcurrent: envInt("HAUNTER_MAX_CONCURRENT", 8),
	}
	return c
}

func (c Config) Enabled() bool { return c.BaseURL != "" }

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envFloat(key string, def float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
		if ms, err := strconv.Atoi(v); err == nil {
			return time.Duration(ms) * time.Millisecond
		}
	}
	return def
}
