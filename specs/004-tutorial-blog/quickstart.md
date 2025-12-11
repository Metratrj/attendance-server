# Quickstart: Tutorial and Blog

**Feature Branch**: `004-tutorial-blog`

## How to View the Documentation

The documentation artifacts are located in the `docs/` directory of the repository root.

1.  **Tutorial**: Open `docs/tutorial.md`.
    *   Best viewed in a Markdown reader or GitHub.
    *   Follow steps sequentially.

2.  **Blog Post**: Open `docs/blog_post.md`.

## Running the Examples

The tutorial guides you to build the application found in this repository.

- **Server**: `cmd/server`
- **Client**: `Client/LoginAttendee`

To run the completed project instead of building it:

1.  **Start DB**: `docker compose up -d` (ensure `docker-compose.yml` exists or follow tutorial to run container manually).
2.  **Start Server**: `go run cmd/server/main.go`
3.  **Start Client**: Open `Client/LoginAttendee.slnx` in Visual Studio and run.
