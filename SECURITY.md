# Security Policy

## Supported Versions

| Version | Supported |
|---|---|
| 0.1.x (current) | Yes |

## Reporting a Vulnerability

If you discover a security vulnerability in the gateway, **do not open a public issue**.

Instead, report it privately:

1. **Email**: Send details to the project maintainer directly
2. **Include**: Description, reproduction steps, potential impact, and suggested fix if available
3. **Response time**: We aim to acknowledge within 48 hours and provide a fix timeline within 7 days

## Scope

This gateway handles security-sensitive operations:

- **MCP (Model Context Protocol) session management** -- session hijacking, session fixation
- **API key validation** -- bypass, timing attacks
- **Subprocess execution** -- command injection via tool arguments
- **Cache poisoning** -- cache key collisions, negative cache abuse
- **Circuit breaker manipulation** -- intentional tripping to deny service
- **Rate limiter bypass** -- circumventing scan throttling

## Security Considerations

### Input Validation

- Tool names are validated against a fixed catalog before dispatch
- Tool arguments are validated against JSON schemas before execution
- URLs are parsed and validated before being passed to subprocess
- No user input is interpolated into shell commands -- arguments are passed via `exec.Command` args array

### Authentication

- MCP sessions require a valid `Mcp-Session-Id` header for all calls except `initialize`
- Optional `GATEWAY_API_KEY` gates who can establish new sessions
- Session IDs are UUID v4, generated with `crypto/rand`

### Network

- The gateway should not be exposed to the public internet without additional hardening (TLS termination, Web Application Firewall, IP allowlist)
- The gateway runs on the Docker internal network, accessible only from the ARTEX (AI Runtime Task Executor) orchestrator
- See the deployment documentation in the ARTEX project for network isolation guidance

### Dependencies

- Minimal dependency tree: go-redis, uuid, godotenv, x/time
- No CGO (C-Go interop) dependencies (pure Go binary)
- Dependencies are pinned in `go.sum`

## Security Scanning

```bash
# Dependency vulnerabilities
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...

# Static analysis
go vet ./...
```
