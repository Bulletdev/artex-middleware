package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/effront/artex-middleware/internal/cache"
	"github.com/effront/artex-middleware/internal/circuit"
	"github.com/effront/artex-middleware/internal/dispatch"
	"github.com/effront/artex-middleware/internal/mcp"
	"github.com/effront/artex-middleware/internal/middleware"
	"github.com/effront/artex-middleware/internal/ratelimit"
)

type Deps struct {
	Backend      dispatch.Backend
	L1           *cache.Memory
	L2           *cache.Redis
	Breakers     *circuit.TargetBreakers
	Limiter      *ratelimit.ScanLimiter
	Queue        *ratelimit.ScanQueue
	Logger       *slog.Logger
	CacheEnabled bool
}

type Pipeline struct {
	deps Deps
}

func NewPipeline(deps Deps) *Pipeline {
	return &Pipeline{deps: deps}
}

func (p *Pipeline) Dispatch(ctx context.Context, tool string, args json.RawMessage) (*mcp.DispatchResult, error) {
	start := time.Now()
	reqID := middleware.GetRequestID(ctx)
	log := p.deps.Logger.With("request_id", reqID, "tool", tool)

	cacheKey, negKey, targetHost := p.deps.Backend.CacheKey(tool, args)
	group := p.deps.Backend.BreakerGroup(tool)
	breakerKey := targetHost + ":" + group

	// Step 4: L1 negative cache
	if p.deps.CacheEnabled && p.deps.L1.IsNegative(negKey) {
		log.Info("L1 negative cache hit", "key", negKey)
		return errorResult("target recently unreachable", time.Since(start).Milliseconds()), nil
	}

	// Step 5: L1 positive cache
	if p.deps.CacheEnabled {
		if cached, ok := p.deps.L1.Get(cacheKey); ok {
			log.Info("L1 cache hit", "key", cacheKey)
			return cachedResult(string(cached), time.Since(start).Milliseconds()), nil
		}
	}

	// Step 6: L2 Redis cache
	if p.deps.CacheEnabled && p.deps.L2 != nil {
		if cached, ok := p.deps.L2.Get(ctx, cacheKey); ok {
			log.Info("L2 cache hit", "key", cacheKey)
			ttl := lookupL1TTL(group)
			p.deps.L1.Set(cacheKey, cached, ttl)
			return cachedResult(string(cached), time.Since(start).Milliseconds()), nil
		}
	}

	// Step 7: circuit breaker
	if !p.deps.Breakers.Allow(breakerKey) {
		log.Warn("circuit breaker open", "breaker", breakerKey)
		return errorResult(fmt.Sprintf("circuit breaker open for %s", breakerKey), time.Since(start).Milliseconds()), nil
	}

	// Step 8: rate limiter
	if err := p.deps.Limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limiter: %w", err)
	}

	// Step 9: scan queue + dispatch
	if err := p.deps.Queue.Acquire(ctx); err != nil {
		return nil, &dispatch.RateLimitError{RetryAfter: "5s"}
	}

	result, dispatchErr := p.deps.Backend.Dispatch(ctx, tool, args)
	p.deps.Queue.Release()

	// Step 11: failure paths
	if dispatchErr != nil {
		return p.handleError(log, dispatchErr, group, negKey, breakerKey, start), nil
	}

	// Step 10: success path
	target := extractTargetURL(args)
	normalized := dispatch.Normalize(tool, target, result, false)
	text, err := normalized.MarshalContentText()
	if err != nil {
		return errorResult("failed to marshal findings: "+err.Error(), time.Since(start).Milliseconds()), nil
	}

	if p.deps.CacheEnabled {
		textBytes := []byte(text)
		l1TTL := lookupL1TTL(group)
		p.deps.L1.Set(cacheKey, textBytes, l1TTL)
		if p.deps.L2 != nil {
			l2TTL := lookupL2TTL(group)
			go func() {
				cacheCtx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond) // #nosec G118 -- fire-and-forget L2 write must outlive request
				defer cancel()
				p.deps.L2.Set(cacheCtx, cacheKey, textBytes, l2TTL)
			}()
		}
	}

	p.deps.Breakers.RecordSuccess(breakerKey)
	log.Info("scan complete",
		"findings", len(result.Findings),
		"duration_ms", time.Since(start).Milliseconds())

	return &mcp.DispatchResult{
		Content:    []mcp.ContentBlock{{Type: "text", Text: text}},
		IsError:    false,
		FromCache:  false,
		DurationMs: time.Since(start).Milliseconds(),
	}, nil
}

func (p *Pipeline) handleError(
	log *slog.Logger,
	err error,
	group, negKey, breakerKey string,
	start time.Time,
) *mcp.DispatchResult {
	var unreach *dispatch.TargetUnreachableError
	var timeout *dispatch.ScanTimeoutError
	var crash *dispatch.ScanCrashError
	var rl *dispatch.RateLimitError

	switch {
	case errors.As(err, &unreach):
		log.Warn("target unreachable", "target", unreach.Target, "cause", unreach.Cause)
		if p.deps.CacheEnabled {
			negTTL := lookupNegTTL(group)
			if negTTL > 0 {
				p.deps.L1.SetNegative(negKey, negTTL)
			}
		}
		return errorResult(err.Error(), time.Since(start).Milliseconds())

	case errors.As(err, &timeout):
		log.Warn("scan timeout", "tool", timeout.Tool, "timeout", timeout.Timeout)
		p.deps.Breakers.RecordFailure(breakerKey)
		return errorResult(err.Error(), time.Since(start).Milliseconds())

	case errors.As(err, &crash):
		log.Error("scan crash", "tool", crash.Tool, "exit_code", crash.ExitCode, "stderr", crash.Stderr)
		p.deps.Breakers.RecordFailure(breakerKey)
		return errorResult(err.Error(), time.Since(start).Milliseconds())

	case errors.As(err, &rl):
		log.Warn("rate limited", "retry_after", rl.RetryAfter)
		return errorResult(err.Error(), time.Since(start).Milliseconds())

	default:
		log.Error("unexpected dispatch error", "error", err)
		p.deps.Breakers.RecordFailure(breakerKey)
		return errorResult(err.Error(), time.Since(start).Milliseconds())
	}
}

func lookupL1TTL(group string) time.Duration {
	if t, ok := cache.TTLs[group]; ok {
		return t.L1
	}
	return 10 * time.Minute
}

func lookupL2TTL(group string) time.Duration {
	if t, ok := cache.TTLs[group]; ok {
		return t.L2
	}
	return 30 * time.Minute
}

func lookupNegTTL(group string) time.Duration {
	if t, ok := cache.NegativeTTLs[group]; ok {
		return t
	}
	return 2 * time.Minute
}

func errorResult(msg string, durationMs int64) *mcp.DispatchResult {
	errJSON, _ := json.Marshal(map[string]string{"error": msg})
	return &mcp.DispatchResult{
		Content:    []mcp.ContentBlock{{Type: "text", Text: string(errJSON)}},
		IsError:    true,
		DurationMs: durationMs,
	}
}

func cachedResult(text string, durationMs int64) *mcp.DispatchResult {
	return &mcp.DispatchResult{
		Content:    []mcp.ContentBlock{{Type: "text", Text: text}},
		IsError:    false,
		FromCache:  true,
		DurationMs: durationMs,
	}
}

func extractTargetURL(args json.RawMessage) string {
	var p struct {
		URL string `json:"url"`
	}
	if json.Unmarshal(args, &p) != nil {
		return ""
	}
	return p.URL
}
