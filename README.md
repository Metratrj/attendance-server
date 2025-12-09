# Attendance Login Server

This is a high-performance Go gRPC server for a school attendance system, handling student login requests, authentication, and attendance recording.

## Features

- Student authentication via gRPC.
- Secure password hashing using Argon2.
- Configurable daily attendance cut-off times.
- Optimized for high concurrency (5,000+ simultaneous logins).
- Records individual login attempts, marking re-logins.

## Getting Started

### Prerequisites

- Go 1.23+
- PostgreSQL 15+
- `protoc` compiler (if generating code manually)
- `golang-migrate` CLI (optional, for manual migration running)

### Setup

1.  **Clone & Install Dependencies**
    ```bash
    git clone https://github.com/metratrj/attendance-server
    cd attendance-server
    go mod download
    ```

2.  **Environment Configuration**
    Create a `.env` file in the project root with the following variables.
    ```env
    APP_ENV=development
    PORT=50051
    DATABASE_URL=postgres://user:password@localhost:5432/attendance_db?sslmode=disable
    LOG_LEVEL=info
    JWT_SECRET=supersecretjwtkey # IMPORTANT: Change this to a strong, random key in production!
    SERVER_SHUTDOWN_TIMEOUT_SECONDS=10
    DB_MAX_CONNS=50
    DB_MIN_CONNS=10
    DB_MAX_CONN_LIFETIME=5m
    DB_MAX_CONN_IDLE_TIME=1m
    DB_HEALTH_CHECK_PERIOD=1m
    ```
    Replace `user`, `password`, and `attendance_db` with your PostgreSQL credentials and database name.

3.  **Database Setup**
    Ensure PostgreSQL is running and create the `attendance_db` database.
    ```bash
    # Example for creating database
    createdb attendance_db

    # Run migrations using the golang-migrate CLI
    migrate -path migrations -database "postgres://user:pass@localhost:5432/attendance_db?sslmode=disable" up
    ```
    *(Replace `user` and `pass` with your DB credentials)*

## Running the Server

```bash
go run cmd/server/main.go
```

The server will start listening on the configured port (default 50051).

## Running Tests

### Unit Tests

```bash
go test ./tests/unit/...
```

### Integration Tests

Requires a running PostgreSQL database configured via `DATABASE_URL` in `.env`.
```bash
go test ./tests/integration/...
```

### Load Tests

Requires a running PostgreSQL database and gRPC server. Also requires a `testuser` with `SecurePassword123!` to be pre-registered in the database for the load test to pass.
```bash
go test ./tests/load/...
```

## Verifying (Client Example)

Use `grpcurl` to test the login endpoint:

```bash
grpcurl -plaintext -d '{"username": "testuser", "password": "SecurePassword123!"}' localhost:50051 attendance.v1.AttendanceService/Login
```
Expected output (example):
```json
{
  "success": true,
  "sessionToken": "a_uuid_string_here"
}
```
