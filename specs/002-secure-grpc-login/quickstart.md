# Quickstart: Secure gRPC Login

## Prerequisites

- Go 1.23+
- .NET SDK (matching project requirements)
- `openssl` (for generating test certificates)

## Setup

1.  **Generate Certificates** (for development):
    ```bash
    mkdir -p certs
    openssl req -x509 -newkey rsa:4096 -keyout certs/server.key -out certs/server.crt -days 365 -nodes -subj "/CN=localhost"
    ```

2.  **Run Go Server**:
    ```bash
    # Ensure environment variables or flags point to the certs
    go run cmd/server/main.go --tls-cert certs/server.crt --tls-key certs/server.key
    ```

3.  **Run C# Client**:
    ```bash
    # Standard run (if cert is trusted)
    dotnet run --project Client/LoginAttendee/LoginAttendee.csproj -- --user myuser --pass mypass

    # Insecure run (for self-signed certs)
    dotnet run --project Client/LoginAttendee/LoginAttendee.csproj -- --user myuser --pass mypass --insecure
    ```

## Verification

- **Success**: Client outputs JSON with `success: true` and a `session_token`.
- **Failure**: Client outputs error message or fails to connect.
