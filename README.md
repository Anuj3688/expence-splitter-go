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
cmd/server/main.go                 Application entrypoint
internal/domain/models.go          Business data structures
internal/store/memory_store.go     JSON-backed in-memory store
internal/service/expense_service.go Business logic
internal/handler/http_handler.go   HTTP JSON layer
requests.http                      REST Client examples
```

## Persistence

The service loads and saves runtime data in `data.json`. This file is ignored by git because it is local app state.

Use `data.example.json` as the empty-state reference.
