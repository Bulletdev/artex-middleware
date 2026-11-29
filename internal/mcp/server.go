package mcp

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
)

type Pipeline interface {
	Dispatch(ctx context.Context, tool string, args json.RawMessage) (*DispatchResult, error)
}

type DispatchResult struct {
	Content    []ContentBlock `json:"content"`
	IsError    bool           `json:"isError"`
	FromCache  bool           `json:"fromCache,omitempty"`
	DurationMs int64          `json:"durationMs,omitempty"`
}

type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type ServerConfig struct {
	APIKey      string
	ServerName  string
	Version     string
	ProtocolVer string
}

func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		ServerName:  "artex-middleware",
		Version:     "0.1.0",
		ProtocolVer: "2025-06-18",
	}
}

type Server struct {
	sessions *SessionManager
	catalog  *ToolCatalog
	pipeline Pipeline
	log      *slog.Logger
	config   ServerConfig
}

func NewServer(sessions *SessionManager, catalog *ToolCatalog, pipeline Pipeline, log *slog.Logger, config ServerConfig) *Server {
	return &Server{
		sessions: sessions,
		catalog:  catalog,
		pipeline: pipeline,
		log:      log,
		config:   config,
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		s.handleDeleteSession(w, r)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	const maxBodySize = 1 << 20 // 1 MB
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBodySize))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, NewError(nil, ParseError, "failed to read request body"))
		return
	}
	defer r.Body.Close()

	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, NewError(nil, ParseError, "invalid JSON: "+err.Error()))
		return
	}
	if req.JSONRPC != "2.0" {
		writeJSON(w, http.StatusBadRequest, NewError(req.ID, InvalidRequest, "jsonrpc must be \"2.0\""))
		return
	}

	switch req.Method {
	case "initialize":
		s.handleInitialize(w, r, &req)
	case "notifications/initialized":
		w.WriteHeader(http.StatusAccepted)
	case "tools/list":
		s.handleToolsList(w, r, &req)
	case "tools/call":
		s.handleToolsCall(w, r, &req)
	default:
		writeJSON(w, http.StatusOK, NewError(req.ID, MethodNotFound, "method not found: "+req.Method))
	}
}

func (s *Server) handleInitialize(w http.ResponseWriter, r *http.Request, req *Request) {
	if s.config.APIKey != "" {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+s.config.APIKey {
			writeJSON(w, http.StatusUnauthorized, NewError(req.ID, InvalidRequest, "invalid API key"))
			return
		}
	}

	var params struct {
		ProtocolVersion string `json:"protocolVersion"`
		ClientInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"clientInfo"`
	}
	if req.Params != nil {
		_ = json.Unmarshal(req.Params, &params)
	}

	if params.ProtocolVersion != "" && params.ProtocolVersion != s.config.ProtocolVer {
		writeJSON(w, http.StatusOK, NewError(req.ID, InvalidParams,
			"unsupported protocol version: "+params.ProtocolVersion+", expected "+s.config.ProtocolVer))
		return
	}

	sessionID := s.sessions.Create()

	s.log.Info("mcp session created",
		"session_id", sessionID,
		"client_name", params.ClientInfo.Name,
		"client_version", params.ClientInfo.Version)

	result := map[string]any{
		"protocolVersion": s.config.ProtocolVer,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo": map[string]any{
			"name":    s.config.ServerName,
			"version": s.config.Version,
		},
	}

	w.Header().Set("Mcp-Session-Id", sessionID)
	writeJSON(w, http.StatusOK, NewResponse(req.ID, result))
}

func (s *Server) handleToolsList(w http.ResponseWriter, r *http.Request, req *Request) {
	if !s.requireSession(w, r, req) {
		return
	}

	result := map[string]any{
		"tools": s.catalog.List(),
	}
	writeJSON(w, http.StatusOK, NewResponse(req.ID, result))
}

func (s *Server) handleToolsCall(w http.ResponseWriter, r *http.Request, req *Request) {
	if !s.requireSession(w, r, req) {
		return
	}

	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if req.Params != nil {
		if err := json.Unmarshal(req.Params, &params); err != nil {
			writeJSON(w, http.StatusOK, NewError(req.ID, InvalidParams, "invalid params: "+err.Error()))
			return
		}
	}

	if err := s.catalog.Validate(params.Name, params.Arguments); err != nil {
		writeJSON(w, http.StatusOK, NewError(req.ID, InvalidParams, err.Error()))
		return
	}

	requestID := r.Header.Get("X-Request-Id")
	s.log.Info("tools/call dispatching",
		"tool", params.Name,
		"request_id", requestID,
		"session_id", r.Header.Get("Mcp-Session-Id"))

	result, err := s.pipeline.Dispatch(r.Context(), params.Name, params.Arguments)
	if err != nil {
		s.log.Error("dispatch failed", "tool", params.Name, "error", err)
		errorContent := map[string]any{
			"content": []ContentBlock{{Type: "text", Text: err.Error()}},
			"isError": true,
		}
		writeJSON(w, http.StatusOK, NewResponse(req.ID, errorContent))
		return
	}

	writeJSON(w, http.StatusOK, NewResponse(req.ID, result))
}

func (s *Server) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.Header.Get("Mcp-Session-Id")
	if sessionID == "" {
		http.Error(w, "missing Mcp-Session-Id", http.StatusBadRequest)
		return
	}
	s.sessions.Close(sessionID)
	s.log.Info("mcp session closed", "session_id", sessionID)
	w.WriteHeader(http.StatusOK)
}

func (s *Server) requireSession(w http.ResponseWriter, r *http.Request, req *Request) bool {
	sessionID := r.Header.Get("Mcp-Session-Id")
	if sessionID == "" || !s.sessions.Validate(sessionID) {
		writeJSON(w, http.StatusOK, NewError(req.ID, InvalidRequest, "invalid or missing Mcp-Session-Id"))
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
