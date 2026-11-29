# Contributing to artex-middleware

Thank you for your interest in contributing. This guide covers the workflow and standards for submitting changes.

## Prerequisites

- Go 1.22+ (developed with 1.26)
- Redis (optional -- the middleware degrades gracefully without it)
- A working JDK 21+ and AnarCry shadow JAR for integration testing

## Getting Started

```bash
git clone https://github.com/effront/artex-middleware.git
cd artex-middleware
cp .env.example .env
go build -o middleware ./cmd/server
```

## Development Workflow

1. Create a feature branch from `main`:
   ```bash
   git checkout -b feat/your-feature main
   ```
2. Make your changes.
3. Run tests:
   ```bash
   go test ./...
   ```
4. Build and verify:
   ```bash
   go build -o middleware ./cmd/server
   ```
5. Open a pull request against `main`.

## Code Style

- Follow standard Go conventions (`gofmt`, `go vet`).
- Keep functions focused and short.
- Use meaningful variable and function names.
- Error messages should be lowercase, no trailing punctuation.
- No emdash or endash characters -- use `--` or `-` instead.

## Adding a New Backend

The middleware is designed to be backend-agnostic. To add a new scanner backend:

1. Implement the `dispatch.Backend` interface in `internal/dispatch/`:
   ```go
   type Backend interface {
       Name() string
       Dispatch(ctx context.Context, tool string, args json.RawMessage) (*Result, error)
       Available() bool
       Version() string
       DiscoverTools() []Tool
       BreakerGroup(tool string) string
       CacheKey(tool string, args json.RawMessage) (cacheKey, negativeKey, targetHost string)
   }
   ```
2. Register your backend in `cmd/server/main.go` based on a `BACKEND_TYPE` env var or similar mechanism.
3. Your `DiscoverTools()` returns the tool catalog the MCP server exposes.
4. Your `BreakerGroup()` maps tools to failure domains for circuit breaking.
5. Your `CacheKey()` controls cache key derivation from your tool's arguments.

## Commit Messages

- Use conventional-commit style: `feat:`, `fix:`, `refactor:`, `docs:`, `test:`, `chore:`.
- Keep the subject line under 72 characters.
- Do not add Co-Authored-By or attribution lines.

## Pull Requests

- One logical change per PR.
- Include a summary of what changed and why.
- Reference related issues if applicable.
- Ensure the build passes before requesting review.

## Security

If you discover a security vulnerability, do **not** open a public issue. See [SECURITY.md](SECURITY.md) for responsible disclosure instructions.

## License

By contributing, you agree that your contributions will be licensed under the same license as the project.
