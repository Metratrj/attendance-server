# Tasks: Secure gRPC Login

**Branch**: `002-secure-grpc-login`
**Status**: Pending

## Phase 1: Setup

*Goal: Prepare environment and generate necessary certificates.*

- [x] T001 Generate self-signed TLS certificates for development in `certs/` (server.crt, server.key)
- [x] T002 Copy `attendance.proto` to `Client/protos/attendance.proto`
- [x] T003 Update `Client/LoginAttendee/LoginAttendee.csproj` to include `Client/protos/attendance.proto` and ensure stub generation

## Phase 2: Foundational

*Goal: Ensure Go server supports TLS.*

- [x] T004 Modify `cmd/server/main.go` to accept TLS certificate and key paths via flags
- [x] T005 Update `cmd/server/main.go` to serve gRPC over TLS using `credentials.NewServerTLSFromFile`

## Phase 3: User Story 1 - Secure Login (Priority P1)

*Goal: Client can connect securely and authenticate.*

**Independent Test**: Run client with valid credentials against TLS server and verify JSON output.

- [x] T006 [P] [US1] Create `Client/LoginAttendee/Program.cs` argument parser (flags: user, pass, insecure, server)
- [x] T006a [P] [US1] Create unit tests for argument parser in `Client/LoginAttendee/Tests/ArgumentParserTests.cs`
- [x] T007 [P] [US1] Implement TLS logic in `Client/LoginAttendee/LoginService.cs` (handle `--insecure` with `HttpClientHandler`)
- [x] T008 [US1] Implement Login RPC call in `Client/LoginAttendee/LoginService.cs` using generated stubs
- [x] T009 [US1] Implement JSON output logic in `Client/LoginAttendee/Program.cs` for successful/failed login

## Phase 4: User Story 2 - Token Handling (Priority P2)

*Goal: Token is extracted and stored in memory.*

**Independent Test**: Verify via logs or debugger that token is retained.

- [x] T010 [US2] Update `Client/LoginAttendee/LoginService.cs` to return a `Session` object/struct containing the token
- [x] T011 [US2] Ensure `Client/LoginAttendee/Program.cs` stores the session token in an in-memory variable after login (even if just to print it)

## Phase 5: Polish & Cross-Cutting

*Goal: Ensure robustness and cleanup.*

- [x] T012 Add error handling for connection failures (e.g., handshake errors) in `Client/LoginAttendee/Program.cs`
- [x] T013 Add .gitignore entry for `certs/` to prevent committing secrets
- [x] T014 Create integration test script (e.g., PowerShell or Go test) to verify successful login and rejection of invalid certs

## Dependencies

1. **Setup (T001-T003)** must be complete before **Foundational (T004-T005)** or **US1 (T006-T009)**.
2. **Foundational (T004-T005)** is required for end-to-end testing of **US1**.
3. **US1 (Secure Login)** must be complete before **US2 (Token Handling)** as token acquisition is a prerequisite.

## Implementation Strategy

- **Step 1**: Generate certs and update proto definitions.
- **Step 2**: Update Go server to support TLS.
- **Step 3**: Implement C# client structure (args, TLS config, RPC call).
- **Step 4**: Verify end-to-end secure login.
