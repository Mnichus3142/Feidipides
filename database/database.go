package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Mnichus3142/Feidipides/collector"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	ts TEXT NOT NULL,
	hostname TEXT NOT NULL DEFAULT '',
	container_id TEXT NOT NULL,
	container_name TEXT NOT NULL,
	stream TEXT NOT NULL,
	level TEXT NOT NULL,
	message TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_logs_ts ON logs(ts);
CREATE INDEX IF NOT EXISTS idx_logs_container_ts ON logs(container_id, ts);
CREATE INDEX IF NOT EXISTS idx_logs_level_ts ON logs(level, ts);
CREATE INDEX IF NOT EXISTS idx_logs_hostname_ts ON logs(hostname, ts);
`

func GetDB() (*sql.DB, error) {
	path := os.Getenv("DB_FILE")
	if path == "" {
		path = "./logs.db"
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)

	if _, err := db.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("pragma journal_mode: %w", err)
	}
	if _, err := db.Exec(`PRAGMA busy_timeout=5000;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("pragma busy_timeout: %w", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	if err := Migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func Migrate(db *sql.DB) error {
	if _, err := db.Exec(schema); err != nil {
		return err
	}

	// Existing DBs created before hostname column.
	_, err := db.Exec(`ALTER TABLE logs ADD COLUMN hostname TEXT NOT NULL DEFAULT ''`)
	if err != nil && !strings.Contains(err.Error(), "duplicate column") {
		return err
	}

	return nil
}

func InsertLog(ctx context.Context, db *sql.DB, hostname string, event collector.LogEvent) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO logs (ts, hostname, container_id, container_name, stream, level, message)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		event.Time.UTC().Format(time.RFC3339Nano),
		hostname,
		event.ContainerID,
		event.Name,
		event.Stream,
		event.Level,
		event.Message,
	)
	return err
}
