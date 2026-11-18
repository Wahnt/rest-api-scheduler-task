package db

import (
	"context"
	"fmt"
	"log/slog"

	_ "modernc.org/sqlite"

	"github.com/jmoiron/sqlx"
)

type Store struct {
	db     *sqlx.DB
	logger *slog.Logger
}

// New Opens connection and check him, create table
func New(ctx context.Context, dsn string, logger *slog.Logger) (*Store, error) {
	logger = logger.With("component", "db")
	conn, err := sqlx.Connect("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if err := conn.PingContext(ctx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	conn.SetMaxOpenConns(10)
	conn.SetMaxIdleConns(5)

	logger.Info("sqlite connected")
	return &Store{db: conn, logger: logger}, nil
}

func (s *Store) Close() error {
	s.logger.Info("closing sqlite connection")
	return s.db.Close()
}

func (s *Store) IsInitialized(ctx context.Context) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(ctx, `
				SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type='table' AND
				name='scheduler')`,
	).Scan(&exists)
	if err != nil {
		s.logger.Error("check scheduler table failed", "err", err)
		return false, fmt.Errorf("check table: %w", err)
	}

	s.logger.Debug("scheduler table check", "exists", exists)
	return exists, err
}

// Init create a table if not exists
func (s *Store) Init(ctx context.Context) error {
	const ddlTable = `CREATE TABLE IF NOT EXISTS scheduler (
		id 		INTEGER PRIMARY KEY AUTOINCREMENT,
		date	TEXT	NOT NULL,
		title	TEXT	NOT NULL,
		comment	TEXT	NOT NULL DEFAULT '',
		repeat	TEXT	NOT NULL DEFAULT '')`

	const ddlIndex = `CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler (date)`

	s.logger.Info("initializing schema")

	if _, err := s.db.ExecContext(ctx, ddlTable); err != nil {
		s.logger.Error("create table failed", "err", err)
		return fmt.Errorf("create table: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, ddlIndex); err != nil {
		s.logger.Error("create index failed", "err", err)
		return fmt.Errorf("create index: %w", err)
	}

	s.logger.Info("schema initialized")
	return nil
}
