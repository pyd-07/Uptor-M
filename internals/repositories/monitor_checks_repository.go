package repositories

import (
	"context"

	"github.com/pyd-07/Uptor/internals/logging"
	"github.com/pyd-07/Uptor/internals/models"
)

type MonitorCheckRepository struct {
	db DBTX
}

func NewMonitorCheckRepository(db DBTX) *MonitorCheckRepository {
	return &MonitorCheckRepository{db: db}
}

func (r *MonitorCheckRepository) ListByOrganization(ctx context.Context, organizationID, monitorID string, limit, offset int) ([]models.MonitorCheck, error) {
	query := `
		SELECT mc.id, mc.monitor_id, mc.status, mc.status_code, mc.response_time_ms, mc.error_message, mc.checked_at
		FROM monitor_checks mc
		INNER JOIN monitors m ON m.id = mc.monitor_id
		WHERE m.organization_id = $1
		  AND (NULLIF($2, '') IS NULL OR mc.monitor_id = NULLIF($2, '')::uuid)
		ORDER BY mc.checked_at DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.Query(ctx, query, organizationID, monitorID, limit, offset)
	if err != nil {
		logging.FromContext(ctx).Error("list monitor checks query failed", "error", err)
		return nil, mapRepositoryError(err)
	}
	defer rows.Close()

	var checks []models.MonitorCheck
	for rows.Next() {
		var check models.MonitorCheck
		if err := rows.Scan(
			&check.ID,
			&check.MonitorID,
			&check.Status,
			&check.StatusCode,
			&check.ResponseTimeMs,
			&check.ErrorMessage,
			&check.CheckedAt,
		); err != nil {
			logging.FromContext(ctx).Error("scan monitor check row failed", "error", err)
			return nil, mapRepositoryError(err)
		}
		checks = append(checks, check)
	}
	if err := rows.Err(); err != nil {
		logging.FromContext(ctx).Error("iterate monitor check rows failed", "error", err)
		return nil, mapRepositoryError(err)
	}

	return checks, nil
}

func (r *MonitorCheckRepository) Create(ctx context.Context, check *models.MonitorCheck) (*models.MonitorCheck, error) {
	query := `
		INSERT INTO monitor_checks (monitor_id, status, status_code, response_time_ms, error_message, checked_at)
		VALUES ($1, $2, $3, $4, $5, COALESCE($6, NOW()))
		RETURNING id, monitor_id, status, status_code, response_time_ms, error_message, checked_at
	`

	var created models.MonitorCheck
	err := r.db.QueryRow(ctx,
		query,
		check.MonitorID,
		check.Status,
		check.StatusCode,
		check.ResponseTimeMs,
		check.ErrorMessage,
		check.CheckedAt,
	).Scan(
		&created.ID,
		&created.MonitorID,
		&created.Status,
		&created.StatusCode,
		&created.ResponseTimeMs,
		&created.ErrorMessage,
		&created.CheckedAt,
	)
	if err != nil {
		logging.FromContext(ctx).Error("insert monitor check query failed", "error", err)
		return nil, mapRepositoryError(err)
	}

	return &created, nil
}
