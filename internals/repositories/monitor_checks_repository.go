package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyd-07/Uptor/internals/models"
)

func GetMonitorChecks(ctx context.Context, db *pgxpool.Pool, monitorID string) ([]models.MonitorCheck, error) {
	
	_, err := GetMonitorById(ctx, db, monitorID)
	if err != nil {
		return nil, err
	}
	
	query := `
        SELECT id, monitor_id, status_code, response_time_ms, error_message, checked_at
        FROM monitor_checks
        WHERE monitor_id = $1
        ORDER BY checked_at DESC
        LIMIT 100
    `
	rows, err := db.Query(ctx, query, monitorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var checks []models.MonitorCheck
	for rows.Next() {
		var c models.MonitorCheck
		err := rows.Scan(
			&c.ID,
			&c.MonitorID,
			&c.StatusCode,
			&c.ResponseTimeMs,
			&c.ErrorMessage,
			&c.CheckedAt,
		)
		if err != nil {
			return nil, err
		}
		checks = append(checks, c)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return checks, nil
}

func CreateMonitorCheck(ctx context.Context, db *pgxpool.Pool, check *models.MonitorCheck) error {
	query := `
		INSERT INTO monitor_checks (monitor_id, status_code, response_time_ms, error_message, checked_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := db.Exec(ctx,
		query,
		check.MonitorID,
		check.StatusCode,
		check.ResponseTimeMs,
		check.ErrorMessage,
		check.CheckedAt)
	if err != nil {
		return err
	}
	return nil
}
