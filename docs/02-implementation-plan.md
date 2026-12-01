# Implementation plan (step-by-step)

Do **not** start coding until you approve this plan. Order is deliberate: foundations → core API → scale concerns → evidence for submission.

---

## Phase 0 — Align (done when you say “go”)

1. Confirm stack: Go + REST + PostgreSQL FTS + Redis + Compose.
2. Confirm decisions in [00-overview.md](./00-overview.md) (author multi-id, `simple` FTS, keyset pagination).
3. Keep planning docs as the source of truth; change them first if design shifts.

---

## Phase 1 — Scaffold

1. Initialize Go module and base layout (`cmd/`, `internal/`, `migrations/`, `scripts/`).
2. Add `docker-compose.yml` for PostgreSQL + Redis.
3. Add config loading (env: DB URL, Redis URL, listen addr, page-size caps).
4. Wire `main`: connect DB, ping Redis, mount router, graceful shutdown.
5. Add `GET /healthz`.
6. First git commit: “scaffold” only.

---

## Phase 2 — Schema & migrations

1. Create `authors` and `articles` tables as in the ER diagram.
2. Add `search_tsv` (generated stored column or trigger) with config `simple`.
3. Add indexes: newest list, author+newest, GIN(`search_tsv`), `authors(name)`.
4. Document migration how-to in README draft.
5. Commit: schema + migrations.

---

## Phase 3 — Repository (raw SQL)

1. Implement `CreateArticle` (`INSERT ... RETURNING`).
2. Implement `FindAuthorIDsByName`.
3. Implement `ListArticles` with:
   - keyset (`(created_at, id) < cursor`)
   - optional `author_id = ANY(...)`
   - optional FTS (`search_tsv @@ plainto_tsquery('simple', $q)`)
4. Keep SQL in one place; parameterized queries only.
5. Commit: repository layer.

---

## Phase 4 — HTTP API

1. `POST /articles` — validate, call service, `201` / error mapping.
2. `GET /articles` — parse `query`, `author`, `limit`, `cursor`.
3. JSON DTOs stable enough for tests and README examples.
4. Commit: HTTP handlers.

---

## Phase 5 — Service + cache

1. Service orchestrates author resolution → list query.
2. Redis: get-or-set for list responses; short TTL.
3. Invalidate (or rely on TTL) on create; same pattern when update-title/body exists.
4. Commit: caching.

---

## Phase 6 — Article updates (for edit + search consistency)

Assessment implies title/body can change. Even if no public `PATCH` is required, support an internal/update path or a small `PATCH /articles/{id}` so we can prove search/cache stay consistent.

1. Update SQL touches title, body, `updated_at` (and generated `search_tsv`).
2. Bust cache keys after successful update.
3. Commit: updates.

---

## Phase 7 — Tests

1. Unit tests: validation, cursor codec, handler status codes (mocks).
2. Integration tests: Compose Postgres — create, multi-author-name filter, FTS ID/EN tokens, keyset next page.
3. Commit: tests green.

---

## Phase 8 — Seed + query plans (submission evidence)

1. Seed script: ≥1,000,000 articles.
   - One author ≈30%.
   - Several distinct authors sharing the same name.
   - Mixed Indonesian/English titles and bodies.
2. Run and save raw plans for:
   - unfiltered list
   - skewed author filter
   - long-tail author filter
   - keyword query
3. Record machine specs + approximate row counts in `docs/query-plans/` (or README section).
4. Commit: seed tooling + captured plans.

---

## Phase 9 — Hardening & docs

1. README: run locally, API examples, design decisions, AI usage transparency, one real AI failure (when it happens), link to query plans.
2. Makefile targets: `up`, `migrate`, `run`, `test`, `seed`, `explain`.
3. Light observability: request logging, optional latency log field.
4. Final commits: docs + polish (keep history multi-commit).

---

## Phase 10 — Pre-submit review

1. Re-run tests and one smoke create/list against Compose.
2. Confirm artifacts checklist in [03-checklist.md](./03-checklist.md).
3. Ensure git history tells the story (scaffold → schema → api → cache → seed/plans → docs).
