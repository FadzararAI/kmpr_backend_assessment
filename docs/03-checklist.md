# Checklist

Use this as the living to-do list. Check items when done. No application code until **Approve to implement** is checked.

## Approve to implement

- [x] User approved overview + architecture + implementation plan
- [x] Any design deltas written back into `docs/00-overview.md` / `01-architecture.md`

## Implementation

### Scaffold
- [x] Go module + folder layout
- [x] Docker Compose (Postgres + Redis)
- [x] Config + `main` + `/healthz`
- [x] Commit: scaffold

### Schema
- [x] `authors` + `articles` migrations
- [x] `search_tsv` (`simple`) + indexes
- [x] Commit: schema

### Core API
- [x] Repository: create, author lookup, keyset list + FTS
- [x] `POST /articles`
- [x] `GET /articles` (`query`, `author`, `limit`, `cursor`)
- [x] Commit(s): repository + HTTP

### Cache & edits
- [x] Redis list-response cache (short TTL)
- [x] Invalidation / TTL strategy on write
- [x] Update path for title/body + search consistency
- [x] Commit: cache (+ update)

### Quality
- [x] Unit tests
- [x] Integration tests (real Postgres)
- [x] Commit: tests

### Evidence
- [x] Seed ≥1M rows (skew, duplicate names, mixed language)
- [x] EXPLAIN plans: unfiltered, skew author, long-tail author, keyword
- [x] Machine specs + row counts recorded
- [x] Commit: seed + plans

### Docs & submit readiness
- [x] README: runbook, API, design decisions
- [x] AI usage transparency
- [ ] Real AI failure write-up (or explicit unused)
- [x] Multi-commit git history preserved
- [x] Smoke test before submit

## Submission artifacts (must all exist)

| Artifact | Location (planned) | Done |
|----------|--------------------|------|
| Query plans (4 scenarios) | `docs/query-plans/` or README | [ ] |
| AI failure (or “no AI”) | README section | [ ] |
| Full git history | repository | [ ] |
| Optional AI session links | README | [ ] |

## Open questions for you (optional tweaks)

Answer only if you want to change the default plan:

1. Create payload: `author_id` only, or also accept/create by author name?
2. Expose public `PATCH /articles/{id}` or keep update internal/script-only?
3. Prefer testcontainers vs Compose-only for integration tests?
