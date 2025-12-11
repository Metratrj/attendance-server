# Research: Tutorial and Blog Guide

**Feature Branch**: `004-tutorial-blog`
**Status**: Research Complete

## Decisions

### Documentation Format

- **Decision**: Use Markdown (`.md`) for both the Tutorial and Blog Post.
- **Rationale**: 
    1.  Standard for GitHub repositories (`README.md`, `docs/`).
    2.  Easy to version control and review.
    3.  Rendering support is universal.
- **Alternatives considered**: PDF (hard to version), HTML (too manual), Wiki (separate from code).

### Database Setup Instruction

- **Decision**: Instruct users to use Docker for PostgreSQL.
- **Rationale**:
    1.  Eliminates environment differences (OS versions, dependencies).
    2.  Matches the "Clean Machine" acceptance criteria.
    3.  Easier for users to tear down (just stop container).
- **Alternatives considered**: Local Install (too variable across OSs), Cloud DB (requires credentials/cost).

### Client Platform Scope

- **Decision**: Explicitly target Windows for the Client portion (WPF).
- **Rationale**:
    1.  The existing client is WPF (Windows Presentation Foundation), which is Windows-only.
    2.  Rewriting the client for cross-platform (e.g., MAUI/Avalonia) is out of scope for this documentation task.
    3.  Linux/Mac users can still follow the Server and Protocol sections.

### TLS/Security Instruction Level

- **Decision**: "Practical Steps Only" - provide commands to generate certs and configure them.
- **Rationale**:
    1.  Users want to get it running quickly.
    2.  Deep theory on PKI/TLS is available elsewhere.
    3.  Focus is on *how* to secure gRPC in this specific stack.
