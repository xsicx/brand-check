# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
make test          # Run all tests (go mod tidy + go test ./...)
make lint          # Lint (go mod tidy + golangci-lint run)

# Run a single test
go test ./internal/adapter/checker/github/ -run TestCheckAvailable

# Build
go build ./cmd/brandcheck/

# Run
go run ./cmd/brandcheck/ acme
go run ./cmd/brandcheck/ acme --format json --platforms github,twitter
```

## Architecture

Clean architecture Go CLI (module `github.com/xsicx/brandcheck`, Go 1.26.1) that checks brand name availability across social platforms and domains.

**Layer dependency: domain <- usecase <- adapters/infrastructure <- cmd**

- **`internal/domain/`** — Pure types with zero external deps. Key interfaces: `Checker` (platform availability check), `NameValidator` (optional per-platform validation), `Cache`. Key types: `Status` (Available/Taken/Error), `Platform`, `CheckResult`, `BrandQuery`.
- **`internal/usecase/`** — `CheckBrandUseCase` orchestrates validation, caching, platform filtering, and check dispatch. Produces `CheckFunc` closures for the TUI or runs checks sequentially for JSON/plain output.
- **`internal/adapter/checker/`** — 11 checkers (7 social + 4 domain TLDs) registered via `Registry` in `registry.go`. Social checkers use the shared `probe` package for HTTP probing. Domain checkers use WHOIS. Each checker lives in its own subpackage.
- **`internal/adapter/cache/`** — In-memory cache with TTL and RWMutex. Session-scoped.
- **`internal/infrastructure/`** — `config/` parses CLI flags + env vars via Cobra. `http/` builds a shared HTTP client. `whois/` wraps the WHOIS library behind a `WHOISClient` interface.
- **`internal/ui/`** — Bubble Tea v2 interactive TUI. Model/Update/View pattern with concurrent checks via `tea.Cmd`.
- **`internal/output/`** — `json.go` and `plain.go` render results for non-TUI modes.
- **`cmd/brandcheck/main.go`** — Entry point. Wires all dependencies, dispatches to TUI or sequential mode based on `--format` flag.

**Output modes:** `--format tui` (default, interactive), `--format json`, `--format plain`.

**Exit codes:** 0 = success, 1 = one or more checks errored, 2 = invalid input (`InputError`).

## Adding a New Checker

1. Create `internal/adapter/checker/<platform>/<platform>.go` implementing `domain.Checker` (and optionally `domain.NameValidator`).
2. Register it in `internal/adapter/checker/registry.go` inside `NewDefaultRegistry()`.
3. Add tests using `httptest.NewServer` for HTTP-based checkers or a mock WHOIS client for domain checkers.

## Coding Rules

- **No comments.** Do not add `//` or `/* */` comments anywhere — no doc comments, no inline comments, no section markers. Code should be self-documenting through clear naming.
- **Clean architecture.** Respect layer boundaries: domain has zero external deps, usecase depends only on domain interfaces, adapters implement domain interfaces, cmd wires everything.
- **Best practices.** Follow Go idioms: accept interfaces / return structs, table-driven tests, functional options, compile-time interface checks (`var _ Interface = (*Type)(nil)`).

## Testing Conventions

- All checkers are tested with `httptest.NewServer` to mock HTTP responses.
- WHOIS client is interface-based (`WHOISClient`) for testability.
- The `MemoryCache` has an injectable `now` function for time-dependent tests.
- Usecase tests use mock checkers that implement `domain.Checker`.
