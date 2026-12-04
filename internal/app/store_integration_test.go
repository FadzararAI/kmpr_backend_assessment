package app

import (
	"context"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestStoreIntegration(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://articles:articles@localhost:5432/articles?sslmode=disable"
	}

	db, err := OpenDB(dsn)
	if err != nil {
		t.Skipf("postgres not available: %v", err)
	}
	defer db.Close()

	store := &Store{DB: db}
	ctx := context.Background()

	var authorID int64
	err = db.QueryRowContext(ctx, `INSERT INTO authors (name) VALUES ('Simple Test Author') RETURNING id`).Scan(&authorID)
	if err != nil {
		t.Fatal(err)
	}

	created, err := store.CreateArticle(ctx, authorID, "Berita Jakarta", "Mixed English and Indonesia body")
	if err != nil {
		t.Fatal(err)
	}

	ids, err := store.FindAuthorIDsByName(ctx, "Simple Test Author")
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) == 0 {
		t.Fatal("expected author ids")
	}

	rows, err := store.ListArticles(ctx, ids, "Jakarta", nil, 10)
	if err != nil {
		t.Fatal(err)
	}

	found := false
	for _, row := range rows {
		if row.ID == created.ID {
			found = true
		}
	}
	if !found {
		t.Fatalf("created article not found in search results: %+v", rows)
	}
}
