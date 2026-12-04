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

I use AI as a helper, not as the decision-maker. AIs tend to hallucinate, so I usually exchange knowledge and understanding with the agent first and write planning docs so we share the same context before changing code. That habit helps keep the work accurate.

For this assessment I worked in Cursor and kept the design choices mine: REST + PostgreSQL (`simple` FTS) + Redis cache + keyset pagination, author name resolving to all matching ids, and a simple folder layout.

Before coding, I had the agent prepare planning docs (`docs/`) so I could read the approach first: overview, architecture/UML, implementation steps, and a checklist. While working I also used cleanup-oriented skills from Lauren Tan’s pstack set, mainly:

- `unslop` / `technical-writing` for clearer docs and README wording
- `deslop` to cut noisy AI-style code
- `no-comments` as a reminder not to leave explanatory comment clutter when the code should just be simpler

Because this assessment is backend-only (API + DB), I did not hit many runtime failures. The main AI miss was about structure, not broken SQL.

### AI failure

**Prompt (excerpt):** after the first scaffold, I asked to keep the project simple — fewer layers, easier to explain.

**What the AI did first:** it generated a “clean architecture” style layout with several packages (`article` service + interfaces, `postgres` store, `httpapi` handlers, `cache`, `config`) and an extra service layer between HTTP and SQL.

**Why that was a poor fit:** it was overengineered for two endpoints. The extra service/interface packages added indirection without a second implementation to justify them, so a request jumped across more files than needed. Package boundaries and boilerplate interfaces became the noise; the important parts (SQL, indexes, keyset cursor, Redis) were harder to follow end-to-end.

**Evidence:** the first implementation lived across those packages; the simplified version is the current `internal/app/` layout (handlers talk to store + cache directly). Git history includes the later “simplify into one flat package” change.

**What I did instead:** I told the agent to flatten it — one `internal/app` package, no service/interface layer, straightforward handlers and SQL — then re-checked tests and the API smoke flow myself.
