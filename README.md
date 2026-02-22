# DateDrop

A Go-based backend service for a dating system that matches users based on compatibility scores.

## Overview

DateDrop provides a RESTful API for creating and managing match records between two users. It is built using only the Go standard library — no external web frameworks — and uses an in-memory store for fast development iteration.

## Features

- Create, read, update, and delete match records
- Thread-safe in-memory storage
- Mock data ingestion for testing and development
- System reset endpoint for clearing all data
- Comprehensive unit and integration test suite

## API Endpoints

| Method | Path              | Description                  |
|--------|-------------------|------------------------------|
| POST   | `/datedrops`      | Create a new match           |
| GET    | `/datedrops`      | List all matches             |
| GET    | `/datedrops/{id}` | Get a specific match by ID   |
| PUT    | `/datedrops/{id}` | Update a match               |
| DELETE | `/datedrops/{id}` | Delete a match               |
| POST   | `/reset`          | Clear all data (system reset)|

## Data Model

```json
{
  "id":         "string",
  "user1_id":   "string",
  "user2_id":   "string",
  "score":      0.85,
  "created_at": "2026-02-22T00:00:00Z",
  "updated_at": "2026-02-22T00:00:00Z"
}
```

**Validation rules:**
- `user1_id` and `user2_id` are required
- `score` must be between `0.0` and `1.0` inclusive

## Project Structure

```
.
├── cmd/
│   ├── verification/         # Verification scripts
│   ├── verification_api/     # API verification tests
│   └── verification_final/   # Final verification
├── internal/
│   └── datedrop/
│       ├── model.go          # DateDrop struct and validation
│       ├── store.go          # Thread-safe in-memory storage
│       ├── api.go            # HTTP handlers
│       ├── ingest.go         # Mock data ingestion
│       └── *_test.go         # Unit and integration tests
├── conductor/                # Project documentation and planning
├── go.mod
└── README.md
```

## Getting Started

**Prerequisites:** Go 1.21+

**Run the tests:**

```bash
go test ./...
```

**Run the server** (add a `main.go` entry point or use the verification commands):

```bash
go run ./cmd/...
```

## Architecture

- **No external dependencies** — built entirely on the Go standard library
- **Interface-based storage** — the store is defined as an interface, making it easy to swap implementations or mock in tests
- **Thread safety** — `sync.RWMutex` protects all concurrent access to in-memory data
- **Test-Driven Development** — tests are written before implementation; target coverage is >80%

## Tech Stack

| Category     | Choice                      |
|--------------|-----------------------------|
| Language     | Go                          |
| HTTP         | `net/http` (standard library)|
| Storage      | In-memory (`map` + `sync.RWMutex`) |
| Testing      | `testing` (standard library) |
