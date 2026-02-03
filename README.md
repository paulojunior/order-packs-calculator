# Order Packs Calculator

🔗 **Live Demo:** https://order-packs.fly.dev/  
📘 **API Docs:** [openapi.yaml](openapi.yaml)


## Overview

This service calculates the optimal number of packs required to fulfill an order, given a configurable set of pack sizes.

The order must be fulfilled using only whole packs, following these rules:

1. Minimize total shipped items (avoid unnecessary oversupply)
2. Minimize the number of packs, given rule #1

The core calculation logic is implemented in Go and exposed through a simple HTTP API.

## Quick Start (Docker)

Build and run the service:

```bash
docker build -t order-packs .
docker run -p 8080:8080 order-packs
```

Test the API:

```bash
curl -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"items": 251}'
```

## Problem Definition

### Constraints

- Packs cannot be broken
- Only whole packs can be shipped
- Customers can order any positive number of items

### Example

| Items Ordered | Correct Packs              | Incorrect | Reason     |
|---------------|----------------------------|-----------|------------|
| 1             | 1 × 250                    | 1 × 500   | more items |
| 251           | 1 × 500                    | 2 × 250   | more packs |
| 12001         | 2×5000 + 1×2000 + 1×250    | 3×5000    | more items |

## Architecture

```
Client (curl / UI)
        │
        ▼
  HTTP API (Go)
        │
        ▼
Packer (Domain Logic)
        │
        ▼
Response (packs + metadata)
```

### Design Principles

- **Pure domain logic**: pack calculation is independent from HTTP and configuration
- **Configuration over code**: pack sizes can be changed without recompiling
- **Stateless API**: no persistence or side effects
- **Testable core**: calculation logic is fully unit-tested

## Pack Sizes Configuration

Pack sizes are treated as business configuration, not data.

### Why configuration?

- Pack sizes change infrequently
- They are global rules, not user-specific data
- No need for persistence or auditing

### Configuration file

Pack sizes are loaded at startup from a JSON file.

Example (`packs.json`):

```json
{
  "pack_sizes": [250, 500, 1000, 2000, 5000]
}
```

To change pack sizes:

1. Edit the file
2. Restart the application or container

No code changes required.

## Running Locally (Go)

```bash
# Default settings
go run ./cmd/api

# Custom port and config
go run ./cmd/api -port 3000 -config ./my-packs.json

# Show help
go run ./cmd/api -help
```

## Running with Docker Compose

```bash
docker compose up --build
```

### Custom pack sizes

```bash
docker run -p 8080:8080 \
  -v $(pwd)/my-packs.json:/app/config/packs.json:ro \
  order-packs
```

## Configuration Priority

1. Command-line flags
2. Environment variables
3. Defaults

| Option        | Default                         | Description               |
|---------------|---------------------------------|---------------------------|
| `-port`       | `8080`                          | HTTP server port          |
| `-config`     | `internal/config/packs.json`    | Pack sizes config path    |
| `PORT`        | —                               | HTTP server port (env)    |
| `CONFIG_PATH` | —                               | Pack sizes config path (env) |


### Calculate packs

**Endpoint**

```
POST /api/calculate
```

**Request**

```json
{
  "items": 263
}
```

**Response**

```json
{
  "packs": [
    { "size": 500, "count": 1 },
    { "size": 250, "count": 1 }
  ],
  "total_items": 750,
  "total_packs": 2,
  "oversupply": 487
}
```

Packs are returned sorted by size descending for deterministic output.

### Get pack sizes

**Endpoint**

```
GET /api/pack-sizes
```

**Response**

```json
{
  "pack_sizes": [250, 500, 1000, 2000, 5000]
}
```

## Testing

```bash
# Unit tests
make test

# End-to-end tests
make test-e2e

# All tests
make test-all

# Coverage
make test-cover

# Benchmarks
make bench
```

## Notes

The API includes basic safeguards such as input validation, request size limits and concurrency limits to prevent resource exhaustion.

## Performance

The packer uses dynamic programming and efficiently handles large orders (hundreds of thousands of items) within milliseconds.
