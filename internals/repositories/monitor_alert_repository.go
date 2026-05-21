package repositories

import (
	"context"

	"github.com/pyd-07/Uptor/internals/logging"
	"github.com/pyd-07/Uptor/internals/models"
)

type MonitorAlertRepository struct {
	db DBTX
}

func NewMonitorAlertRepository(db DBTX) *MonitorAlertRepository {
	return &MonitorAlertRepository{db: db}
}

func (r *MonitorAlertRepository) Create(ctx context.Context, alert *models.MonitorAlert) (*models.MonitorAlert, error) {
	query := `
		INSERT INTO monitor_alerts (organization_id, monitor_id, type, message)
		VALUES ($1, $2, $3, $4)
		RETURNING id, organization_id, monitor_id, type, message, created_at
	`

	var created models.MonitorAlert
	err := r.db.QueryRow(ctx,
		query,
		alert.OrganizationID,
		alert.MonitorID,
		alert.Type,
		alert.Message,
	).Scan(
		&created.ID,
		&created.OrganizationID,
		&created.MonitorID,
		&created.Type,
		&created.Message,
		&created.CreatedAt,
	)
	if err != nil {
		logging.FromContext(ctx).Error("insert monitor alert query failed", "error", err)
		return nil, mapRepositoryError(err)
	}

	return &created, nil
}
