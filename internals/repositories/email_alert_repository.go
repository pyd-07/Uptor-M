package repositories

import (
	"context"

	"github.com/pyd-07/Uptor/internals/logging"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/utils"
)

type EmailAlertRepository struct {
	db DBTX
}

func NewEmailAlertRepository(db DBTX) *EmailAlertRepository {
	return &EmailAlertRepository{db: db}
}

func (r *EmailAlertRepository) Create(ctx context.Context, alert *models.EmailAlert) (*models.EmailAlert, error) {
	query := `
		INSERT INTO email_alerts (alert_id, recipient_email, status)
		VALUES ($1, $2, COALESCE(NULLIF($3, ''), 'pending'))
		RETURNING id, alert_id, recipient_email, status, attempts, last_error, sent_at, created_at
	`

	var created models.EmailAlert
	err := r.db.QueryRow(ctx, query, alert.AlertID, alert.RecipientEmail, alert.Status).Scan(
		&created.ID,
		&created.AlertID,
		&created.RecipientEmail,
		&created.Status,
		&created.Attempts,
		&created.LastError,
		&created.SentAt,
		&created.CreatedAt,
	)
	if err != nil {
		logging.FromContext(ctx).Error("insert email alert query failed", "error", err)
		return nil, mapRepositoryError(err)
	}

	return &created, nil
}

func (r *EmailAlertRepository) ListPendingForDelivery(ctx context.Context, limit, maxAttempts int) ([]models.EmailAlertDelivery, error) {
	query := `
		SELECT
			ea.id,
			ea.alert_id,
			ea.recipient_email,
			ea.status,
			ea.attempts,
			ea.last_error,
			ea.sent_at,
			ea.created_at,
			ma.type,
			ma.message,
			ma.organization_id,
			ma.monitor_id,
			m.name,
			m.url
		FROM email_alerts ea
		INNER JOIN monitor_alerts ma ON ma.id = ea.alert_id
		INNER JOIN monitors m ON m.id = ma.monitor_id
		WHERE ea.status = 'pending'
		  AND ea.attempts < $1
		ORDER BY ea.created_at ASC
		LIMIT $2
	`

	rows, err := r.db.Query(ctx, query, maxAttempts, limit)
	if err != nil {
		logging.FromContext(ctx).Error("list pending email alerts query failed", "error", err)
		return nil, mapRepositoryError(err)
	}
	defer rows.Close()

	var alerts []models.EmailAlertDelivery
	for rows.Next() {
		var alert models.EmailAlertDelivery
		if err := rows.Scan(
			&alert.ID,
			&alert.AlertID,
			&alert.RecipientEmail,
			&alert.Status,
			&alert.Attempts,
			&alert.LastError,
			&alert.SentAt,
			&alert.CreatedAt,
			&alert.AlertType,
			&alert.AlertMessage,
			&alert.OrganizationID,
			&alert.MonitorID,
			&alert.MonitorName,
			&alert.MonitorURL,
		); err != nil {
			logging.FromContext(ctx).Error("scan pending email alert row failed", "error", err)
			return nil, mapRepositoryError(err)
		}
		alerts = append(alerts, alert)
	}
	if err := rows.Err(); err != nil {
		logging.FromContext(ctx).Error("iterate pending email alert rows failed", "error", err)
		return nil, mapRepositoryError(err)
	}

	return alerts, nil
}

func (r *EmailAlertRepository) MarkSent(ctx context.Context, emailAlertID string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE email_alerts
		SET status = 'sent',
			sent_at = NOW(),
			last_error = NULL
		WHERE id = $1
	`, emailAlertID)
	if err != nil {
		logging.FromContext(ctx).Error("mark email alert sent query failed", "error", err)
		return mapRepositoryError(err)
	}
	if tag.RowsAffected() == 0 {
		return utils.ErrNotFound
	}
	return nil
}

func (r *EmailAlertRepository) RecordFailure(ctx context.Context, emailAlertID, lastError string, maxAttempts int) (*models.EmailAlert, error) {
	query := `
		UPDATE email_alerts
		SET attempts = attempts + 1,
			last_error = $2,
			status = CASE
				WHEN attempts + 1 >= $3 THEN 'failed'
				ELSE 'pending'
			END
		WHERE id = $1
		RETURNING id, alert_id, recipient_email, status, attempts, last_error, sent_at, created_at
	`

	var updated models.EmailAlert
	err := r.db.QueryRow(ctx, query, emailAlertID, lastError, maxAttempts).Scan(
		&updated.ID,
		&updated.AlertID,
		&updated.RecipientEmail,
		&updated.Status,
		&updated.Attempts,
		&updated.LastError,
		&updated.SentAt,
		&updated.CreatedAt,
	)
	if err != nil {
		logging.FromContext(ctx).Error("record email alert failure query failed", "error", err)
		return nil, mapRepositoryError(err)
	}

	return &updated, nil
}
