# minicloud-api

A small REST API in Go that manages **virtual servers inside projects**, modelled on how a cloud provider's API works.

It is a learning and portfolio project. No real virtual machines are created: servers are stored in memory. The focus is on clean API design, a layered architecture, safe concurrency and thorough tests, using **only the Go standard library**.

---

## Features

- Full CRUD for servers: create, list, get, rename, delete
- Resource-based REST design with versioned URLs (`/v1/...`)
- Correct HTTP status codes (`201`, `204`, `400`, `404`, `405`, `409`, `500`) and a consistent JSON error format
- Input validation (name format, allowed machine types, required fields)
- Strict JSON decoding: unknown fields are rejected, request bodies are limited to 1 MB
- Server names are unique per project
- Thread-safe in-memory store (`sync.RWMutex`), tested with the race detector
- Layered architecture: HTTP handlers depend on a `Store` interface, which is injected in `main`
- Table-driven unit tests and `httptest` handler tests, including a simulated storage failure
- No external dependencies

---

## Architecture

The code is split into three layers. Each layer has one job, and dependencies point towards the domain.

![minicloud-api architecture](docs/architecture.svg)

| Layer | Package | Responsible for |
|---|---|---|
| HTTP | `internal/api` | Routes, decoding and encoding JSON, mapping domain errors to status codes |
| Domain | `internal/server` | The `Server` model, request types, validation rules, domain errors |
| Storage | `internal/store` | Saving and loading servers safely under concurrent access |
| Wiring | `cmd/server` | Creating dependencies and starting the HTTP server |

### Request flow

What happens when a client creates a server:

```mermaid
sequenceDiagram
    autonumber
    participant C as Client
    participant R as Router (http.ServeMux)
    participant H as Handler (internal/api)
    participant V as Validate (internal/server)
    participant S as Store (MemoryStore)

    C->>R: POST /v1/projects/p1/servers {"name":"web-1",...}
    R->>H: createServer(w, r)
    H->>H: decodeJSON (1 MB limit, no unknown fields)
    alt invalid JSON
        H-->>C: 400 {"error":"invalid JSON body: ..."}
    end
    H->>V: req.Validate()
    alt rule violated
        V-->>H: ErrValidation
        H-->>C: 400 {"error":"validation failed: ..."}
    end
    H->>S: Create("p1", req)
    S->>S: Lock, check name is unique, insert, Unlock
    alt name already used
        S-->>H: ErrConflict
        H-->>C: 409 {"error":"... server name already exists"}
    else success
        S-->>H: Server{ID, Status, CreatedAt, ...}
        H-->>C: 201 Created + Location header + JSON
    end
```

### Dependency rule

```mermaid
flowchart LR
    main["cmd/server<br/>(wiring)"] --> api["internal/api<br/>(HTTP)"]
    main --> store["internal/store<br/>(storage)"]
    api --> server["internal/server<br/>(domain)"]
    store --> server
    store -.->|implements Store interface| api
```

- `internal/server` imports nothing from the other packages: business rules don't depend on HTTP or storage.
- `internal/api` does not import `internal/store`. It only knows the `Store` interface.
- `cmd/server` is the only package that knows both, and connects them (dependency injection).

---

## Project structure

```
.
├── go.mod
├── README.md
├── docs/
│   └── architecture.svg        # architecture diagram
├── cmd/
│   └── server/
│       └── main.go             # entry point: wires store + handler, starts server
└── internal/
    ├── api/
    │   ├── handlers.go         # Store interface, routes, handlers
    │   ├── respond.go          # JSON helpers, error mapping
    │   └── handlers_test.go    # httptest handler tests
    ├── server/
    │   ├── model.go            # Server, request types, validation, domain errors
    │   └── model_test.go       # table-driven validation tests
    └── store/
        ├── memory.go           # thread-safe in-memory store
        └── memory_test.go      # store tests, including concurrent access
```

---

## Getting started

### Prerequisites

- Go **1.22 or newer** (the router uses method and path patterns introduced in Go 1.22)

### Run

```bash
git clone https://github.com/SAMPATHKUMAR12/minicloud-api.git
cd minicloud-api
go run ./cmd/server
```

The API listens on **http://localhost:8080**.

```bash
curl localhost:8080/healthz
# {"status":"ok"}
```

---

## API reference

Base path: `/v1/projects/{projectId}/servers`

Projects don't need to be created first. A project exists as soon as a server is created in it.

| Method | Path | Description | Success | Errors |
|---|---|---|---|---|
| `GET` | `/healthz` | Health check | `200` | |
| `POST` | `/v1/projects/{projectId}/servers` | Create a server | `201` + `Location` header | `400`, `409` |
| `GET` | `/v1/projects/{projectId}/servers` | List servers in a project | `200` | |
| `GET` | `/v1/projects/{projectId}/servers/{serverId}` | Get one server | `200` | `404` |
| `PATCH` | `/v1/projects/{projectId}/servers/{serverId}` | Rename a server | `200` | `400`, `404`, `409` |
| `DELETE` | `/v1/projects/{projectId}/servers/{serverId}` | Delete a server | `204` | `404` |

A wrong method on an existing path returns `405 Method Not Allowed`.

### Server resource

```json
{
  "id": "srv-47738f3630f5ed7c",
  "projectId": "p1",
  "name": "web-1",
  "machineType": "small",
  "image": "ubuntu-24.04",
  "status": "running",
  "createdAt": "2026-12-13T06:32:21.4632986Z",
  "updatedAt": "2026-12-13T06:32:21.4632986Z"
}
```

| Field | Set by | Rules |
|---|---|---|
| `id` | server | Random, e.g. `srv-47738f3630f5ed7c` |
| `projectId` | server (from URL) | |
| `name` | client | Required. 1–63 characters: lowercase letters, digits and `-`, starting with a letter. Unique per project |
| `machineType` | client | Required. `small`, `medium` or `large` |
| `image` | client | Required |
| `status` | server | `running` |
| `createdAt`, `updatedAt` | server | RFC 3339 timestamps in UTC |

Fields set by the server cannot be sent by the client: unknown or read-only fields in the request body are rejected with `400`.

### Examples

**Create a server**

```bash
curl -i -X POST localhost:8080/v1/projects/p1/servers \
  -d '{"name":"web-1","machineType":"small","image":"ubuntu-24.04"}'
```

```
HTTP/1.1 201 Created
Content-Type: application/json
Location: /v1/projects/p1/servers/srv-47738f3630f5ed7c

{"id":"srv-47738f3630f5ed7c","projectId":"p1","name":"web-1", ...}
```

**List servers**

```bash
curl localhost:8080/v1/projects/p1/servers
```

```json
{"items":[{"id":"srv-47738f3630f5ed7c","name":"web-1", ...}]}
```

An empty project returns `{"items":[]}`. The list is wrapped in an object so fields such as pagination tokens can be added later without breaking clients.

**Get a server**

```bash
curl localhost:8080/v1/projects/p1/servers/srv-47738f3630f5ed7c
```

**Rename a server**

```bash
curl -X PATCH localhost:8080/v1/projects/p1/servers/srv-47738f3630f5ed7c \
  -d '{"name":"api-1"}'
```

**Delete a server**

```bash
curl -i -X DELETE localhost:8080/v1/projects/p1/servers/srv-47738f3630f5ed7c
# HTTP/1.1 204 No Content
```

### Errors

Every error uses the same JSON shape:

```json
{"error": "create \"web-1\": server name already exists"}
```

| Status | When |
|---|---|
| `400 Bad Request` | Invalid JSON, empty body, unknown field, body over 1 MB, or a validation rule failed |
| `404 Not Found` | The server does not exist in this project |
| `405 Method Not Allowed` | The method is not supported on this path |
| `409 Conflict` | A server with this name already exists in the project |
| `500 Internal Server Error` | Unexpected failure. Details are logged on the server and never returned to the client |

---

## Testing

```bash
go test ./...                 # run all tests
go test -v ./internal/api     # show every test and subtest
go test -race ./...           # with the race detector (requires cgo)
go test -cover ./...          # coverage per package
```

Detailed coverage report:

```bash
go test -coverprofile=coverage.out ./internal/...
go tool cover -func=coverage.out    # per function
go tool cover -html=coverage.out    # in the browser
```

### What is tested

| Package | Tests |
|---|---|
| `internal/server` | Table-driven validation tests: valid input and each rule violation |
| `internal/store` | Create, get, list (empty list, ordering, project isolation), rename (including conflicts), delete, and 100 concurrent writers and readers |
| `internal/api` | Every status code through the real router with `httptest`: create validation cases, response body and `Location` header, duplicate names, empty list, a full create → get → rename → delete lifecycle, `405`, and a fake failing store that checks `500` responses don't leak internal errors |

---

## Design decisions

- **Standard library only.** `net/http` (Go 1.22 routing), `encoding/json` and `sync` cover everything this API needs.
- **Layered architecture.** HTTP, business rules and storage are separate packages, so each can be changed and tested on its own.
- **Interface defined where it is used.** The `Store` interface lives in `internal/api`, the package that needs it. `MemoryStore` satisfies it implicitly.
- **Dependency injection.** `main` creates the store and passes it to `api.NewHandler`. Tests inject their own stores, including one that always fails.
- **Domain errors.** The store returns `ErrNotFound` and `ErrConflict`, wrapped with context using `%w`. Only the HTTP layer turns them into status codes, using `errors.Is`.
- **Separate request types.** `CreateServerRequest` and `UpdateServerRequest` contain only fields a client may set, so `id`, `status` and timestamps can't be overwritten.
- **Concurrency safety.** `RWMutex` lets many reads run in parallel while writes are exclusive. The duplicate-name check and the insert happen under one lock, so two simultaneous requests can't create the same name.
- **Random IDs** (`crypto/rand`) instead of sequential numbers, so IDs can't be guessed and don't reveal how many servers exist.
- **`PATCH` for updates.** Only the name can be changed; machine type and image are fixed after creation.

---

## Limitations

- **Data is kept in memory.** It is lost when the process stops, and it can't be shared between several instances. Because handlers depend only on the `Store` interface, a database-backed store can be added without changing the HTTP layer.
- The port is fixed to `8080`.
- No authentication, pagination, server timeouts or graceful shutdown yet (see roadmap).

---

## Roadmap

- [x] HTTP server and health check
- [x] Server model and validation
- [x] Thread-safe in-memory store
- [x] REST handlers for create, list, get, rename, delete
- [x] Unit, table-driven and HTTP handler tests
- [ ] Structured logging with `log/slog`
- [ ] Server timeouts and graceful shutdown
- [ ] Configuration through environment variables (`PORT`)
- [ ] Dockerfile (multi-stage, minimal image)
- [ ] Kubernetes manifests with liveness and readiness probes
- [ ] CI with GitHub Actions (`go vet`, `go test -race`)
- [ ] PostgreSQL store behind the same interface
- [ ] Pagination for list endpoints
- [ ] OpenAPI specification
