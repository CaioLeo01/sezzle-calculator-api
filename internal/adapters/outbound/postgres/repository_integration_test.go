package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/CaioLeo01/sezzle-calculator-api/internal/application"
	"github.com/CaioLeo01/sezzle-calculator-api/internal/domain"
	"github.com/golang-migrate/migrate/v4"
	postgresmigrate "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

func TestRepositoryAndMigrationLifecycle(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to a disposable PostgreSQL database to run integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := admin.PingContext(ctx); err != nil {
		_ = admin.Close()
		t.Fatalf("connect to TEST_DATABASE_URL: %v", err)
	}
	defer admin.Close()

	schema := fmt.Sprintf("calculator_test_%x", time.Now().UnixNano())
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create isolated schema: %v", err)
	}
	defer func() { _, _ = admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE") }()

	parsed, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse test database url: %v", err)
	}
	parsed.RuntimeParams["search_path"] = schema
	db := stdlib.OpenDB(*parsed)
	// golang-migrate reserves one sql.Conn for its PostgreSQL advisory lock until Close.
	// Keep a second pooled connection available for repository queries while the runner is open.
	db.SetMaxOpenConns(2)
	defer db.Close()

	driver, err := postgresmigrate.WithInstance(db, &postgresmigrate.Config{})
	if err != nil {
		t.Fatalf("create migration adapter: %v", err)
	}
	runner, err := migrate.NewWithDatabaseInstance("file://../../../../migrations", "postgres", driver)
	if err != nil {
		t.Fatalf("create migration runner: %v", err)
	}
	defer func() { _, _ = runner.Close() }()
	if err := runner.Up(); err != nil {
		t.Fatalf("migration up: %v", err)
	}

	repo := NewRepository(db)
	first := domain.Calculation{Operation: domain.Add, Operands: []float64{2, 3}, Result: 5}
	if err := repo.Save(ctx, &first); err != nil {
		t.Fatalf("save first calculation: %v", err)
	}
	second := domain.Calculation{Operation: domain.Percentage, Operands: []float64{200, 15}, Result: 30}
	if err := repo.Save(ctx, &second); err != nil {
		t.Fatalf("save second calculation: %v", err)
	}
	if first.ID == 0 || first.CreatedAt.IsZero() || second.ID <= first.ID {
		t.Fatalf("saved records were not returned: first=%+v second=%+v", first, second)
	}

	items, total, err := repo.List(ctx, 1, 0)
	if err != nil || total != 2 || len(items) != 1 || items[0].ID != second.ID {
		t.Fatalf("List(1,0) = %+v, total=%d, error=%v", items, total, err)
	}
	items, total, err = repo.List(ctx, 10, 1)
	if err != nil || total != 2 || len(items) != 1 || items[0].ID != first.ID {
		t.Fatalf("List(10,1) = %+v, total=%d, error=%v", items, total, err)
	}
	got, err := repo.Get(ctx, first.ID)
	if err != nil || got.Result != 5 || len(got.Operands) != 2 {
		t.Fatalf("Get() = %+v, error=%v", got, err)
	}
	if _, err := repo.Get(ctx, 99999); !errors.Is(err, application.ErrNotFound) {
		t.Fatalf("Get(missing) error = %v, want ErrNotFound", err)
	}

	if err := runner.Down(); err != nil {
		t.Fatalf("migration down: %v", err)
	}
	if err := runner.Up(); err != nil {
		t.Fatalf("migration up after down: %v", err)
	}
	var exists bool
	if err := db.QueryRowContext(ctx, `SELECT to_regclass('calculations') IS NOT NULL`).Scan(&exists); err != nil || !exists {
		t.Fatalf("calculations table missing after up/down/up: exists=%v error=%v", exists, err)
	}
}
