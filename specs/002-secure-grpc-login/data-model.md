# Data Model: Secure gRPC Login

## Entities

### Session Token
- **Type**: String (JWT or Opaque)
- **Description**: returned by the `Login` RPC upon successful authentication.
- **Persistence**: In-memory only (per FR-006).
- **Format**: JSON Web Token (implied by typical usage, but treated as opaque by client).

### TLS Configuration
- **Server Certificate**: X.509 Certificate (PEM encoded).
- **Server Key**: Private key for the certificate (PEM encoded).
- **Client Trust**: System root CA or explicit skip (Insecure mode).

## RPC Messages (from attendance.proto)

### LoginRequest
- `username` (string): User identifier.
- `password` (string): User credentials.

### LoginResponse
- `success` (bool): Authentication status.
- `session_token` (string): The token if success is true.
