# pasteit

A pastebin-inspired REST API built in Go with **Gin**.

Built as a follow-up to learning Go basics — the goal was to get hands-on with building RESTful services in Go and explore concurrency primitives like goroutines, channels, and contexts.

## Features
- REST API routing & middleware with Gin
- Centralized error handling middleware
- JWT authentication with refresh tokens
- Redis caching for read-heavy endpoints
- Rate limiting on spam-prone routes

## Stack
- **Language:** Go
- **Framework:** Gin
- **Caching:** Redis
- **Auth:** JWT (access + refresh tokens)

## Local Setup
```bash
git clone https://github.com/Shikharishere/pasteit.git
cd pasteit
go mod download
```

Configure your environment variables (database, Redis, JWT secrets, etc.), then run:
```bash
go run .
```
