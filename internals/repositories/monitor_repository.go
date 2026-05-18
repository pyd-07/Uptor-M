package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyd-07/Uptor/internals/models"
)

func GetMonitors(ctx context.Context, db *pgxpool.Pool, organizationID string) ([]models.Monitor, error) {
    query := `
        SELECT id, name, url, organization_id, status, status_code, interval_sec, timeout_ms, created_at, active
        FROM monitors
        WHERE organization_id = $1 AND deleted = false
    `
    rows, err := db.Query(ctx, query, organizationID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var monitors []models.Monitor
    for rows.Next() {
        var m models.Monitor
        err := rows.Scan(
            &m.ID,
            &m.Name,
            &m.URL,
            &m.OrganizationID,
            &m.Status,
            &m.StatusCode,
            &m.IntervalSec,
            &m.TimeoutMs,
            &m.CreatedAt,
            &m.Active,
        )
        if err != nil {
            return nil, err
        }
        monitors = append(monitors, m)
    }

    return monitors, nil
}


func GetMonitorByName(ctx context.Context, db *pgxpool.Pool, name string) (*models.Monitor, error) {
	var monitor models.Monitor
	query := `
		SELECT id, name, url, organization_id, status, status_code, interval_sec, timeout_ms, created_at, active
		FROM monitors
		WHERE name = $1 AND deleted = false
	`
	err := db.QueryRow(ctx, query, name).Scan(
		&monitor.ID,
		&monitor.Name,
		&monitor.URL,
		&monitor.OrganizationID,
		&monitor.Status,
		&monitor.StatusCode,
		&monitor.IntervalSec,
		&monitor.TimeoutMs,
		&monitor.CreatedAt,
		&monitor.Active,
	)
	if err != nil {
		return nil, err
	}
	return &monitor, nil
}

func CreateMonitor(ctx context.Context, db *pgxpool.Pool, monitorRequest models.CreateMonitorRequest) (*models.Monitor, error) {
	_, err := GetMonitorByName(ctx, db, monitorRequest.Name)
	if err == nil {
		return &models.Monitor{}, errors.New("MONITOR_ALREADY_EXISTS")
	}
	var monitor models.Monitor
	query := `
		INSERT INTO monitors (organization_id, name, url, interval_sec, timeout_ms)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, url, organization_id, status, status_code, interval_sec, timeout_ms, created_at, active
	`
	err = db.QueryRow(ctx, query,
		monitorRequest.OrganizationID,
		monitorRequest.Name,
		monitorRequest.URL,
		monitorRequest.IntervalSec,
		monitorRequest.TimeoutMs,
	).Scan(
		&monitor.ID,
		&monitor.Name,
		&monitor.URL,
		&monitor.OrganizationID,
		&monitor.Status,
		&monitor.StatusCode,
		&monitor.IntervalSec,
		&monitor.TimeoutMs,
		&monitor.CreatedAt,
		&monitor.Active,
	)
	if err != nil {
		return &models.Monitor{}, err
	}
	return &monitor, nil
}