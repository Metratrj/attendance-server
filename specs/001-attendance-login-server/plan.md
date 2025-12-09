# Implementation Plan: Attendance Login Server

**Branch**: `001-attendance-login-server` | **Date**: 2025-12-09 | **Spec
**: [specs/001-attendance-login-server/spec.md](spec.md)
**Input**: Feature specification from `/specs/001-attendance-login-server/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/commands/plan.md` for the
execution workflow.

## Summary

Build a high-performance Go gRPC server to handle student attendance logins. The server authenticates students against a
PostgreSQL database using secure password hashing, records attendance with "present/late" logic based on configurable
cut-off times, and is optimized to handle 5,000+ concurrent connections.

## Technical Context

**Language/Version**: Go 1.23
**Primary Dependencies**:

- `google.golang.org/grpc` (gRPC)
- `google.golang.org/protobuf` (Protobuf)
- `github.com/jackc/pgx/v5` (PostgreSQL Driver - High Performance)
- `golang.org/x/crypto/argon2` (Password Hashing)
- `github.com/golang-migrate/migrate/v4` (Migrations)
- `github.com/caarlos0/env/v9` (Config)
- `log/slog` (Structured Logging)
  **Storage**: PostgreSQL
  **Testing**: `testing` (std lib), `github.com/stretchr/testify` (assertions), `go.uber.org/mock` (mocking)
  **Target Platform**: Cross-platform (Dev: Windows, Prod: Linux Container)
  **Project Type**: Single Service (gRPC Server)
  **Performance Goals**: <200ms p95 latency, 5,000 concurrent connections, <1% error rate.
  **Constraints**: Atomic transactions for attendance recording, strict concurrency safety.
  **Scale/Scope**: ~5,000 students, daily login bursts.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I. Code Quality**: Go standard formatting (`gofmt`) and linting (`golangci-lint`) will be enforced.
- **II. Testing Standards**: Mandatory test-first approach. Unit tests for services, integration tests for
  repositories/handlers.
- **III. User Experience**: gRPC errors will map to standard codes (e.g., `Unauthenticated`, `InvalidArgument`) with
  clear messages.
- **IV. Performance**: Architecture chosen (Go + pgx) specifically for high concurrency reqs (Principle IV).
- **V. Governance**: Semantic versioning for API contracts. Slog/Zap for observability (Principle V).

## Project Structure

### Documentation (this feature)

```text
specs/001-attendance-login-server/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output (Proto files)
└── tasks.md             # Phase 2 output
```

### Source Code (repository root)

```text
cmd/
└── server/
    └── main.go           # Entry point

internal/
├── config/               # Configuration loading
├── domain/               # Domain models & interfaces
├── service/              # Business logic (Auth, Attendance)
├── repository/           # Database access (PostgreSQL/pgx)
└── handler/              # gRPC handlers (Adapter layer)

pkg/
├── protocol/             # Generated gRPC code (Go)
└── util/                 # Shared utilities (Hashing, etc.)

migrations/               # SQL migration files

tests/
├── integration/          # End-to-end gRPC/DB tests
└── unit/                 # Domain logic tests
```

**Structure Decision**: Standard Go Project Layout (cmd/internal/pkg) to enforce separation of concerns and
encapsulation of business logic.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|--------------------------------------|
| N/A       |            |                                      |