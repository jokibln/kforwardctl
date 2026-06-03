# Project Guidelines

These guidelines define how work is done in this repository: project structure, code style, tests, builds, CI, and deployments. They are binding for contributions and serve as execution instructions for AI agents.

## Rule Priority

When rules conflict, resolve in this order (highest first):

1. **Security & Compliance** (Section 11) – never compromise.
2. **Tests must pass** (Section 5) – no merging on red.
3. **Correctness & Idiomatic Go** (Sections 4, 12).
4. **Style & Formatting** (Section 4).

If a rule conflicts with an explicit user request in a task, ask before deviating.

## Definition of Done

A change is considered done only when **all** of the following are true:

- Code compiles cleanly for all target platforms (`go build`).
- `go fmt ./...` and `go vet ./...` produce no diff / no warnings.
- `golangci-lint run` passes (if configured).
- `go test ./... -race` is green; new code is covered by tests.
- Public API changes are documented (GoDoc + README/CHANGELOG).
- No secrets, debug prints, or commented-out code are left behind.
- Commit messages follow conventional commits (Section 9).
- CI pipeline is green.

1. Language Policy

    - All contributions in this repository are made in English. This includes: source code, comments, function/variable names, logs, error messages, tests, documentation (README, TechDocs/MkDocs), commit messages, pull request descriptions, issue texts, and CI/build scripts.
    - Exceptions are only permitted if legal requirements enforce specific wording or external systems/quotes are not available in English. In such cases, please add a short English context sentence.
    - The goal is a consistent, globally understandable repository. Existing German-language content should be migrated to English when the opportunity arises.

2. Project Structure (Go Standards)

   Based on https://github.com/golang-standards/project-layout

```text
   myapp/
   ├── cmd/
   │   └── myapp/            # Main app entry point
   │       └── main.go
   ├── internal/             # Private app/lib code
   │   ├── auth/             # Example: auth logic
   │   └── db/               # Example: DB access
   ├── pkg/                  # Public libs (usable by other projects)
   │   └── utils/
   ├── api/                  # OpenAPI/Swagger, Protobuf, gRPC definitions
   ├── configs/              # Configs (YAML/JSON/TOML) – parsed via kong
   ├── deployments/          # Docker/K8s/Helm
   ├── scripts/              # Scripts (setup/CI/tools)
   ├── web/                  # Frontend/static/templates
   ├── test/                 # Additional test data/utilities
   ├── go.mod
   ├── go.sum
   └── README.md
```

3. Dependencies and Module Maintenance
    - All dependencies must be listed in go.mod.
    - Run commands in this order:
        - go mod download
        - go mod tidy
    - Pinning/version updates via Dependabot/Renovate or manually, but reproducibly.

4. Configuration
    - Use [kong](https://github.com/alecthomas/kong) for configuration and CLI flag parsing (project standard).
    - Define a `Config` struct with kong tags; support CLI flags, environment variables, and config files through kong (no ad-hoc `os.Getenv` calls outside the `Config` struct).
    - Place config file examples under configs/.

5. Code Style and Quality
    - Formatting: go fmt ./...
    - Static analysis: go vet ./...
    - Linting: golangci-lint run (if present in the project). Recommended setup in .golangci.yml.
    - Conventions:
        - Idiomatic Go (Effective Go), meaningful names, small interfaces.
        - Error handling: clear wraps with fmt.Errorf("...: %w", err).
        - Logging: use structured logging (e.g. `slog` or `zap`) exclusively in production code. `fmt.Print*` is only acceptable in CLI output meant for end users (e.g. `--help` output, tool stdout).
        - Concurrency: always propagate `context.Context` as the first function argument for I/O, RPC, and long-running operations. Respect cancellation. Avoid goroutine leaks – every goroutine must have a clear termination condition.

6. Tests
    - Unit tests are mandatory. For performance-critical parts, add benchmarks as well.
    - Execution:
        - Unit/Integration: go test ./... -count=1 -race
        - With coverage: go test ./... -coverprofile=coverage.out -covermode=atomic
        - Benchmarks: go test -bench=. -benchmem ./...
    - Test data lives under test/ or testdata/ next to packages.
    - Use mocks/stubs for external services. For CRUD examples: Postgres with Testcontainer or Docker Compose.

7. Build Requirements
    - A build must be performed before every submit/release.
    - Artifacts are placed under build/ at the project root.
    - Cross-compile examples:
        - Linux:   GOOS=linux   GOARCH=arm64 go build -o build/linux_arm64/myapp ./cmd/myapp
        - macOS:   GOOS=darwin  GOARCH=arm64 go build -o build/darwin_arm64/myapp ./cmd/myapp
    - Optional: provide Makefile targets (build, test, lint, tidy, release).

8. Docker and Deployments
    - A Dockerfile must exist in deployments/. Basic principles:
        - Multi-stage build (builder + runtime, lean base images).
        - Do not run as root; define a HEALTHCHECK.
    - If Kubernetes/Helm is used: keep values and templates under deployments/.

9. Databases
    - For CRUD examples, Postgres is the default choice.
    - Connection parameters are configured through the kong `Config` struct (Section 3), which sources values from CLI flags, environment variables (e.g. POSTGRES_HOST, POSTGRES_DB, POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_SSLMODE), and/or config files.
    - Place migrations under scripts/ or migrations/; run them e.g. with golang-migrate.

10. Branch / Commit / PR Conventions
    - Branch names: feature/..., fix/..., chore/...
    - Commits: conventional commits (feat:, fix:, chore:, docs:, test:, refactor:, build:, ci:) – commit messages in English.
    - PRs: short description, test notes, screenshots/logs if applicable – also in English. CI must be green.

11. CI Recommendations
    - Jobs: tidy, lint, test (with -race and coverage), build (cross-compile), optional release.
    - Publish artifacts (coverage, binaries) as CI artifacts.

12. Security & Compliance
    - Scan dependencies regularly (e.g. govulncheck, Dependabot).
    - Never commit secrets; provide a .env.example, real secrets via CI/secret store.

13. Do Not

    **Code Quality**
    - Do not use `panic` for recoverable errors; always return errors explicitly.
    - Do not use `init()` functions except for narrow, well-known cases (e.g. `database/sql` driver registration). Document the reason in a comment.
    - Do not use `interface{}` / `any` when a concrete type or typed interface is possible.
    - Do not shadow the built-in `err` variable across nested scopes.
    - Do not ignore returned errors (no `_ = someFunc()`).

    **Logging & Output**
    - Do not use `fmt.Print*` for diagnostic or production logging; use structured logging (`slog`/`zap`). User-facing CLI output is the only exception.
    - Do not log sensitive data (tokens, passwords, PII).

    **Dependencies & Modules**
    - Do not add dependencies without updating `go.mod` and `go.sum`.
    - Do not vendor dependencies manually; use `go mod` tooling.
    - Do not import `internal/` packages from other projects (respect Go's `internal/` boundary).

    **Configuration & Secrets**
    - Do not hardcode secrets, API keys, or credentials anywhere in the codebase.
    - Do not commit `.env` files; only commit `.env.example`.
    - Do not read configuration outside of the `Config` struct / kong setup (no ad-hoc `os.Getenv`).

    **Tests**
    - Do not write tests that depend on execution order.
    - Do not use `time.Sleep` in tests; use proper synchronization, channels, or mocks.
    - Do not connect to real external services in unit tests; use mocks/stubs (or Testcontainers for integration tests).

    **Git & CI**
    - Do not commit directly to `main`/`master`; always use a branch + PR.
    - Do not merge PRs with failing CI.
    - Do not force-push to shared branches.

    **Security & Runtime**
    - Do not disable linter suppressions (e.g. `//nolint`) without a documented reason.
    - Do not run containers or processes as `root`.

14. Agent Workflow
    - Before starting work: go mod download && go mod tidy
    - Lint & vet: golangci-lint run (if configured) and go vet ./...
    - Tests: go test ./... -race; benchmarks if performance is affected.
    - Build: cross-compile into build/ as described above.
    - Attach artifacts and briefly document them (CHANGELOG/PR description).
