package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

type Storage struct {
	Pool *pgxpool.Pool
}

func NewPostgresConnection(ctx context.Context, dsn string, log *slog.Logger) (*Storage, error) {
	const op = "database.NewPostgresConnection"

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctxTimeout, config)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := pool.Ping(ctxTimeout); err != nil {
		return nil, fmt.Errorf("%s: ping failed: %w", op, err)
	}

	log.Info("successfully connected to postgres")

	if err := runMigrations(dsn, log); err != nil {
		return nil, fmt.Errorf("%s: migrations failed: %w", op, err)
	}

	return &Storage{Pool: pool}, nil
}

// runMigrations открывает временное стандартное подключение для goose и накатывает SQL-файлы.
func runMigrations(dsn string, log *slog.Logger) error {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	log.Info("running database migrations...")

	if err := goose.Up(db, "migrations"); err != nil {
		return err
	}

	log.Info("database migrations applied successfully")
	return nil
}
