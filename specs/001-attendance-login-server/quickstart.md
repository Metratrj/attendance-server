# Quickstart: Attendance Login Server

## Prerequisites

- Go 1.23+
- PostgreSQL 15+
- `protoc` compiler (if generating code manually)
- `golang-migrate` CLI (optional, for manual migration running)

## Setup

1. **Clone & Install Dependencies**
   ```bash
   git clone <repo-url>
   cd attendance-server
   go mod download
   ```

2. **Environment Configuration**
   Copy `.env.example` to `.env`:
   ```bash
   cp .env.example .env
   ```
   Edit `.env` with your DB credentials:
   ```env
   DB_CONN_STRING=postgres://user:pass@localhost:5432/attendance_db?sslmode=disable
   PORT=50051
   LOG_LEVEL=info
   ```

3. **Database Setup**
   Ensure PostgreSQL is running.
   ```bash
   # Create database
   createdb attendance_db
   
   # Run migrations
   migrate -path migrations -database "postgres://user:pass@localhost:5432/attendance_db?sslmode=disable" up
   ```

## Running the Server

```bash
go run cmd/server/main.go
```

## Running Tests

```bash
# Unit tests
go test ./internal/...

# Integration tests (requires running DB)
go test ./tests/integration/...
```

## Verifying (Client)

Use `grpcurl` to test the endpoint:

```bash
grpcurl -plaintext -d '{"username": "john_doe", "password": "secure_password"}' localhost:50051 attendance.v1.AttendanceService/Login
```
