# CLAUDE.md

This file provides guidance to Claude Code when working in this repository.

## Build and development commands

```bash
make run          # Build the binary, start MongoDB, and run the API
make build        # Compile the binary to bin/api
make fmt          # Run go fmt ./...
make vet          # Run go vet ./...
make docker-up    # Start MongoDB with Compose
make docker-down  # Stop the containers
```

## Test commands

```bash
make test                                      # Unit tests (./internal/...)
make test-e2e                                  # End-to-end tests (requires Docker and testcontainers)
make bench                                     # Run benchmarks
go test ./internal/classes/...                # Test one module
go test -run TestListClasses ./internal/classes/ # Run one test
go test -tags e2e -v .                         # Run end-to-end tests directly
```

## Architecture

Go REST API for Dungeons & Dragons 5th Edition, following **hexagonal
architecture**. The `classes` module is the reference implementation for other
domain modules.

### Module structure (ports and adapters)

```
internal/<module>/
├── models.go            # Domain models (Class, Subclass)
├── ports.go             # Repository port (interface defined by the domain)
├── service.go           # Business logic, depends on the Repository interface
├── errors.go            # Domain-specific error helpers
├── outbound/
│   └── mongo.go         # MongoDB repository adapter
└── inbound/
    ├── http.go          # HTTP adapter (depends on a service interface)
    └── responses.go
```

### Wiring flow

`cmd/api/main.go` → `internal/app/app.go` opens one MongoDB client and creates
the class repository with `outbound.NewMongoRepository(db, edition)`, then wires
`svc := module.NewService(repo, logger)` → `handler := inbound.NewHandler(svc)`
→ mounts `r.Mount("/v1/<module>", handler.Routes())`.

### Shared utilities (`internal/shared/`)

- **errors.go**: `AppError` wraps an HTTP status and JSON error response.
  Constructors: `NewBadRequestError`, `NewNotFoundError`, and
  `NewInternalError`.
- **httputil.go**: `WriteJSON(w, status, data)` and `WriteError(w, err)`;
  `WriteError` logs 5xx errors at Error level and 4xx errors at Warn level.
- **pagination.go**: `ListFilter` parses query parameters (`name`, `source`,
  `sort`, `$limit`, and `$offset`). The default limit is 20 and the maximum is
  100. `source` can be repeated.
- **validation.go**: Uses `go-playground/validator`. `ValidateID(name, value)`
  validates URL parameters. A custom `slug` validator is provided.

### Error response format

```json
{"errors": [{"code": "NOT_FOUND", "title": "Not Found", "detail": "Class with id 'x' not found"}]}
```

## Conventions

- **JSON tags**: English `snake_case`. **BSON tags** describe imported SRD fields
  in the outbound adapter.
- **Class lists** use `$after` and an optional `next_cursor` encoded by
  `internal/platform/http`. Subclass lists expose `page` and
  `number_of_items` through `shared.PaginationMeta`.
- **Repository lookups** return `nil` (not an error) when an entity is not
  found; the service converts this to `NewNotFoundError`.
- **Service constructors** accept a nil-safe logger and fall back to a discard
  handler.
- **URL parameter names** use `class_slug` and `subclass_slug` in the API
  contract.
- **Package and module paths** use `internal/classes` and
  `github.com/prodzombie/quintaedizione.api`.

## API naming

- REST class endpoints start at `/v1/classes`. Subclasses use
  `/v1/classes/{class_slug}/subclasses/{subclass_slug}`.
- Class list filters use `name` and repeatable `source` query parameters.
- Catalog slices own versioned gRPC contracts under `api/proto/<slice>/v1`.
  Preserve published field numbers and RPC names, including
  `classes.v1.ClassesService/GetClass`.
- When changing API names, preserve the migration notes in `README.md` so REST
  and gRPC callers can update route paths, filters, and generated clients.

## Testing patterns

- **Unit tests**: Mock repositories or services with structs containing
  function fields; no mocking framework is used. See
  `internal/classes/mock_repository_test.go`.
- **Integration tests** (`outbound/*_test.go`): Use real MongoDB through
  `testcontainers-go`.
- **End-to-end tests** (`e2e_test.go`, build tag `e2e`): Exercise the full HTTP
  flow with one shared container created in `TestMain`. Use the shared request
  helper for HTTP calls.
- **Benchmarks**: `*_bench_test.go` files cover service and handler
  performance.
- Use the standard library `testing` package only; do not add assertion
  libraries.
