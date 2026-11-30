package database

import (
	"context"
	"database/sql"
	"time"

	"github.com/Mnichus3142/Feidipides/collector"
)

// MaxLogLimit is the largest page of logs or alerts a query may return.
const MaxLogLimit = 200

func InsertLog(ctx context.Context, db *sql.DB, hostname string, event collector.LogEvent) error {
	containerID, err := EnsureContainer(ctx, db, event.Name, event.ContainerID)
	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO logs (ts, hostname, container_id, stream, level, message)
		VALUES (?, ?, ?, ?, ?, ?)`,
		event.Time.UTC().Format(time.RFC3339Nano),
		hostname,
		containerID,
		event.Stream,
		event.Level,
		event.Message,
	)
	return err
}

func InsertAlert(ctx context.Context, db *sql.DB, hostname string, event AlertEvent) error {
	serviceID, err := EnsureService(ctx, db, event.Service)
	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO alerts (ts, hostname, service_id, level, message)
		VALUES (?, ?, ?, ?, ?)`,
		event.Time.UTC().Format(time.RFC3339Nano),
		hostname,
		serviceID,
		event.Level,
		event.Message,
	)
	return err
}

func GetLogs(ctx context.Context, db *sql.DB, filter ListLogsFilter) ([]LogRow, error) {
	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	if filter.Limit > MaxLogLimit {
		filter.Limit = MaxLogLimit
	}

	if filter.Service != "" {
		return getServiceLogs(ctx, db, filter)
	}
	return getHostLogs(ctx, db, filter)
}

func getHostLogs(ctx context.Context, db *sql.DB, filter ListLogsFilter) ([]LogRow, error) {
	query := `
		SELECT l.ts, c.name, l.level, l.message
		FROM logs l
		JOIN containers c ON c.id = l.container_id
		WHERE 1=1`
	args := make([]any, 0, 5)

	if filter.Hostname != "" {
		query += ` AND l.hostname = ?`
		args = append(args, filter.Hostname)
	}
	if filter.Level != "" {
		query += ` AND l.level = ?`
		args = append(args, filter.Level)
	}
	if filter.Since != "" {
		query += ` AND l.ts >= ?`
		args = append(args, filter.Since)
	}
	if filter.Until != "" {
		query += ` AND l.ts <= ?`
		args = append(args, filter.Until)
	}

	query += ` ORDER BY l.ts DESC LIMIT ?`
	args = append(args, filter.Limit)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]LogRow, 0, filter.Limit)
	for rows.Next() {
		var row LogRow
		if err := rows.Scan(&row.Timestamp, &row.ContainerName, &row.Level, &row.Message); err != nil {
			return nil, err
		}
		logs = append(logs, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return logs, nil
}

func getServiceLogs(ctx context.Context, db *sql.DB, filter ListLogsFilter) ([]LogRow, error) {
	query := `
		SELECT a.ts, s.name, a.level, a.message
		FROM alerts a
		JOIN services s ON s.id = a.service_id
		WHERE s.name = ?`
	args := []any{filter.Service}

	if filter.Level != "" {
		query += ` AND a.level = ?`
		args = append(args, filter.Level)
	}
	if filter.Since != "" {
		query += ` AND a.ts >= ?`
		args = append(args, filter.Since)
	}
	if filter.Until != "" {
		query += ` AND a.ts <= ?`
		args = append(args, filter.Until)
	}

	query += ` ORDER BY a.ts DESC LIMIT ?`
	args = append(args, filter.Limit)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]LogRow, 0, filter.Limit)
	for rows.Next() {
		var row LogRow
		if err := rows.Scan(&row.Timestamp, &row.Service, &row.Level, &row.Message); err != nil {
			return nil, err
		}
		logs = append(logs, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return logs, nil
}
