CREATE TABLE authors (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX authors_name_idx ON authors (name);

CREATE TABLE articles (
    id          BIGSERIAL PRIMARY KEY,
    author_id   BIGINT NOT NULL REFERENCES authors (id),
    title       TEXT NOT NULL,
    body        TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    search_tsv  TSVECTOR GENERATED ALWAYS AS (
        to_tsvector('simple', coalesce(title, '') || ' ' || coalesce(body, ''))
    ) STORED
);

CREATE INDEX articles_created_id_idx
    ON articles (created_at DESC, id DESC);

CREATE INDEX articles_author_created_id_idx
    ON articles (author_id, created_at DESC, id DESC);

CREATE INDEX articles_search_tsv_idx
    ON articles USING GIN (search_tsv);
