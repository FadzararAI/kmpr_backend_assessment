# Article Service — Planning Overview

This document captures the plan **before any application code**.

## Goal

Build a lightweight article service in **Go** with:

| Method | Path | Purpose |
|--------|------|---------|
| `POST` | `/articles` | Create an article |
| `GET` | `/articles` | List articles (newest first), optional `query` and `author` filters |

## Production constraints (must design for)

1. **Volume** — ~50M articles, ~200k new/day (seed ≥1M for evidence).
2. **Skewed authors** — one author ≈30% of rows; long tail for the rest.
3. **Non-unique author names** — many `authors.id` can share one `name`; articles relate by id.
4. **Mixed language** — Indonesian, English, or both in title/body; no language column.
5. **Edits** — title/body can change; `created_at` does not.
6. **Read-heavy** — ~100:1 reads:writes, bursty traffic.

## Technical requirements

- Primary language: **Go**
- Any widely used DB / search engine
- Unit and/or integration tests
- **No ORM** — raw SQL only
- Docker Compose optional but recommended for reproducible setup
- API style: REST, gRPC, or GraphQL (we choose REST)

## Mandatory submission artifacts

1. **Real query plans** on a ≥1M-row seed (skew + duplicate names + mixed language), covering:
   - unfiltered list
   - author filter on the large (skewed) author
   - author filter on a long-tail author
   - a keyword query  
   Include row counts and machine specs.
2. **Real AI failure write-up** (prompt excerpt, wrong answer, evidence, what you did instead) — or an explicit “no AI used” statement.
3. **Full git history** (multiple meaningful commits; do not squash to one).
4. Optional but encouraged: AI session share links.

## Proposed stack (working decision)

| Layer | Choice | Why |
|-------|--------|-----|
| API | REST (JSON over HTTP) | Matches `/articles` paths directly; fastest to ship and test |
| Primary store + search | PostgreSQL + `simple` FTS | One system for CRUD + keyword search; easy `EXPLAIN (ANALYZE, BUFFERS)` |
| Cache | Redis | Short-TTL cache for bursty list/filter reads |
| Local ops | Docker Compose | Postgres + Redis (+ app optional) |
| SQL access | `database/sql` + driver (e.g. pgx) | Meets no-ORM rule |

## Working design decisions

These are the plan we intend to implement unless you change them:

| Topic | Decision |
|-------|----------|
| Author name filter | Resolve **all** author ids with that name; return articles for every match. Document this in the README. |
| Keyword search | `tsvector` / `tsquery` with config **`simple`** (better for mixed ID+EN than English-only stemming). |
| Pagination | **Keyset** on `(created_at DESC, id DESC)` — suitable for large tables; avoid deep `OFFSET`. |
| Skew handling | Composite index `(author_id, created_at DESC, id DESC)` + Redis for hot keys; no special-case partition in v1. |
| Edits → search/cache | Update row + search document in the **same DB transaction**; invalidate related Redis keys. |
| POST semantics | Validate required fields; `201 Created`; reject bad input with clear `4xx`; optional `Idempotency-Key` if time allows. |

## Out of scope for v1

- Categories, comments, auth/JWT, admin UI
- Elasticsearch / OpenSearch (revisit only if FTS proves insufficient)
- Table partitioning / sharding
- gRPC / GraphQL dual APIs

## Document map

| File | Contents |
|------|----------|
| [01-architecture.md](./01-architecture.md) | Components, ER, sequence UML (Mermaid) |
| [02-implementation-plan.md](./02-implementation-plan.md) | Phased step-by-step build order |
| [03-checklist.md](./03-checklist.md) | Implementation + submission checklist |
