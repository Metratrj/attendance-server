# Research: Secure gRPC Login

**Status**: In Progress
**Branch**: `002-secure-grpc-login`

## Technical Context & Unknowns

### 1. Protobuf Definition Mismatch
- **Context**: The `LoginAttendee.csproj` currently references `../protos/timetrack.proto`.
- **Requirement**: Spec requires generating stubs from `attendance.proto`.
- **Investigation**: Check if `timetrack.proto` is the same as `attendance.proto` or a different file.
- **Decision**: The C# project should be updated to include `attendance.proto` (likely copying it or linking it) to fulfill the login requirement.
- **Action**: Add `attendance.proto` to `Client/protos/` (or link to it) and update `.csproj`.

### 2. TLS Implementation Strategy
- **Context**: Go server needs to serve over TLS, C# client needs to consume over TLS.
- **Requirement**: Support self-signed certificates for development (insecure flag).
- **Go Server**: Use `credentials.NewServerTLSFromFile(certFile, keyFile)`.
- **C# Client**:
    - **Standard**: `GrpcChannel.ForAddress("https://...")`.
    - **Insecure**: `GrpcChannelOptions { HttpHandler = new HttpClientHandler { ServerCertificateCustomValidationCallback = HttpClientHandler.DangerousAcceptAnyServerCertificateValidator } }` when flag is set.
- **Certificates**: Generate `server.crt` and `server.key` using `openssl` or a helper script. Ideally, place them in a `certs/` directory ignored by git (or strictly for dev in `test-certs/`).

### 3. C# Project Target Framework
- **Context**: `.csproj` targets `net10.0-windows`.
- **Observation**: This is an unusually high version (current stable is .NET 9).
- **Decision**: Proceed with `net10.0-windows` as configured, assuming the environment supports it.

## Decisions Log

- **D-001**: Use `attendance.proto` as the source of truth for the Login RPC.
- **D-002**: Implement a helper function in C# to toggle certificate validation based on the command-line flag.
- **D-003**: Generate self-signed certificates for local testing and place them in `certs/`.
