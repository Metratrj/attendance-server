# Research & Decisions: Attendance Login Server

**Feature**: `001-attendance-login-server`
**Date**: 2025-12-09

## Decisions

### 1. Language & Runtime

- **Decision**: Go 1.23
- **Rationale**: Latest stable version, offers performance improvements and standard library features like `log/slog`
  and `slices`.
- **Alternatives**: Go 1.22 (Acceptable), older versions (Rejected due to EOL).

### 2. Database Driver

- **Decision**: `github.com/jackc/pgx/v5`
- **Rationale**: High-performance PostgreSQL driver for Go. Supports connection pooling, native types, and is
  significantly faster than `lib/pq` (which is in maintenance mode). Essential for meeting SC-001 (<200ms) and SC-002 (
  5000 concurrent).
- **Alternatives**: `lib/pq` (Rejected: slower, maintenance mode), `gorm` (Rejected: ORM overhead impacts performance
  goals).

### 3. Password Hashing

- **Decision**: `golang.org/x/crypto/argon2`
- **Rationale**: Industry standard for secure password hashing. Resistant to GPU/ASIC attacks.
- **Alternatives**: `bcrypt` (Acceptable but Argon2 is more modern/configurable), `scrypt`.

### 4. Structured Logging

- **Decision**: `log/slog` (Standard Library)
- **Rationale**: Zero-dependency structured logging introduced in Go 1.21. Performance is sufficient for the target
  scale, and it adheres to "Standard Library First" philosophy.
- **Alternatives**: `uber-go/zap` (Rejected: adds dependency, overkill unless slog proves insufficient), `logrus` (
  Rejected: slower, in maintenance).

### 5. Configuration Management

- **Decision**: `github.com/caarlos0/env/v9` + `github.com/joho/godotenv`
- **Rationale**: Type-safe environment variable parsing. Lightweight and follows 12-Factor App principles. `godotenv`
  used for local `.env` file loading.
- **Alternatives**: `spf13/viper` (Rejected: too heavy/complex for this scope).

### 6. Database Migrations

- **Decision**: `github.com/golang-migrate/migrate/v4`
- **Rationale**: Robust, widely used, supports CLI and library usage, handles dirty states well.
- **Alternatives**: `pressly/goose` (Good alternative), `tern`.

### 7. Testing Framework

- **Decision**: Standard `testing` + `github.com/stretchr/testify` (assertions) + `go.uber.org/mock` (mocking)
- **Rationale**: Standard library is preferred. Testify adds necessary assertion sugar. Uber-go/mock is the standard for
  generating mocks from interfaces (critical for service/repo layer testing).

## Open Questions Resolved

- **Migration Tool**: Selected `golang-migrate`.
- **Config Loader**: Selected `caarlos0/env`.
- **Logging**: Selected `log/slog`.
