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

const alertsSchema = `
CREATE TABLE IF NOT EXISTS alerts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	ts TEXT NOT NULL,
	hostname TEXT NOT NULL DEFAULT '',
	service TEXT NOT NULL,
	level TEXT NOT NULL,
	message TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_alerts_ts ON alerts(ts);
CREATE INDEX IF NOT EXISTS idx_alerts_service_ts ON alerts(service, ts);
CREATE INDEX IF NOT EXISTS idx_alerts_level_ts ON alerts(level, ts);
CREATE INDEX IF NOT EXISTS idx_alerts_hostname_ts ON alerts(hostname, ts);
`

type AlertEvent struct {
	Time    time.Time
	Service string
	Level   string
	Message string
}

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

	_, err := db.Exec(`ALTER TABLE logs ADD COLUMN hostname TEXT NOT NULL DEFAULT ''`)
	if err != nil && !strings.Contains(err.Error(), "duplicate column") {
		return err
	}

	return migrateAlerts(db)
}

func migrateAlerts(db *sql.DB) error {
	var hasService int
	err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('alerts') WHERE name = 'service'`).Scan(&hasService)
	if err != nil {
		return err
	}

	if hasService == 0 {
		// Old alerts shape (container_*) or missing table — rebuild once.
		if _, err := db.Exec(`DROP TABLE IF EXISTS alerts`); err != nil {
			return err
		}
	}

	_, err = db.Exec(alertsSchema)
	return err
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

func InsertAlert(ctx context.Context, db *sql.DB, hostname string, event AlertEvent) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO alerts (ts, hostname, service, level, message)
		VALUES (?, ?, ?, ?, ?)`,
		event.Time.UTC().Format(time.RFC3339Nano),
		hostname,
		event.Service,
		event.Level,
		event.Message,
	)
	return err
}
