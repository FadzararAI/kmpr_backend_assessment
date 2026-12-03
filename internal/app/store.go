package app

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Store struct {
	DB *sql.DB
}

func OpenDB(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (s *Store) AuthorExists(ctx context.Context, id int64) (bool, error) {
	var ok bool
	err := s.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM authors WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}

func (s *Store) FindAuthorIDsByName(ctx context.Context, name string) ([]int64, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id FROM authors WHERE name = $1 ORDER BY id`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) CreateArticle(ctx context.Context, authorID int64, title, body string) (Article, error) {
	var a Article
	err := s.DB.QueryRowContext(ctx, `
		INSERT INTO articles (author_id, title, body)
		VALUES ($1, $2, $3)
		RETURNING id, author_id, title, body, created_at, updated_at
	`, authorID, title, body).Scan(
		&a.ID, &a.AuthorID, &a.Title, &a.Body, &a.CreatedAt, &a.UpdatedAt,
	)
	return a, err
}

func (s *Store) UpdateArticle(ctx context.Context, id int64, title, body string) (Article, error) {
	var a Article
	err := s.DB.QueryRowContext(ctx, `
		UPDATE articles
		SET title = $2, body = $3, updated_at = now()
		WHERE id = $1
		RETURNING id, author_id, title, body, created_at, updated_at
	`, id, title, body).Scan(
		&a.ID, &a.AuthorID, &a.Title, &a.Body, &a.CreatedAt, &a.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return Article{}, fmt.Errorf("article not found")
	}
	return a, err
}

func (s *Store) ListArticles(ctx context.Context, authorIDs []int64, query string, cursor *Cursor, limit int) ([]Article, error) {
	sqlText := `
		SELECT id, author_id, title, body, created_at, updated_at
		FROM articles
		WHERE 1=1
	`
	args := []any{}
	n := 1

	if len(authorIDs) > 0 {
		sqlText += fmt.Sprintf(" AND author_id = ANY($%d)", n)
		args = append(args, authorIDs)
		n++
	}

	query = strings.TrimSpace(query)
	if query != "" {
		sqlText += fmt.Sprintf(" AND search_tsv @@ plainto_tsquery('simple', $%d)", n)
		args = append(args, query)
		n++
	}

	if cursor != nil {
		sqlText += fmt.Sprintf(" AND (created_at, id) < ($%d::timestamptz, $%d::bigint)", n, n+1)
		args = append(args, cursor.CreatedAt.UTC(), cursor.ID)
		n += 2
	}

	sqlText += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d", n)
	args = append(args, limit)

	rows, err := s.DB.QueryContext(ctx, sqlText, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Article
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.AuthorID, &a.Title, &a.Body, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
