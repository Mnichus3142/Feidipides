package database

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

func EnsureContainer(ctx context.Context, db *sql.DB, name, runtimeID string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, errors.New("container name is required")
	}
	runtimeID = strings.TrimSpace(runtimeID)

	_, err := db.ExecContext(ctx, `
		INSERT INTO containers (name, runtime_id)
		VALUES (?, ?)
		ON CONFLICT(name) DO UPDATE SET
			runtime_id = CASE
				WHEN excluded.runtime_id != '' THEN excluded.runtime_id
				ELSE containers.runtime_id
			END`, name, runtimeID)
	if err != nil {
		return 0, err
	}

	var id int64
	err = db.QueryRowContext(ctx, `SELECT id FROM containers WHERE name = ?`, name).Scan(&id)
	return id, err
}

func EnsureService(ctx context.Context, db *sql.DB, name string) (int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, errors.New("service name is required")
	}

	_, err := db.ExecContext(ctx, `
		INSERT INTO services (name) VALUES (?)
		ON CONFLICT(name) DO NOTHING`, name)
	if err != nil {
		return 0, err
	}

	var id int64
	err = db.QueryRowContext(ctx, `SELECT id FROM services WHERE name = ?`, name).Scan(&id)
	return id, err
}

func ListContainers(ctx context.Context, db *sql.DB) ([]Container, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, name, runtime_id
		FROM containers
		ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Container, 0)
	for rows.Next() {
		var item Container
		if err := rows.Scan(&item.ID, &item.Name, &item.RuntimeID); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ListServices(ctx context.Context, db *sql.DB) ([]Service, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, name
		FROM services
		ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]Service, 0)
	for rows.Next() {
		var item Service
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ListServiceContainerLinks(ctx context.Context, db *sql.DB) ([]ServiceContainerLink, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT sc.id, sc.service_id, s.name, sc.container_id, c.name
		FROM service_containers sc
		JOIN services s ON s.id = sc.service_id
		JOIN containers c ON c.id = sc.container_id
		ORDER BY s.name, c.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]ServiceContainerLink, 0)
	for rows.Next() {
		var item ServiceContainerLink
		if err := rows.Scan(
			&item.ID,
			&item.ServiceID,
			&item.ServiceName,
			&item.ContainerID,
			&item.ContainerName,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func GetServiceContainerLink(ctx context.Context, db *sql.DB, id int64) (ServiceContainerLink, error) {
	var item ServiceContainerLink
	err := db.QueryRowContext(ctx, `
		SELECT sc.id, sc.service_id, s.name, sc.container_id, c.name
		FROM service_containers sc
		JOIN services s ON s.id = sc.service_id
		JOIN containers c ON c.id = sc.container_id
		WHERE sc.id = ?`, id).Scan(
		&item.ID,
		&item.ServiceID,
		&item.ServiceName,
		&item.ContainerID,
		&item.ContainerName,
	)
	if err != nil {
		return ServiceContainerLink{}, err
	}
	return item, nil
}

func CreateServiceContainerLink(ctx context.Context, db *sql.DB, serviceID, containerID int64) (ServiceContainerLink, error) {
	res, err := db.ExecContext(ctx, `
		INSERT INTO service_containers (service_id, container_id)
		VALUES (?, ?)`, serviceID, containerID)
	if err != nil {
		return ServiceContainerLink{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return ServiceContainerLink{}, err
	}
	return GetServiceContainerLink(ctx, db, id)
}

func UpdateServiceContainerLink(ctx context.Context, db *sql.DB, id, serviceID, containerID int64) (ServiceContainerLink, error) {
	res, err := db.ExecContext(ctx, `
		UPDATE service_containers
		SET service_id = ?, container_id = ?
		WHERE id = ?`, serviceID, containerID, id)
	if err != nil {
		return ServiceContainerLink{}, err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return ServiceContainerLink{}, err
	}
	if n == 0 {
		return ServiceContainerLink{}, sql.ErrNoRows
	}
	return GetServiceContainerLink(ctx, db, id)
}

func DeleteServiceContainerLink(ctx context.Context, db *sql.DB, id int64) error {
	res, err := db.ExecContext(ctx, `DELETE FROM service_containers WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func ResolveServiceID(ctx context.Context, db *sql.DB, id int64, name string) (int64, error) {
	if id > 0 {
		var exists int
		err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM services WHERE id = ?`, id).Scan(&exists)
		if err != nil {
			return 0, err
		}
		if exists == 0 {
			return 0, sql.ErrNoRows
		}
		return id, nil
	}
	return EnsureService(ctx, db, name)
}

func ResolveContainerID(ctx context.Context, db *sql.DB, id int64, name string) (int64, error) {
	if id > 0 {
		var exists int
		err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM containers WHERE id = ?`, id).Scan(&exists)
		if err != nil {
			return 0, err
		}
		if exists == 0 {
			return 0, sql.ErrNoRows
		}
		return id, nil
	}
	return EnsureContainer(ctx, db, name, "")
}
