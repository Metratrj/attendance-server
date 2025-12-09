---
description: "Task list template for feature implementation"
---

# Tasks: Attendance Login Server

**Input**: Design documents from `/specs/001-attendance-login-server/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests are MANDATORY per Constitution Principle II.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Single project**: `cmd/`, `internal/`, `pkg/`, `tests/` at repository root
- **Migrations**: `migrations/` at repository root

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [x] T001 Create project structure (cmd/, internal/, pkg/) per plan.md
- [x] T002 Initialize Go project with `go mod init` and dependencies (pgx, grpc, slog, argon2)
- [x] T003 [P] Configure linting (golangci-lint) and formatting tools

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T004 Setup database schema migration framework (golang-migrate) in internal/repository/db.go
- [x] T005 [P] Implement configuration loading (env/godotenv) in internal/config/config.go
- [x] T006 [P] Setup structured logging (log/slog) in internal/logging/logger.go
- [x] T007 Create base database connection logic (pgx pool) in internal/repository/postgres.go
- [x] T008 [P] Generate gRPC code from contracts/attendance.proto to pkg/protocol/v1/attendance.pb.go
- [x] T009 [P] Create initial SQL migration for Students table in migrations/001_create_students.up.sql
- [x] T009a [P] Create SQL migration for DailyConfigurations table in migrations/001a_create_configs.up.sql

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - Student Login & Attendance Recording (Priority: P1) 🎯 MVP

**Goal**: Enable students to log in and record their attendance timestamp.

**Independent Test**: Simulate client login request, verify success token and DB record creation.

### Tests for User Story 1 (MANDATORY per Constitution) ⚠️

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [x] T010 [P] [US1] Create unit tests for Password Hashing in tests/unit/hash_test.go
- [x] T011 [P] [US1] Create integration test for Login RPC in tests/integration/login_test.go
- [x] T012 [P] [US1] Create repository integration tests for Student/Attendance ops in
  tests/integration/repository_test.go

### Implementation for User Story 1

- [x] T013 [P] [US1] Implement Password Hashing utility (Argon2) in pkg/util/hash.go
- [x] T014 [US1] Implement StudentRepository (Find, Verify) in internal/repository/student_repo.go
- [x] T015 [US1] Implement AttendanceRepository (Create) in internal/repository/attendance_repo.go
- [x] T015a [US1] Implement ConfigRepository (GetLateCutoff) in internal/repository/config_repo.go
- [x] T016 [US1] Implement AuthService (Login logic, use ConfigRepo) in internal/service/auth_service.go
- [x] T017 [US1] Implement gRPC Login Handler in internal/handler/grpc_handler.go
- [x] T018 [US1] Add validation for LoginRequest (including complex password & common password check) in
  internal/handler/validation.go
- [x] T019 [US1] Update SQL migration to include AttendanceRecords table in migrations/002_create_attendance.up.sql

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - High Concurrency Handling (Priority: P2)

**Goal**: Optimize system to handle 5,000+ concurrent connections efficiently.

**Independent Test**: Load test with 1000+ concurrent requests, verify <200ms p95 latency.

### Tests for User Story 2 (MANDATORY per Constitution) ⚠️

- [x] T020 [P] [US2] Create concurrent load test script in tests/load/concurrent_login_test.go

### Implementation for User Story 2

- [x] T021 [US2] Optimize PGX connection pool settings (MaxConns) in internal/config/db_config.go
- [x] T022 [US2] Implement context cancellation/timeout handling in internal/handler/grpc_handler.go
- [x] T023 [US2] Add indexes for attendance queries in migrations/003_add_indexes.up.sql
- [x] T024 [US2] Implement connection draining/graceful shutdown in cmd/server/main.go

**Checkpoint**: System handles high concurrency loads

---

## Phase N: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [x] T025 [P] Update README.md with setup and running instructions
- [x] T026 [P] Add detailed comments to public interfaces
- [x] T027 Run full security audit on password hashing implementation
- [x] T028 Validate "Duplicate Login" logic (re-login flag) implementation details

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Story 1 (P1)**: Depends on Foundational phase completion
- **User Story 2 (P2)**: Depends on Foundational phase completion (can run after US1 or in parallel if carefully
  managed, but US1 logic needed for load testing)

### User Story Dependencies

- **User Story 1 (P1)**: Core feature, depends on Schema/Auth foundations.
- **User Story 2 (P2)**: Optimization phase, technically independent code but logically follows US1 implementation to
  test real paths.

### Within Each User Story

- Tests MUST be written and FAIL before implementation
- Domain/Models before Services
- Services before Handlers
- Handlers before Integration wiring

### Parallel Opportunities

- Setup tasks T001-T003 can run in parallel
- Foundational tasks T005, T006, T008, T009 can run in parallel
- US1 Tests T010-T012 can run in parallel
- US1 Repository T014/T015 and Hashing T013 can run in parallel

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: User Story 1 (Login works!)
4. **STOP and VALIDATE**: Verify login success and DB record creation.

### Performance Hardening (User Story 2)

1. Run T020 (Load Test) -> Observe baseline.
2. Implement US2 optimizations.
3. Re-run T020 -> Verify <200ms p95 latency.

