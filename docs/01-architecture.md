# Architecture & UML

## 1. Component diagram

```mermaid
flowchart LR
  Client[HTTP Client]

  subgraph App["article-service (Go)"]
    HTTP[HTTP Handlers]
    Store[Store - raw SQL]
    Cache[Redis Cache]
  end

  PG[(PostgreSQL)]
  RD[(Redis)]

  Client --> HTTP
  HTTP --> Store
  HTTP --> Cache
  Store --> PG
  Cache --> RD
```

**Responsibilities**

- **Handlers** — parse/validate HTTP, call store/cache, return JSON.
- **Store** — parameterized SQL (insert, list, FTS, author lookup).
- **Cache** — Redis get/set/del with short TTL; miss → DB → set.

## 2. Folder layout

```text
.
├── cmd/server/main.go
├── cmd/seed/main.go
├── cmd/explain/main.go
├── internal/app/         # handlers, store, cache, models
├── migrations/
├── docs/
├── docker-compose.yml
├── Makefile
└── README.md
```

## 3. Entity-relationship diagram

```mermaid
erDiagram
  AUTHORS ||--o{ ARTICLES : writes

  AUTHORS {
    bigserial id PK
    text name "NOT unique"
    timestamptz created_at
  }

  ARTICLES {
    bigserial id PK
    bigint author_id FK
    text title
    text body
    timestamptz created_at
    timestamptz updated_at
    tsvector search_tsv "generated or maintained"
  }
```

### Indexes (planned)

| Index | Purpose |
|-------|---------|
| `articles (created_at DESC, id DESC)` | Unfiltered newest-first keyset pages |
| `articles (author_id, created_at DESC, id DESC)` | Author-filtered list under skew |
| GIN on `articles.search_tsv` | Keyword search |
| `authors (name)` | Resolve author query param → id(s) |

### Search document

- Build `search_tsv` from `title` + `body` using text search config **`simple`**.
- Prefer a **generated stored column** or trigger so updates stay consistent without app-only dual writes.

## 4. Sequence — `POST /articles`

```mermaid
sequenceDiagram
  actor C as Client
  participant H as Handler
  participant S as Service
  participant R as Repository
  participant P as PostgreSQL
  participant Redis as Redis

  C->>H: POST /articles JSON
  H->>H: Validate title, body, author_id (or author fields)
  H->>S: CreateArticle(...)
  S->>R: Insert article (tx)
  R->>P: INSERT ... RETURNING *
  P-->>R: row
  S->>Redis: Invalidate list/search cache keys (best-effort)
  S-->>H: article
  H-->>C: 201 Created + JSON body
```

## 5. Sequence — `GET /articles`

```mermaid
sequenceDiagram
  actor C as Client
  participant H as Handler
  participant S as Service
  participant Redis as Redis
  participant R as Repository
  participant P as PostgreSQL

  C->>H: GET /articles?query&author&limit&cursor
  H->>H: Validate / normalize params
  H->>S: ListArticles(filter)
  S->>Redis: GET cache key
  alt cache hit
    Redis-->>S: payload
  else cache miss
    opt author filter present
      S->>R: FindAuthorIDsByName(name)
      R->>P: SELECT id FROM authors WHERE name = $1
      P-->>R: id[]
    end
    S->>R: List with keyset + optional FTS + author_id ANY(...)
    R->>P: SELECT ... WHERE ... ORDER BY created_at DESC, id DESC LIMIT n
    P-->>R: rows
    S->>Redis: SET cache key TTL
  end
  S-->>H: page + next_cursor
  H-->>C: 200 + JSON
```

## 6. API sketch (REST)

### `POST /articles`

Request (illustrative):

```json
{
  "author_id": 42,
  "title": "...",
  "body": "..."
}
```

Response: `201` with created article (including `id`, `created_at`).

Errors: `400` validation; `404` if `author_id` missing; `500` unexpected.

### `GET /articles`

Query params:

| Param | Meaning |
|-------|---------|
| `query` | Keyword search over title+body (FTS) |
| `author` | Author **name** filter (all matching ids) |
| `limit` | Page size (capped) |
| `cursor` | Opaque keyset cursor (`created_at` + `id`) |

Response: `{ "data": [...], "next_cursor": "..." }`.

## 7. Caching strategy

- Cache **read** responses for common filter combinations (short TTL, e.g. 30–60s).
- Key material: normalized `query` + `author` + `limit` + `cursor`.
- On create/update: delete affected key patterns or use short TTL only (v1: short TTL + targeted invalidation of unfiltered first-page keys).
- Cache is an optimization; DB remains source of truth.

## 8. Observability (planned minimum)

- Structured request logs (method, path, status, latency).
- `GET /healthz` (process up) and optionally `GET /readyz` (DB ping).
- Document how to run seed + EXPLAIN scripts in README.

## 9. Testing shape

| Layer | What |
|-------|------|
| Unit | Validation, cursor encode/decode, cache key building, handler status mapping (mocked deps) |
| Integration | Real Postgres via Compose/testcontainers: create, list, author multi-id, FTS, keyset |

## 10. Design rationale vs constraints

| Constraint | How architecture addresses it |
|------------|-------------------------------|
| 50M / 200k/day | Keyset pagination + selective indexes; avoid deep OFFSET |
| 30% author skew | Composite index on `(author_id, created_at, id)` + Redis for hot pages |
| Duplicate names | `WHERE author_id = ANY($ids)` after name lookup |
| Mixed ID/EN | `simple` FTS config (no English-only stemmer assumption) |
| Edits | Same-row/`tsvector` update; cache invalidate/TTL |
| Bursty reads | Redis short-TTL cache in front of list queries |
