# Data Model: Tutorial and Blog Guide

**Feature Branch**: `004-tutorial-blog`

## Overview

This feature does not introduce new software entities. Instead, it defines the structure of the documentation artifacts.

## Artifact 1: Step-by-Step Tutorial (`docs/tutorial.md`)

### Structure

1.  **Introduction**
    *   Goal: Build a Secure Login System with Go and C#.
    *   Prerequisites: Go, .NET SDK, Docker, VS Code/Visual Studio.
2.  **Part 1: The Contract (Protocol Buffers)**
    *   Explanation of `attendance.proto`.
    *   Services (`AuthService`) and Messages (`LoginRequest`, `LoginResponse`).
    *   **Action**: Generate code for Go and C#.
3.  **Part 2: The Server (Go)**
    *   Project Structure Setup.
    *   Database Setup (Docker `docker run postgres`).
    *   Implementation: `main.go`, `grpc_handler.go`.
    *   **Action**: Run server and verify database connection.
4.  **Part 3: The Client (C# WPF)**
    *   *Note: Windows Required*.
    *   Project Setup (WPF .NET).
    *   gRPC Channel Creation.
    *   UI Implementation (Login Form).
    *   **Action**: Connect Client to Server (Plaintext initially or skip to TLS).
5.  **Part 4: Security (TLS)**
    *   Generating Certificates (OpenSSL or step-by-step tool).
    *   Configuring Server Creds.
    *   Configuring Client Creds.
6.  **Conclusion & Next Steps**

## Artifact 2: Blog Post Overview (`docs/blog_post.md`)

### Structure

1.  **Title**: "Building Secure Desktop Apps with Go, gRPC, and WPF".
2.  **The "Why"**:
    *   Why gRPC over REST? (Type safety, performance, streaming).
    *   Why Go for Backend? (Concurrency, simplicity).
    *   Why WPF? (Native Windows experience).
3.  **Architecture Diagram (Mermaid)**:
    *   Client <--(gRPC/TLS)--> Server <--(TCP)--> PostgreSQL.
4.  **Key Highlights**:
    *   Proto-first design.
    *   Secure by default (TLS).
5.  **Call to Action**:
    *   Link to `tutorial.md` for the full code.
