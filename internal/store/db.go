package store

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	_ "modernc.org/sqlite"
)

// Store owns the SQLite database handle and the prepared migration state.
// All access goes through Store so tests and the service share one lifecycle.
type Store struct {
	db *sql.DB
	mu sync.Mutex
}

// Open opens (or creates) the SQLite database at path and runs migrations.
func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the underlying database handle.
func (s *Store) Close() error { return s.db.Close() }

// DB exposes the raw handle for stores. Callers must not close it.
func (s *Store) DB() *sql.DB { return s.db }

// Lock serializes cross-entity operations (e.g. launch of a drill that
// snapshots many terminals) so the plan freezes atomically.
func (s *Store) Lock()   { s.mu.Lock() }
func (s *Store) Unlock() { s.mu.Unlock() }

// migrate creates all tables if they do not exist.
func (s *Store) migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS regions (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	code       TEXT NOT NULL UNIQUE,
	name       TEXT NOT NULL,
	parent_id  INTEGER,
	level      INTEGER NOT NULL DEFAULT 0,
	language   TEXT NOT NULL DEFAULT '',
	active     INTEGER NOT NULL DEFAULT 1,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS terminals (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	code         TEXT NOT NULL UNIQUE,
	name         TEXT NOT NULL,
	region_id    INTEGER NOT NULL,
	device_type  TEXT NOT NULL DEFAULT 'siren',
	status       TEXT NOT NULL DEFAULT 'online',
	languages    TEXT NOT NULL DEFAULT '[]',
	max_volume   INTEGER NOT NULL DEFAULT 100,
	is_mobile    INTEGER NOT NULL DEFAULT 0,
	has_display  INTEGER NOT NULL DEFAULT 0,
	battery_cap  INTEGER NOT NULL DEFAULT 100,
	created_at   TEXT NOT NULL,
	updated_at   TEXT NOT NULL,
	FOREIGN KEY (region_id) REFERENCES regions(id)
);

CREATE TABLE IF NOT EXISTS templates (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	code       TEXT NOT NULL UNIQUE,
	name       TEXT NOT NULL,
	language   TEXT NOT NULL DEFAULT '',
	priority   INTEGER NOT NULL DEFAULT 0,
	content    TEXT NOT NULL,
	max_ttl    INTEGER NOT NULL DEFAULT 300,
	status     TEXT NOT NULL DEFAULT 'draft',
	version    INTEGER NOT NULL DEFAULT 1,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS drills (
	id              INTEGER PRIMARY KEY AUTOINCREMENT,
	code            TEXT NOT NULL UNIQUE,
	title           TEXT NOT NULL,
	template_id     INTEGER NOT NULL,
	template_version INTEGER NOT NULL DEFAULT 1,
	language        TEXT NOT NULL,
	priority        INTEGER NOT NULL DEFAULT 0,
	target_regions  TEXT NOT NULL DEFAULT '[]',
	status          TEXT NOT NULL DEFAULT 'draft',
	plan_snapshot   TEXT NOT NULL DEFAULT '',
	created_at      TEXT NOT NULL,
	updated_at      TEXT NOT NULL,
	launched_at     TEXT,
	sealed_at       TEXT
);

CREATE TABLE IF NOT EXISTS route_decisions (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	drill_id      INTEGER NOT NULL,
	terminal_id   INTEGER NOT NULL,
	terminal_code TEXT NOT NULL,
	region_id     INTEGER NOT NULL,
	action        TEXT NOT NULL,
	reason        TEXT NOT NULL,
	language_ok   INTEGER NOT NULL DEFAULT 0,
	coverage_ok   INTEGER NOT NULL DEFAULT 0,
	priority_ok   INTEGER NOT NULL DEFAULT 0,
	limit_ok      INTEGER NOT NULL DEFAULT 0,
	created_at    TEXT NOT NULL,
	UNIQUE(drill_id, terminal_id)
);

CREATE TABLE IF NOT EXISTS receipts (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	drill_id      INTEGER NOT NULL,
	terminal_id   INTEGER NOT NULL,
	terminal_code TEXT NOT NULL,
	outcome       TEXT NOT NULL,
	error_code    TEXT NOT NULL DEFAULT '',
	message       TEXT NOT NULL DEFAULT '',
	attempt       INTEGER NOT NULL DEFAULT 1,
	created_at    TEXT NOT NULL,
	UNIQUE(drill_id, terminal_id)
);

CREATE TABLE IF NOT EXISTS reviews (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	drill_id       INTEGER NOT NULL UNIQUE,
	drill_code     TEXT NOT NULL,
	targeted_count INTEGER NOT NULL DEFAULT 0,
	ack_count      INTEGER NOT NULL DEFAULT 0,
	nack_count     INTEGER NOT NULL DEFAULT 0,
	timeout_count  INTEGER NOT NULL DEFAULT 0,
	failed_regions TEXT NOT NULL DEFAULT '[]',
	summary        TEXT NOT NULL DEFAULT '',
	created_at     TEXT NOT NULL
);
`
	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}

// Tx runs fn inside a transaction, rolling back on error.
func (s *Store) Tx(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
