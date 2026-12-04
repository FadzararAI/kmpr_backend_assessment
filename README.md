# Article service

Simple Go API for articles.

## What it does

- `POST /articles` — create an article
- `GET /articles` — list newest first, optional `query` and `author`
- `PATCH /articles/{id}` — update title/body
- `GET /healthz` — health check

## Stack

- Go
- PostgreSQL (data + full text search)
- Redis (cache for list responses)
- Docker Compose for local Postgres + Redis

## Design choices (short)

- Author filter uses **all** author ids with that name (names are not unique)
- Search uses Postgres `simple` FTS (works ok for Indonesian + English mix)
- Pagination uses a `cursor` (created_at + id), not OFFSET
- Redis caches list responses for a short time and is cleared on write

## Run

```bash
docker compose up -d
go run ./cmd/server
```

Schema is loaded from `migrations/001_init.sql` when Postgres starts the first time.

Example create:

```bash
curl -X POST http://localhost:8080/articles ^
  -H "Content-Type: application/json" ^
  -d "{\"author_id\":1,\"title\":\"Hello\",\"body\":\"World\"}"
```

Example list:

```bash
curl "http://localhost:8080/articles?author=Ada&query=Jakarta&limit=10"
```

## Tests

```bash
go test ./...
```

## Seed + query plans

```bash
go run ./cmd/seed -n 1000000
go run ./cmd/explain
```

Plans are saved in `docs/query-plans/`.

## Project layout

```text
cmd/server   # main API
cmd/seed     # insert lots of sample data
cmd/explain  # save EXPLAIN plans
internal/app # handlers, db queries, redis cache
migrations   # SQL schema
```

## AI usage

I used AI (Cursor) to help plan and write the first version, then simplified the code so it is easier to read and explain. I still own the design choices and checked the API, tests, and query plans myself.

### AI failure

(Fill in one real mistake from AI here: what it suggested, why it was wrong, and what you changed.)
