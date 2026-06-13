# Expense Splitter API

A small Go backend service for splitting shared expenses inside a group.

## Features

- Create groups
- Add members to a group
- Add expenses split equally across participants
- Validate payer and participants
- View full group details
- Calculate member balances
- Calculate suggested settlements
- Persist local state in `data.json`

## Run

```sh
go run ./cmd/server
```

The service runs on:

```txt
http://localhost:8080
```

Open Swagger UI:

```txt
http://localhost:8080/docs
```

The OpenAPI spec is served from:

```txt
http://localhost:8080/openapi.json
```

## Test

```sh
GOCACHE=.gocache go test ./...
```

## APIs

```txt
POST /groups
GET  /groups/{groupId}
POST /groups/{groupId}/members
POST /groups/{groupId}/expenses
GET  /groups/{groupId}/balances
GET  /groups/{groupId}/settlements
```

## Example Flow

Create a group:

```sh
curl -s -X POST http://127.0.0.1:8080/groups \
  -H "Content-Type: application/json" \
  -d '{"name":"Goa Trip"}' | jq
```

Add members:

```sh
curl -s -X POST http://127.0.0.1:8080/groups/g1/members \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice"}' | jq
```

```sh
curl -s -X POST http://127.0.0.1:8080/groups/g1/members \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob"}' | jq
```

```sh
curl -s -X POST http://127.0.0.1:8080/groups/g1/members \
  -H "Content-Type: application/json" \
  -d '{"name":"Charlie"}' | jq
```

Add an expense:

```sh
curl -s -X POST http://127.0.0.1:8080/groups/g1/expenses \
  -H "Content-Type: application/json" \
  -d '{"description":"Hotel","amount":3000,"paidBy":"m1","participants":["m1","m2","m3"]}' | jq
```

Get balances:

```sh
curl -s http://127.0.0.1:8080/groups/g1/balances | jq
```

Get settlements:

```sh
curl -s http://127.0.0.1:8080/groups/g1/settlements | jq
```

## Project Layout

```txt
expense-splitter/
  cmd/server/main.go                   Application entrypoint
  internal/domain/models.go            Core data models
  internal/handler/http_handler.go     HTTP routes and JSON handling
  internal/handler/docs.go             Swagger UI and OpenAPI spec
  internal/service/expense_service.go  Business logic
  internal/store/memory_store.go       JSON-backed in-memory store
  requests.http                        REST Client examples
  data.example.json                    Example empty persistence file
```

## Architecture

The project follows a simple layered backend structure:

```mermaid
flowchart TD
    Client[Client / Swagger UI / curl] --> Handler[HTTP Handler Layer]
    Handler --> Service[Service Layer]
    Service --> Store[Store Layer]
    Store --> File[(data.json)]
    Service --> Domain[Domain Models]
    Handler --> Domain
```

### Layer Responsibilities

| Layer | Files | Responsibility |
| --- | --- | --- |
| Entrypoint | `cmd/server/main.go` | Creates dependencies, registers routes, starts the HTTP server |
| Handler | `internal/handler/http_handler.go` | Reads HTTP requests, decodes JSON, calls the service, writes JSON responses |
| Docs | `internal/handler/docs.go` | Serves Swagger UI at `/docs` and OpenAPI JSON at `/openapi.json` |
| Service | `internal/service/expense_service.go` | Validates business rules, calculates balances, calculates settlements |
| Store | `internal/store/memory_store.go` | Stores groups in memory and persists them to `data.json` |
| Domain | `internal/domain/models.go` | Defines `Group`, `Member`, `Expense`, `Balance`, and `Settlement` |

## Request Flow

Example: adding an expense.

```mermaid
sequenceDiagram
    participant Client
    participant Handler
    participant Service
    participant Store
    participant File as data.json

    Client->>Handler: POST /groups/{groupId}/expenses
    Handler->>Handler: Decode JSON body
    Handler->>Service: AddExpense(groupId, expense)
    Service->>Store: GetGroup(groupId)
    Store-->>Service: Group
    Service->>Service: Validate payer and participants
    Service->>Store: AddExpense(groupId, expense)
    Store->>File: Save updated state
    Store-->>Service: Created expense
    Service-->>Handler: Created expense
    Handler-->>Client: 201 JSON response
```

## Data Model

```mermaid
classDiagram
    class Group {
        string ID
        string Name
        []Member Members
        []Expense Expenses
    }

    class Member {
        string ID
        string Name
    }

    class Expense {
        string ID
        string Description
        float64 Amount
        string PaidBy
        []string Participants
    }

    class Balance {
        string MemberID
        string Name
        float64 Balance
    }

    class Settlement {
        string From
        string To
        float64 Amount
    }

    Group "1" --> "*" Member
    Group "1" --> "*" Expense
```

## Business Logic

Each expense is split equally across its participants.

Example:

```txt
Alice pays 3000 for Hotel
Participants: Alice, Bob, Charlie
Each share: 3000 / 3 = 1000
```

Balance calculation:

```txt
Alice:   +3000 paid -1000 share = +2000
Bob:         0 paid -1000 share = -1000
Charlie:     0 paid -1000 share = -1000
```

Settlement result:

```txt
Bob pays Alice 1000
Charlie pays Alice 1000
```

The service uses this convention:

```txt
positive balance = person should receive money
negative balance = person should pay money
```

## Persistence Flow

The store keeps data in memory while the server is running, then saves the full state to `data.json` after writes.

```mermaid
flowchart LR
    Start[Server starts] --> Load[Load data.json if present]
    Load --> Memory[Keep groups in memory]
    Memory --> WriteAPI[Create group / member / expense]
    WriteAPI --> UpdateMap[Update in-memory map]
    UpdateMap --> Save[Write full state to data.json]
```

`data.json` is ignored by git because it is local runtime state. Use `data.example.json` as the empty-state reference.

## Testing Strategy

The tests are split by layer:

| Test File | What It Covers |
| --- | --- |
| `internal/service/expense_service_test.go` | Validation, balance calculation, settlement calculation |
| `internal/store/memory_store_test.go` | JSON persistence and missing-group errors |
| `internal/handler/http_handler_test.go` | Full HTTP API flow, docs routes, error responses |

Run everything with:

```sh
GOCACHE=.gocache go test ./...
```
