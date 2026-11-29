package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/effront/artex-middleware/internal/cache"
	"github.com/effront/artex-middleware/internal/circuit"
	"github.com/effront/artex-middleware/internal/config"
	"github.com/effront/artex-middleware/internal/dispatch"
	"github.com/effront/artex-middleware/internal/handlers"
	"github.com/effront/artex-middleware/internal/mcp"
	"github.com/effront/artex-middleware/internal/middleware"
	"github.com/effront/artex-middleware/internal/ratelimit"
)

var (
	version = "dev"
	commit  = "none"
	builtAt = "unknown"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	logLevel := parseLogLevel(cfg.LogLevel)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
	slog.SetDefault(logger)

	slog.Info("starting artex-middleware",
		"version", version,
		"commit", commit,
		"built_at", builtAt,
		"port", cfg.Port,
	)

	// -- Redis (L2 cache) with graceful degradation --
	var redisCache *cache.Redis
	if cfg.CacheEnabled {
		rc, _ := cache.NewRedis(cfg.RedisURL)
		if rc != nil && rc.IsAvailable() {
			redisCache = rc
			slog.Info("redis connected", "url", cfg.RedisURL)
		} else {
			slog.Warn("redis unavailable, L2 cache disabled")
		}
	}

	// -- L1 cache (in-memory LRU) --
	l1 := cache.NewMemory(cfg.CacheL1MaxSize)

	// -- Circuit breakers --
	breakers := circuit.NewTargetBreakers(cfg.CBThreshold, cfg.CBTimeout, cfg.CBCooldown)

	// -- Rate limiter + scan queue --
	limiter := ratelimit.NewScanLimiter(cfg.ScanRatePerSecond, cfg.ScanRateBurst, cfg.ScanRatePerMinute)
	queue := ratelimit.NewScanQueue(cfg.ScanMaxConcurrent)

	// -- Backend dispatcher (AnarCry subprocess) --
	backend := dispatch.NewSubprocess(cfg.AnarcryJar, cfg.AnarcryJava, cfg.AnarcryTimeout, cfg.AnarcryMaxRetries, logger)

	// -- Pipeline (11-step dispatch) --
	pipeline := handlers.NewPipeline(handlers.Deps{
		Backend:      backend,
		L1:           l1,
		L2:           redisCache,
		Breakers:     breakers,
		Limiter:      limiter,
		Queue:        queue,
		Logger:       logger,
		CacheEnabled: cfg.CacheEnabled,
	})

	// -- MCP server (tools discovered from backend) --
	sessions := mcp.NewSessionManager()
	catalog := mcp.NewToolCatalog()
	for _, bt := range backend.DiscoverTools() {
		catalog.Register(mcp.Tool{
			Name:        bt.Name,
			Description: bt.Description,
			InputSchema: bt.InputSchema,
		})
	}

	mcpConfig := mcp.DefaultServerConfig()
	mcpConfig.APIKey = cfg.APIKey
	mcpConfig.Version = version
	mcpServer := mcp.NewServer(sessions, catalog, pipeline, logger, mcpConfig)

	// -- Health handler --
	health := handlers.NewHealthHandler(handlers.HealthDeps{
		Version:  version,
		Commit:   commit,
		BuiltAt:  builtAt,
		Redis:    redisCache,
		Breakers: breakers,
		Queue:    queue,
		Backend:  backend,
	})

	// -- Router --
	mux := http.NewServeMux()
	mux.Handle("POST /mcp", mcpServer)
	mux.Handle("DELETE /mcp", mcpServer)
	mux.HandleFunc("GET /health", health)

	handler := middleware.RequestID(mux)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 180 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// -- Graceful shutdown --
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	go func() {
		slog.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-done
	slog.Info("shutting down, draining in-flight scans...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "error", err)
	}

	if redisCache != nil {
		redisCache.Close()
	}
	l1.Close()

	slog.Info("shutdown complete")
}

func parseLogLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
