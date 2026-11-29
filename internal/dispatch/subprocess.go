package dispatch

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// toolModuleMap maps MCP tool names to AnarCry --modules values.
var toolModuleMap = map[string]string{
	// Individual scan tools (1:1)
	"scan_sqli":          "SQLi",
	"scan_xss":           "XSS",
	"scan_ssrf":          "SSRF",
	"scan_ssti":          "SSTI",
	"scan_idor":          "IDOR",
	"scan_lfi":           "LFI",
	"scan_rce":           "CmdInjection",
	"scan_xxe":           "XXE",
	"scan_cors":          "CORS",
	"scan_csrf":          "CSRF",
	"scan_jwt":           "JWT",
	"scan_auth_bypass":   "AuthFlow",
	"scan_open_redirect": "OpenRedirect",
	"scan_smuggling":     "ReqSmuggling",
	"scan_crlf":          "CRLF",
	"scan_graphql":       "GraphQL",
	"scan_websocket":     "WebSocket",
	"scan_cache_poison":  "CachePoisoning",
	"scan_race_condition":    "RaceCondition",
	"scan_prototype_pollution": "ProtoPollution",

	// Compound scan tools (grouped modules)
	"scan_recon":  "Crawler,Infra",
	"scan_config": "Headers,Actuator",
	"scan_authn":  "JWT,OAuth",
	"scan_crypto": "TLS,PQC",
	"scan_api":    "IDOR,MassAssign,GraphQL",

	// Utility tools
	"crawl_target": "Crawler",
}

// breakerGroupMap maps MCP tool names to circuit breaker groups.
var breakerGroupMap = map[string]string{
	"scan_sqli":          "injection",
	"scan_ssti":          "injection",
	"scan_lfi":           "injection",
	"scan_rce":           "injection",
	"scan_xxe":           "injection",
	"scan_crlf":          "injection",
	"scan_xss":           "xss",
	"scan_prototype_pollution": "xss",
	"scan_idor":          "authz",
	"scan_csrf":          "authz",
	"scan_jwt":           "authn",
	"scan_auth_bypass":   "authn",
	"scan_authn":         "authn",
	"scan_ssrf":          "ssrf",
	"scan_smuggling":     "transport",
	"scan_websocket":     "transport",
	"scan_cache_poison":  "transport",
	"scan_recon":         "recon",
	"crawl_target":       "recon",
	"scan_config":        "config",
	"scan_cors":          "config",
	"scan_open_redirect": "redirect",
	"scan_graphql":       "api",
	"scan_api":           "api",
	"scan_crypto":        "crypto",
	"scan_race_condition": "logic",
	"fuzz_endpoint":      "fuzz",
	"validate_finding":   "exploit",
}

// Subprocess implements Backend by running AnarCry as a child process.
type Subprocess struct {
	jar        string
	java       string
	timeout    time.Duration
	maxRetries int
	logger     *slog.Logger

	versionOnce sync.Once
	versionStr  string
}

func NewSubprocess(jar, java string, timeout time.Duration, maxRetries int, logger *slog.Logger) *Subprocess {
	return &Subprocess{
		jar:        jar,
		java:       java,
		timeout:    timeout,
		maxRetries: maxRetries,
		logger:     logger,
	}
}

func (s *Subprocess) Name() string { return "anarcry" }

func (s *Subprocess) Dispatch(ctx context.Context, tool string, args json.RawMessage) (*Result, error) {
	start := time.Now()

	modules, ok := toolModuleMap[tool]
	if !ok {
		return nil, fmt.Errorf("unknown tool: %s", tool)
	}

	cmdArgs, targetURL, scanTimeout, err := s.buildCmdArgs(modules, args)
	if err != nil {
		return nil, err
	}

	return s.dispatchWithRetry(ctx, tool, targetURL, cmdArgs, scanTimeout, start)
}

func (s *Subprocess) buildCmdArgs(modules string, args json.RawMessage) ([]string, string, int, error) {
	var params struct {
		URL       string `json:"url"`
		AuthToken string `json:"auth_token"`
		Timeout   int    `json:"timeout"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return nil, "", 0, fmt.Errorf("invalid arguments: %w", err)
	}
	if params.URL == "" {
		return nil, "", 0, fmt.Errorf("url is required")
	}

	scanTimeout := int(s.timeout.Seconds())
	if params.Timeout > 0 {
		scanTimeout = params.Timeout
	}

	cmdArgs := []string{
		"-jar", s.jar,
		"--headless",
		"--target", params.URL,
		"--modules", modules,
		"--format", "json",
		"--timeout", strconv.Itoa(scanTimeout),
	}
	if params.AuthToken != "" {
		cmdArgs = append(cmdArgs, "--jwt", params.AuthToken)
	}
	return cmdArgs, params.URL, scanTimeout, nil
}

func (s *Subprocess) dispatchWithRetry(ctx context.Context, tool, targetURL string, cmdArgs []string, scanTimeout int, start time.Time) (*Result, error) {
	backoffs := []time.Duration{0, 500 * time.Millisecond, 2 * time.Second}
	timeoutDur := time.Duration(scanTimeout) * time.Second
	var lastErr error

	for attempt := 0; attempt <= s.maxRetries; attempt++ {
		if err := s.backoffWait(ctx, attempt, backoffs); err != nil {
			return nil, err
		}

		result, err := s.runAttempt(ctx, tool, targetURL, cmdArgs, timeoutDur, attempt, start)
		if result != nil {
			return result, nil
		}
		if err != nil && !isRetryable(err) {
			return nil, err
		}
		if err != nil {
			lastErr = err
		}
	}
	return nil, lastErr
}

func (s *Subprocess) backoffWait(ctx context.Context, attempt int, backoffs []time.Duration) error {
	if attempt == 0 {
		return nil
	}
	idx := attempt - 1
	if idx >= len(backoffs) {
		idx = len(backoffs) - 1
	}
	if backoffs[idx] == 0 {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(backoffs[idx]):
		return nil
	}
}

func (s *Subprocess) runAttempt(ctx context.Context, tool, targetURL string, cmdArgs []string, timeout time.Duration, attempt int, start time.Time) (*Result, error) {
	stdout, stderr, exitCode, err := s.runProcess(ctx, cmdArgs, timeout)
	if err != nil {
		if ctx.Err() != nil {
			return nil, &ScanTimeoutError{Tool: tool, Timeout: timeout}
		}
		if isUnreachable(stderr) {
			return nil, &TargetUnreachableError{Target: targetURL, Cause: extractCause(stderr)}
		}
		crashErr := &ScanCrashError{Tool: tool, ExitCode: exitCode, Stderr: stderr}
		s.logger.Warn("scan attempt failed",
			"tool", tool, "attempt", attempt+1, "exit_code", exitCode, "stderr", truncate(stderr, 500))
		return nil, crashErr
	}

	if exitCode == 2 {
		return nil, &ScanTimeoutError{Tool: tool, Timeout: timeout}
	}

	findings, scanned, parseErr := parseFindingsOutput(stdout)
	if parseErr != nil {
		crashErr := &ScanCrashError{Tool: tool, ExitCode: exitCode, Stderr: "stdout parse error: " + parseErr.Error()}
		s.logger.Warn("finding parse failed", "tool", tool, "attempt", attempt+1, "error", parseErr)
		return nil, crashErr
	}

	return &Result{
		Findings:     findings,
		ScannedCount: scanned,
		DurationMs:   time.Since(start).Milliseconds(),
	}, nil
}

func isRetryable(err error) bool {
	switch err.(type) {
	case *ScanTimeoutError, *TargetUnreachableError:
		return false
	default:
		return true
	}
}

func (s *Subprocess) Available() bool {
	if _, err := os.Stat(s.jar); err != nil {
		return false
	}
	_, err := exec.LookPath(s.java)
	return err == nil
}

func (s *Subprocess) BreakerGroup(tool string) string {
	if g, ok := breakerGroupMap[tool]; ok {
		return g
	}
	return "other"
}

func (sp *Subprocess) DiscoverTools() []Tool {
	sc := scanToolSchema()
	rc := reconToolSchema()
	return []Tool{
		{Name: "scan_sqli", Description: "SQL injection scanner", InputSchema: sc},
		{Name: "scan_xss", Description: "Cross-site scripting scanner", InputSchema: sc},
		{Name: "scan_ssrf", Description: "Server-side request forgery scanner", InputSchema: sc},
		{Name: "scan_ssti", Description: "Server-side template injection scanner", InputSchema: sc},
		{Name: "scan_idor", Description: "Insecure direct object reference scanner", InputSchema: sc},
		{Name: "scan_lfi", Description: "Local file inclusion scanner", InputSchema: sc},
		{Name: "scan_rce", Description: "Remote code execution scanner", InputSchema: sc},
		{Name: "scan_xxe", Description: "XML external entity scanner", InputSchema: sc},
		{Name: "scan_cors", Description: "CORS misconfiguration scanner", InputSchema: sc},
		{Name: "scan_csrf", Description: "Cross-site request forgery scanner", InputSchema: sc},
		{Name: "scan_jwt", Description: "JWT implementation flaw scanner", InputSchema: sc},
		{Name: "scan_auth_bypass", Description: "Authentication bypass scanner", InputSchema: sc},
		{Name: "scan_open_redirect", Description: "Open redirect scanner", InputSchema: sc},
		{Name: "scan_smuggling", Description: "HTTP request smuggling scanner", InputSchema: sc},
		{Name: "scan_crlf", Description: "CRLF injection scanner", InputSchema: sc},
		{Name: "scan_graphql", Description: "GraphQL introspection and injection scanner", InputSchema: sc},
		{Name: "scan_websocket", Description: "WebSocket security scanner", InputSchema: sc},
		{Name: "scan_cache_poison", Description: "Web cache poisoning scanner", InputSchema: sc},
		{Name: "scan_race_condition", Description: "Race condition scanner", InputSchema: sc},
		{Name: "scan_prototype_pollution", Description: "Prototype pollution scanner", InputSchema: sc},
		{Name: "scan_recon", Description: "Full recon: crawl + infrastructure", InputSchema: rc},
		{Name: "scan_config", Description: "Config and information leak scanner", InputSchema: sc},
		{Name: "scan_authn", Description: "Authentication attack surface scanner", InputSchema: sc},
		{Name: "scan_crypto", Description: "Cryptographic flaw scanner", InputSchema: sc},
		{Name: "scan_api", Description: "API-specific vulnerability scanner", InputSchema: sc},
		{Name: "fuzz_endpoint", Description: "HTTP fuzzer", InputSchema: sc},
		{Name: "crawl_target", Description: "Crawl and discover endpoints", InputSchema: rc},
		{Name: "validate_finding", Description: "Validate a finding with exploitation pass", InputSchema: sc},
		{Name: "query_kb", Description: "Query vulnerability knowledge base", InputSchema: sc},
		{Name: "get_oast_url", Description: "Get OAST callback URL", InputSchema: sc},
	}
}

func (s *Subprocess) CacheKey(tool string, args json.RawMessage) (string, string, string) {
	var p struct {
		URL string `json:"url"`
	}
	if json.Unmarshal(args, &p) != nil || p.URL == "" {
		return "scan:unknown:" + tool + ":empty", "neg:unknown:" + tool, "unknown"
	}
	u, _ := url.Parse(p.URL)
	host := "unknown"
	if u != nil {
		host = u.Hostname()
	}
	h := sha256.Sum256([]byte(host))
	ph := paramsHashForCache(args)
	return fmt.Sprintf("scan:%x:%s:%s", h[:16], tool, ph), fmt.Sprintf("neg:%s:%s", host, tool), host
}

func paramsHashForCache(args json.RawMessage) string {
	var m map[string]interface{}
	if json.Unmarshal(args, &m) != nil {
		return "empty"
	}
	delete(m, "url")
	delete(m, "timeout")
	if len(m) == 0 {
		return "empty"
	}
	data, _ := json.Marshal(m)
	h := sha256.Sum256(data)
	return fmt.Sprintf("%x", h[:16])
}

func scanToolSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"url":{"type":"string"},"auth_token":{"type":"string"},"timeout":{"type":"integer","default":120}},"required":["url"]}`)
}

func reconToolSchema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"url":{"type":"string"},"depth":{"type":"integer","default":3},"auth_token":{"type":"string"},"timeout":{"type":"integer","default":120}},"required":["url"]}`)
}

func (s *Subprocess) Version() string {
	s.versionOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, s.java, "-jar", s.jar, "--version") // #nosec G204 // nosemgrep: dangerous-exec-command -- controlled subprocess
		out, err := cmd.Output()
		if err != nil {
			s.versionStr = "unknown"
			return
		}
		s.versionStr = strings.TrimSpace(string(out))
	})
	return s.versionStr
}

func (s *Subprocess) runProcess(ctx context.Context, args []string, timeout time.Duration) (string, string, int, error) {
	cmdCtx, cancel := context.WithTimeout(ctx, timeout+5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(cmdCtx, s.java, args...) // #nosec G204 // nosemgrep: dangerous-exec-command -- controlled subprocess

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			return "", stderr.String(), -1, err
		}
	}

	if exitCode != 0 && exitCode != 2 {
		return stdout.String(), stderr.String(), exitCode, fmt.Errorf("exit code %d", exitCode)
	}

	return stdout.String(), stderr.String(), exitCode, nil
}

// anarcryFinding mirrors AnarCry's Finding JSON shape.
type anarcryFinding struct {
	Module         string  `json:"module"`
	Endpoint       string  `json:"endpoint"`
	Title          string  `json:"title"`
	Severity       string  `json:"severity"`
	Evidence       string  `json:"evidence"`
	Impact         string  `json:"impact"`
	Reproduction   string  `json:"reproduction"`
	Recommendation string  `json:"recommendation"`
	CWE            string  `json:"cwe"`
	CVSSScore      float64 `json:"cvssScore"`
	CVSSVector     string  `json:"cvssVector"`
}

func parseFindingsOutput(stdout string) ([]NormalizedFinding, int, error) {
	stdout = strings.TrimSpace(stdout)
	if stdout == "" || stdout == "[]" {
		return []NormalizedFinding{}, 0, nil
	}

	var raw []anarcryFinding
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		return nil, 0, fmt.Errorf("parse findings JSON: %w", err)
	}

	findings := make([]NormalizedFinding, 0, len(raw))
	endpoints := make(map[string]struct{})
	for _, f := range raw {
		findings = append(findings, NormalizedFinding{
			Title:          f.Title,
			Severity:       f.Severity,
			Endpoint:       f.Endpoint,
			Evidence:       f.Evidence,
			Impact:         f.Impact,
			Reproduction:   f.Reproduction,
			Recommendation: f.Recommendation,
			CWE:            f.CWE,
			CVSSScore:      f.CVSSScore,
			CVSSVector:     f.CVSSVector,
		})
		endpoints[f.Endpoint] = struct{}{}
	}

	return findings, len(endpoints), nil
}

func isUnreachable(stderr string) bool {
	lower := strings.ToLower(stderr)
	return strings.Contains(lower, "unknownhostexception") ||
		strings.Contains(lower, "connection refused") ||
		strings.Contains(lower, "no route to host") ||
		strings.Contains(lower, "name or service not known")
}

func extractCause(stderr string) string {
	lines := strings.Split(stderr, "\n")
	for _, line := range lines {
		lower := strings.ToLower(line)
		if strings.Contains(lower, "exception") || strings.Contains(lower, "error") {
			return strings.TrimSpace(line)
		}
	}
	return truncate(stderr, 200)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
