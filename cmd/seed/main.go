package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/fadza/articlesvc/internal/app"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	n := flag.Int("n", 1_000_000, "number of articles to insert")
	batch := flag.Int("batch", 1000, "insert batch size")
	flag.Parse()

	cfg := app.LoadConfig()

	ctx := context.Background()
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		log.Fatal(err)
	}

	if err := resetAndSeedAuthors(ctx, db); err != nil {
		log.Fatal(err)
	}

	authorIDs, skewID, err := loadAuthorIDs(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("authors=%d skew_author_id=%d target_articles=%d", len(authorIDs), skewID, *n)

	start := time.Now()
	if err := seedArticles(ctx, db, authorIDs, skewID, *n, *batch); err != nil {
		log.Fatal(err)
	}
	log.Printf("seeded %d articles in %s", *n, time.Since(start).Round(time.Second))
}

func resetAndSeedAuthors(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `TRUNCATE articles, authors RESTART IDENTITY`); err != nil {
		return err
	}

	names := []string{
		"Kumparan Wire", // will be duplicated intentionally below
		"Kumparan Wire",
		"Kumparan Wire",
		"Ada Lestari",
		"Budi Santoso",
		"Citra Dewi",
		"Diana Putri",
		"Eko Prasetyo",
		"Fajar Nugroho",
		"Gita Rahma",
	}
	for _, name := range names {
		if _, err := db.ExecContext(ctx, `INSERT INTO authors (name) VALUES ($1)`, name); err != nil {
			return err
		}
	}

	// Long-tail authors (many names; most stay near-empty after skewed inserts)
	for i := 0; i < 2000; i++ {
		name := fmt.Sprintf("Author %04d", i)
		if _, err := db.ExecContext(ctx, `INSERT INTO authors (name) VALUES ($1)`, name); err != nil {
			return err
		}
	}
	return nil
}

func loadAuthorIDs(ctx context.Context, db *sql.DB) ([]int64, int64, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, name FROM authors ORDER BY id`)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var ids []int64
	var skewID int64
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, 0, err
		}
		ids = append(ids, id)
		if skewID == 0 && name == "Kumparan Wire" {
			skewID = id
		}
	}
	if skewID == 0 && len(ids) > 0 {
		skewID = ids[0]
	}
	return ids, skewID, rows.Err()
}

var idTitles = []string{
	"Berita ekonomi hari ini",
	"Cuaca ekstrem di Jakarta",
	"Teknologi AI di Indonesia",
	"Pertandingan sepak bola nasional",
}

var enTitles = []string{
	"Market opens higher after policy update",
	"Heavy rain floods coastal roads",
	"AI tooling adoption in newsrooms",
	"National football match highlights",
}

var idBodies = []string{
	"Pemerintah mengumumkan kebijakan baru yang berdampak pada pasar modal dan sektor usaha kecil.",
	"Hujan deras menyebabkan genangan di beberapa ruas jalan utama sejak pagi hari.",
	"Media lokal mulai menguji perangkat AI untuk mempercepat proses redaksi berita.",
}

var enBodies = []string{
	"Editors evaluated search quality across Indonesian and English headlines in the same corpus.",
	"The syndication desk published multiple updates within the hour.",
	"Analysts tracked read traffic spikes during evening hours.",
}

func seedArticles(ctx context.Context, db *sql.DB, authorIDs []int64, skewID int64, n, batch int) error {
	rng := rand.New(rand.NewSource(42))
	others := make([]int64, 0, len(authorIDs))
	for _, id := range authorIDs {
		if id != skewID {
			others = append(others, id)
		}
	}
	if len(others) == 0 {
		others = authorIDs
	}

	for i := 0; i < n; {
		var b strings.Builder
		b.WriteString(`INSERT INTO articles (author_id, title, body, created_at, updated_at) VALUES `)
		args := make([]any, 0, batch*5)
		argn := 1
		chunk := batch
		if n-i < chunk {
			chunk = n - i
		}
		for j := 0; j < chunk; j++ {
			if j > 0 {
				b.WriteByte(',')
			}
			authorID := skewID
			if rng.Float64() >= 0.30 {
				authorID = others[rng.Intn(len(others))]
			}
			title, body := mixedContent(rng)
			created := time.Now().UTC().Add(-time.Duration(rng.Intn(365*24)) * time.Hour).Add(-time.Duration(i+j) * time.Second)
			fmt.Fprintf(&b, "($%d,$%d,$%d,$%d,$%d)", argn, argn+1, argn+2, argn+3, argn+4)
			args = append(args, authorID, title, body, created, created)
			argn += 5
		}
		if _, err := db.ExecContext(ctx, b.String(), args...); err != nil {
			return err
		}
		i += chunk
		if i%50_000 == 0 || i == n {
			log.Printf("inserted %d/%d", i, n)
		}
	}
	return nil
}

func mixedContent(rng *rand.Rand) (string, string) {
	switch rng.Intn(3) {
	case 0:
		return idTitles[rng.Intn(len(idTitles))], idBodies[rng.Intn(len(idBodies))]
	case 1:
		return enTitles[rng.Intn(len(enTitles))], enBodies[rng.Intn(len(enBodies))]
	default:
		return idTitles[rng.Intn(len(idTitles))] + " / " + enTitles[rng.Intn(len(enTitles))],
			idBodies[rng.Intn(len(idBodies))] + " " + enBodies[rng.Intn(len(enBodies))]
	}
}

func init() {
	log.SetOutput(os.Stdout)
}
