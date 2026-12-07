package postgres_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ta-ku44/search-engine/internal/document/postgres"
)

func TestCreateAndGetDocument(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL is not set")
	}
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	q := postgres.New(pool)
	created, err := q.CreateDocument(ctx, postgres.CreateDocumentParams{
		Url:         fmt.Sprintf("https://example.com/%d", time.Now().UnixNano()),
		Title:       "title",
		Body:        "body",
		ContentHash: "hash",
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := q.GetDocument(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "title" {
		t.Fatalf("title = %q", got.Title)
	}
}
