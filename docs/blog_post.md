# Blog Post: Building Secure Desktop Apps with Go, gRPC, and WPF

## The "Why": gRPC, Go, and WPF

When building modern desktop applications, the choice of backend communication is critical. For our **Login Attendee** system, we chose a stack that maximizes performance, safety, and developer experience.

*   **gRPC over REST**: REST is great, but gRPC offers strict contracts via Protocol Buffers. This means if the server API changes, the client build fails immediately—no more runtime errors due to typoed JSON fields. It also supports streaming and is generally faster due to binary serialization.
*   **Go for Backend**: Go's simplicity and built-in concurrency make it ideal for high-throughput network services. It compiles to a single binary, making deployment trivial.
*   **WPF for Client**: For rich Windows desktop applications, WPF remains a powerful, mature framework with deep OS integration, perfect for internal enterprise tools.

## Architecture Overview

The architecture follows a classic client-server model, secured by industry standards.

1.  **Client (WPF)**: The user enters credentials. The app uses a generated gRPC client stub to invoke the remote method.
2.  **Transport (gRPC/TLS)**: The request is serialized to binary Protobuf format and sent over HTTP/2, encrypted via TLS 1.2/1.3.
3.  **Server (Go)**: The Go service receives the request, deserializes it, and handles the business logic (validation, logging).
4.  **Storage (PostgreSQL)**: The server queries the database (running in Docker) to verify credentials.

```mermaid
graph LR
    User[User] -->|Input| Client[C# WPF Client]
    Client -->|gRPC / TLS| Server[Go Server]
    Server -->|TCP| DB[(Postgres DB)]
```

## Key Highlights

*   **Proto-First Design**: We defined the API *before* writing a single line of code. This serves as the single source of truth for both teams (Frontend/Backend).
*   **Security by Default**: We didn't leave security for later. The tutorial covers generating TLS certificates immediately, ensuring that no plaintext credentials ever leave the client.
*   **Cross-Platform Server**: While the client is Windows-specific, the Go server and Dockerized DB can run anywhere—Linux, macOS, or Windows Server.

## Call to Action

Ready to build this yourself?

We have prepared a comprehensive, step-by-step guide that takes you from zero to a working application. It covers everything from installing the tools to writing the code and running the final build.

👉 **[Read the Full Tutorial](./tutorial.md)**

Clone the repository, follow the guide, and start building secure gRPC applications today!
