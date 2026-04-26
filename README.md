# RediSetGo 🚀

The ultimate starter kit for mastering in-memory databases and caching through the lens of Go. This project provides a set of **REST HTTP APIs** that allow clients to interact with Redis, making it easy to experiment with various data structures and patterns.

## Features

- **RESTful Interface**: Simple HTTP endpoints to interact with Redis.
- **Key-Value Operations**: Support for basic `SET`, `GET`, `DEL`, and `EXPIRE`.
- **Advanced Data Structures**: APIs for Lists, Sets, Hashes, and Sorted Sets.
- **Pub/Sub & Streams**: Real-time messaging and event streaming examples.
- **Learning focused**: Designed as a playground for developers to understand Redis internals and Go integration.

## Proposed Project Structure

```text
.
├── cmd/
│   └── server/          # REST API server entry point
│       └── main.go
├── internal/            # Private application code
│   ├── api/             # HTTP handlers, middleware, and routing
│   ├── config/          # Configuration management
│   ├── repository/      # Redis interaction logic (DAL)
│   └── service/         # Business logic layer
├── pkg/                 # Public library code (if any)
├── scripts/             # Useful scripts (e.g., Docker Compose for Redis)
├── go.mod               # Go module definition
├── Makefile             # Build and run commands
└── README.md
```

## Getting Started

*(Coming soon: Instructions on how to run the server and use the APIs)*
