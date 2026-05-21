package repositories

import (
	"context"

	"github.com/pyd-07/Uptor/internals/logging"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/utils"
)

type MonitorRepository struct {
	db DBTX
}

func NewMonitorRepository(db DBTX) *MonitorRepository {
	return &MonitorRepository{db: db}
}

func (r *MonitorRepository) Create(ctx context.Context, monitor *models.Monitor) (*models.Monitor, error) {
	query := `
		INSERT INTO monitors (organization_id, name, url, interval_sec, timeout_ms)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, organization_id, name, url, status, status_code, interval_sec, timeout_ms, active, created_at
	`

	var created models.Monitor
	err := r.db.QueryRow(ctx, query,
		monitor.OrganizationID,
		monitor.Name,
		monitor.URL,
		monitor.IntervalSec,
		monitor.TimeoutMs,
	).Scan(
		&created.ID,
		&created.OrganizationID,
		&created.Name,
		&created.URL,
		&created.Status,
		&created.StatusCode,
		&created.IntervalSec,
		&created.TimeoutMs,
		&created.Active,
		&created.CreatedAt,
	)
	if err != nil {
		logging.FromContext(ctx).Error("insert monitor query failed", "error", err)
		return nil, mapRepositoryError(err)
	}

	return &created, nil
}

func (r *MonitorRepository) ListByOrganization(ctx context.Context, organizationID string, limit, offset int) ([]models.Monitor, error) {
	query := `
		SELECT id, organization_id, name, url, status, status_code, interval_sec, timeout_ms, active, created_at
		FROM monitors
		WHERE organization_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(ctx, query, organizationID, limit, offset)
	if err != nil {
		logging.FromContext(ctx).Error("list monitors query failed", "error", err)
		return nil, mapRepositoryError(err)
	}
	defer rows.Close()

	var monitors []models.Monitor
	for rows.Next() {
		var monitor models.Monitor
		if err := rows.Scan(
			&monitor.ID,
			&monitor.OrganizationID,
			&monitor.Name,
			&monitor.URL,
			&monitor.Status,
			&monitor.StatusCode,
			&monitor.IntervalSec,
			&monitor.TimeoutMs,
			&monitor.Active,
			&monitor.CreatedAt,
		); err != nil {
			logging.FromContext(ctx).Error("scan monitor row failed", "error", err)
			return nil, mapRepositoryError(err)
		}
		monitors = append(monitors, monitor)
	}
	if err := rows.Err(); err != nil {
		logging.FromContext(ctx).Error("iterate monitor rows failed", "error", err)
		return nil, mapRepositoryError(err)
	}

	return monitors, nil
}

func (r *MonitorRepository) FindByIDInOrganization(ctx context.Context, organizationID, monitorID string) (*models.Monitor, error) {
	query := `
		SELECT id, organization_id, name, url, status, status_code, interval_sec, timeout_ms, active, created_at
		FROM monitors
		WHERE organization_id = $1 AND id = $2
	`

	var monitor models.Monitor
	err := r.db.QueryRow(ctx, query, organizationID, monitorID).Scan(
		&monitor.ID,
		&monitor.OrganizationID,
		&monitor.Name,
		&monitor.URL,
		&monitor.Status,
		&monitor.StatusCode,
		&monitor.IntervalSec,
		&monitor.TimeoutMs,
		&monitor.Active,
		&monitor.CreatedAt,
	)
	if err != nil {
		logging.FromContext(ctx).Error("find monitor query failed", "error", err)
		return nil, mapRepositoryError(err)
	}

	return &monitor, nil
}

func (r *MonitorRepository) FindByIDForUpdate(ctx context.Context, monitorID string) (*models.Monitor, error) {
	query := `
		SELECT id, organization_id, name, url, status, status_code, interval_sec, timeout_ms, active, created_at
		FROM monitors
		WHERE id = $1
		FOR UPDATE
	`

	var monitor models.Monitor
	err := r.db.QueryRow(ctx, query, monitorID).Scan(
		&monitor.ID,
		&monitor.OrganizationID,
		&monitor.Name,
		&monitor.URL,
		&monitor.Status,
		&monitor.StatusCode,
		&monitor.IntervalSec,
		&monitor.TimeoutMs,
		&monitor.Active,
		&monitor.CreatedAt,
	)
	if err != nil {
		logging.FromContext(ctx).Error("find monitor for update query failed", "error", err)
		return nil, mapRepositoryError(err)
	}

	return &monitor, nil
}

func (r *MonitorRepository) DeleteByIDInOrganization(ctx context.Context, organizationID, monitorID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM monitors WHERE organization_id = $1 AND id = $2`, organizationID, monitorID)
	if err != nil {
		logging.FromContext(ctx).Error("delete monitor query failed", "error", err)
		return mapRepositoryError(err)
	}
	if tag.RowsAffected() == 0 {
		return utils.ErrNotFound
	}
	return nil
}

func (r *MonitorRepository) ListActive(ctx context.Context) ([]models.Monitor, error) {
	query := `
		SELECT id, organization_id, name, url, status, status_code, interval_sec, timeout_ms, active, created_at
		FROM monitors
		WHERE active = TRUE
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		logging.FromContext(ctx).Error("list active monitors query failed", "error", err)
		return nil, mapRepositoryError(err)
	}
	defer rows.Close()

	var monitors []models.Monitor
	for rows.Next() {
		var monitor models.Monitor
		if err := rows.Scan(
			&monitor.ID,
			&monitor.OrganizationID,
			&monitor.Name,
			&monitor.URL,
			&monitor.Status,
			&monitor.StatusCode,
			&monitor.IntervalSec,
			&monitor.TimeoutMs,
			&monitor.Active,
			&monitor.CreatedAt,
		); err != nil {
			logging.FromContext(ctx).Error("scan active monitor row failed", "error", err)
			return nil, mapRepositoryError(err)
		}
		monitors = append(monitors, monitor)
	}
	if err := rows.Err(); err != nil {
		logging.FromContext(ctx).Error("iterate active monitor rows failed", "error", err)
		return nil, mapRepositoryError(err)
	}

	return monitors, nil
}

func (r *MonitorRepository) UpdateStatus(ctx context.Context, monitorID, status string, statusCode int) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE monitors
		SET status = $2, status_code = $3
		WHERE id = $1
	`, monitorID, status, statusCode)
	if err != nil {
		logging.FromContext(ctx).Error("update monitor status query failed", "error", err)
		return mapRepositoryError(err)
	}
	if tag.RowsAffected() == 0 {
		return utils.ErrNotFound
	}
	return nil
}
