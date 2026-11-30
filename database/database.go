package database

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS containers (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE,
	runtime_id TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS services (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS service_containers (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	service_id INTEGER NOT NULL REFERENCES services(id) ON DELETE CASCADE,
	container_id INTEGER NOT NULL REFERENCES containers(id) ON DELETE CASCADE,
	UNIQUE(service_id, container_id)
);

CREATE TABLE IF NOT EXISTS logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	ts TEXT NOT NULL,
	hostname TEXT NOT NULL DEFAULT '',
	container_id INTEGER NOT NULL REFERENCES containers(id),
	stream TEXT NOT NULL,
	level TEXT NOT NULL,
	message TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_logs_ts ON logs(ts);
CREATE INDEX IF NOT EXISTS idx_logs_container_ts ON logs(container_id, ts);
CREATE INDEX IF NOT EXISTS idx_logs_level_ts ON logs(level, ts);
CREATE INDEX IF NOT EXISTS idx_logs_hostname_ts ON logs(hostname, ts);

CREATE TABLE IF NOT EXISTS alerts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	ts TEXT NOT NULL,
	hostname TEXT NOT NULL DEFAULT '',
	service_id INTEGER NOT NULL REFERENCES services(id),
	level TEXT NOT NULL,
	message TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_alerts_ts ON alerts(ts);
CREATE INDEX IF NOT EXISTS idx_alerts_service_ts ON alerts(service_id, ts);
CREATE INDEX IF NOT EXISTS idx_alerts_level_ts ON alerts(level, ts);
CREATE INDEX IF NOT EXISTS idx_alerts_hostname_ts ON alerts(hostname, ts);
`

type AlertEvent struct {
	Time    time.Time
	Service string
	Level   string
	Message string
}

type ListLogsFilter struct {
	Hostname string
	Service  string
	Level    string
	Limit    int
	Since    string
	Until    string
}

type LogRow struct {
	Timestamp     string `json:"timestamp"`
	ContainerName string `json:"container_name,omitempty"`
	Service       string `json:"service,omitempty"`
	Level         string `json:"level"`
	Message       string `json:"message"`
}

type Container struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	RuntimeID string `json:"runtime_id"`
}

type Service struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ServiceContainerLink struct {
	ID            int64  `json:"id"`
	ServiceID     int64  `json:"service_id"`
	ServiceName   string `json:"service_name"`
	ContainerID   int64  `json:"container_id"`
	ContainerName string `json:"container_name"`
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

	if _, err := db.Exec(`PRAGMA foreign_keys=ON;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("pragma foreign_keys: %w", err)
	}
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
	var hasContainers int
	if err := db.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'table' AND name = 'containers'`).Scan(&hasContainers); err != nil {
		return err
	}

	if hasContainers == 0 {
		// Old denormalized schema — wipe once and rebuild.
		for _, table := range []string{"logs", "alerts", "service_containers", "services", "containers"} {
			if _, err := db.Exec(`DROP TABLE IF EXISTS ` + table); err != nil {
				return err
			}
		}
	}

	_, err := db.Exec(schema)
	return err
}
