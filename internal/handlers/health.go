package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/effront/artex-middleware/internal/cache"
	"github.com/effront/artex-middleware/internal/circuit"
	"github.com/effront/artex-middleware/internal/dispatch"
	"github.com/effront/artex-middleware/internal/ratelimit"
)

type HealthDeps struct {
	Version  string
	Commit   string
	BuiltAt  string
	Redis    *cache.Redis
	Breakers *circuit.TargetBreakers
	Queue    *ratelimit.ScanQueue
	Backend  dispatch.Backend
}

type healthResponse struct {
	Status          string            `json:"status"`
	Version         string            `json:"version"`
	Commit          string            `json:"commit"`
	BuiltAt         string            `json:"built_at"`
	Redis           string            `json:"redis"`
	Queue           queueStatus       `json:"queue"`
	CircuitBreakers map[string]string `json:"circuit_breakers"`
	BackendInfo     backendInfo       `json:"backend"`
}

type queueStatus struct {
	InFlight      int `json:"in_flight"`
	MaxConcurrent int `json:"max_concurrent"`
}

type backendInfo struct {
	Name      string `json:"name"`
	Available bool   `json:"available"`
	Version   string `json:"version"`
}

func NewHealthHandler(deps HealthDeps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		redisStatus := "disabled"
		if deps.Redis != nil {
			if deps.Redis.IsAvailable() {
				redisStatus = "ok"
			} else {
				redisStatus = "error"
			}
		}

		resp := healthResponse{
			Status:          "ok",
			Version:         deps.Version,
			Commit:          deps.Commit,
			BuiltAt:         deps.BuiltAt,
			Redis:           redisStatus,
			Queue:           queueStatus{InFlight: deps.Queue.InFlight(), MaxConcurrent: deps.Queue.MaxConcurrent()},
			CircuitBreakers: deps.Breakers.States(),
			BackendInfo: backendInfo{
				Name:      deps.Backend.Name(),
				Available: deps.Backend.Available(),
				Version:   deps.Backend.Version(),
			},
		}

		if redisStatus == "error" || !deps.Backend.Available() {
			resp.Status = "degraded"
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}
}
