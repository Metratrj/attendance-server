# Feature Specification: Tutorial and Blog Guide

**Feature Branch**: `004-tutorial-blog`  
**Created**: 2025-12-10  
**Status**: Draft  
**Input**: User description: "I want a step by step tutorial and blog writing on how to create this application."

## Clarifications

### Session 2025-12-10

- Q: How does the tutorial handle users on macOS or Linux given the C# Client is WPF? → A: Teach existing WPF Client (Windows Only). Explicitly mark the tutorial section as "Windows Required" for the client portion.
- Q: How should the tutorial instruct users to run the PostgreSQL database? → A: Docker Container. Instructions will use `docker run` or `docker-compose` to spin up the database.
- Q: Where should the generated tutorial and blog post artifacts (`tutorial.md`, `blog_post.md`) be located within the project? → A: Root `docs/` directory.
- Q: What level of detail is expected for covering the security aspect (TLS certificates) in the tutorial? → A: Practical Steps Only. Focus on commands to generate certs and configure client/server, with minimal theoretical explanation.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Developer Follows Step-by-Step Tutorial (Priority: P1)

A developer wants to recreate the `login_attendee_server` system from scratch to understand gRPC, Go, and C# integration.

**Why this priority**: This is the core request. It empowers others to learn from and contribute to the project, or build similar systems.

**Independent Test**: A developer (or the agent acting as one) follows the instructions in a clean environment and successfully builds a working client-server pair.

**Acceptance Scenarios**:

1. **Given** a clean machine with prerequisites (Go, .NET, Docker for PostgreSQL), **When** the user follows the "Setup" and "Proto Generation" steps, **Then** they have valid generated Go and C# code.
2. **Given** the generated code, **When** the user follows the "Server Implementation" steps, **Then** the Go server compiles and starts listening.
3. **Given** the running server, **When** the user follows the "Client Implementation" steps and runs the client, **Then** the client connects to the server and successfully logs in (or receives expected auth response).

### Edge Cases

- **Environment Differences**: The tutorial MUST explicitly state that the **Client implementation requires Windows** because it uses WPF. Users on macOS/Linux can follow the Server and Protocol sections but cannot run the provided Client code without a Windows environment or VM.
- **Version Mismatches**: What happens if the user has newer/older Go or .NET versions? (Tutorial must specify tested versions).

---

### User Story 2 - Reader Consumes Blog Post Overview (Priority: P2)

A technical reader wants to understand the architectural decisions (gRPC vs REST, Security, Database) without necessarily typing all the code.

**Why this priority**: Provides context and "sell" for the tutorial. It explains the "why" before the "how".

**Independent Test**: Review the blog post for coverage of key architectural components.

**Acceptance Scenarios**:

1. **Given** the blog post, **When** a reader finishes it, **Then** they can explain the high-level data flow between the C# Client, gRPC Server, and PostgreSQL Database.
2. **Given** the blog post, **When** the reader looks for implementation details, **Then** they are directed to the specific sections of the Step-by-Step Tutorial.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The documentation package MUST include a distinct Step-by-Step Tutorial artifact, located in the root `docs/` directory.
- **FR-002**: The documentation package MUST include a distinct Blog Post Overview artifact, located in the root `docs/` directory.
- **FR-003**: The tutorial MUST list all necessary prerequisites (Language SDKs, Compiler tools, IDEs).
- **FR-004**: The tutorial MUST explain the Protocol Buffer definition, explaining messages and services.
- **FR-005**: The tutorial MUST provide command-line instructions for generating gRPC code for both Go and C#.
- **FR-006**: The tutorial MUST explain the Go server structure, specifically `main.go`, `grpc_handler.go`, and **database setup via Docker**.
- **FR-007**: The tutorial MUST explain the C# client structure, specifically the **WPF UI logic**, gRPC channel creation, and calling the service.
- **FR-008**: The tutorial MUST cover the security aspect (TLS certificates) using **practical setup steps** (commands for generation and configuration).
- **FR-009**: The blog post MUST highlight the benefits of using gRPC for this specific use case (type safety, performance) over REST.

### Key Entities

- **Tutorial Guide**: A detailed, technical Markdown document in the root `docs/` directory.
- **Blog Post**: A narrative Markdown document in the root `docs/` directory suitable for publishing on a tech blog.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A user following the tutorial can go from zero to a running "Login" transaction in under 60 minutes (excluding download times).
- **SC-002**: The tutorial contains 100% working code snippets for the "Happy Path" (successful login).
- **SC-003**: The blog post covers 100% of the major components: Client (C#), Server (Go), Protocol (gRPC), and Storage (Postgres).