package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/fadza/articlesvc/internal/app"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg := app.LoadConfig()

	ctx := context.Background()
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var articleCount, authorCount int64
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM articles`).Scan(&articleCount); err != nil {
		log.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM authors`).Scan(&authorCount); err != nil {
		log.Fatal(err)
	}

	var skewID int64
	var skewCount int64
	err = db.QueryRowContext(ctx, `
		SELECT author_id, count(*) AS c
		FROM articles
		GROUP BY author_id
		ORDER BY c DESC
		LIMIT 1
	`).Scan(&skewID, &skewCount)
	if err != nil {
		log.Fatal(err)
	}

	var tailID int64
	var tailCount int64
	err = db.QueryRowContext(ctx, `
		SELECT author_id, count(*) AS c
		FROM articles
		GROUP BY author_id
		ORDER BY c ASC, author_id
		LIMIT 1
	`).Scan(&tailID, &tailCount)
	if err != nil {
		log.Fatal(err)
	}

	outDir := filepath.Join("docs", "query-plans")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	meta := fmt.Sprintf(
		"machine=%s/%s go=%s time=%s articles=%d authors=%d skew_author_id=%d skew_articles=%d tail_author_id=%d tail_articles=%d\n",
		runtime.GOOS, runtime.GOARCH, runtime.Version(), time.Now().UTC().Format(time.RFC3339),
		articleCount, authorCount, skewID, skewCount, tailID, tailCount,
	)
	if err := os.WriteFile(filepath.Join(outDir, "meta.txt"), []byte(meta), 0o644); err != nil {
		log.Fatal(err)
	}

	plans := []struct {
		name string
		sql  string
		args []any
	}{
		{
			name: "unfiltered_list",
			sql:  `EXPLAIN (ANALYZE, BUFFERS) SELECT id, author_id, title, body, created_at, updated_at FROM articles ORDER BY created_at DESC, id DESC LIMIT 20`,
		},
		{
			name: "skew_author",
			sql:  `EXPLAIN (ANALYZE, BUFFERS) SELECT id, author_id, title, body, created_at, updated_at FROM articles WHERE author_id = $1 ORDER BY created_at DESC, id DESC LIMIT 20`,
			args: []any{skewID},
		},
		{
			name: "long_tail_author",
			sql:  `EXPLAIN (ANALYZE, BUFFERS) SELECT id, author_id, title, body, created_at, updated_at FROM articles WHERE author_id = $1 ORDER BY created_at DESC, id DESC LIMIT 20`,
			args: []any{tailID},
		},
		{
			name: "keyword_query",
			sql:  `EXPLAIN (ANALYZE, BUFFERS) SELECT id, author_id, title, body, created_at, updated_at FROM articles WHERE search_tsv @@ plainto_tsquery('simple', $1) ORDER BY created_at DESC, id DESC LIMIT 20`,
			args: []any{"Jakarta AI"},
		},
	}

	for _, p := range plans {
		text, err := explain(ctx, db, p.sql, p.args...)
		if err != nil {
			log.Fatalf("%s: %v", p.name, err)
		}
		path := filepath.Join(outDir, p.name+".txt")
		body := meta + "\n" + p.sql + "\n\n" + text
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			log.Fatal(err)
		}
		log.Printf("wrote %s", path)
	}
}

func explain(ctx context.Context, db *sql.DB, q string, args ...any) (string, error) {
	rows, err := db.QueryContext(ctx, q, args...)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return "", err
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), rows.Err()
}
