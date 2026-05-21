package services

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyd-07/Uptor/internals/dto"
	"github.com/pyd-07/Uptor/internals/logging"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/repositories"
)

const (
	defaultMonitorIntervalSec = 300
	defaultMonitorTimeoutMs   = 5000
	defaultPageLimit          = 50
	defaultChecksLimit        = 100
)

type MonitorService struct {
	db            *pgxpool.Pool
	monitors      *repositories.MonitorRepository
	monitorChecks *repositories.MonitorCheckRepository
}

type MonitorCheckResult struct {
	MonitorID      string
	Status         string
	StatusCode     int
	ResponseTimeMs int
	ErrorMessage   *string
	CheckedAt      time.Time
}

func NewMonitorService(db *pgxpool.Pool, monitors *repositories.MonitorRepository, monitorChecks *repositories.MonitorCheckRepository) *MonitorService {
	return &MonitorService{db: db, monitors: monitors, monitorChecks: monitorChecks}
}

func (s *MonitorService) Create(ctx context.Context, organizationID string, request dto.CreateMonitorRequest) (*models.Monitor, error) {
	ctx = logging.WithOrganizationID(ctx, organizationID)

	intervalSec := request.IntervalSec
	if intervalSec == 0 {
		intervalSec = defaultMonitorIntervalSec
	}

	timeoutMs := request.TimeoutMs
	if timeoutMs == 0 {
		timeoutMs = defaultMonitorTimeoutMs
	}

	created, err := s.monitors.Create(ctx, &models.Monitor{
		OrganizationID: organizationID,
		Name:           request.Name,
		URL:            request.URL,
		IntervalSec:    intervalSec,
		TimeoutMs:      timeoutMs,
	})
	if err != nil {
		logging.FromContext(ctx).Error("create monitor failed", "error", err)
		return nil, err
	}

	logging.FromContext(logging.WithMonitorID(ctx, created.ID)).Debug("monitor created")
	return created, nil
}

func (s *MonitorService) List(ctx context.Context, organizationID string, query dto.ListMonitorsQuery) ([]models.Monitor, error) {
	limit := query.Limit
	if limit == 0 {
		limit = defaultPageLimit
	}

	return s.monitors.ListByOrganization(ctx, organizationID, limit, query.Offset)
}

func (s *MonitorService) Delete(ctx context.Context, organizationID, monitorID string) error {
	ctx = logging.WithOrganizationID(ctx, organizationID)
	ctx = logging.WithMonitorID(ctx, monitorID)

	if err := s.monitors.DeleteByIDInOrganization(ctx, organizationID, monitorID); err != nil {
		logging.FromContext(ctx).Error("delete monitor failed", "error", err)
		return err
	}

	logging.FromContext(ctx).Debug("monitor deleted")
	return nil
}

func (s *MonitorService) ListChecks(ctx context.Context, organizationID string, query dto.ListMonitorChecksQuery) ([]models.MonitorCheck, error) {
	ctx = logging.WithOrganizationID(ctx, organizationID)
	if query.MonitorID != "" {
		ctx = logging.WithMonitorID(ctx, query.MonitorID)
	}

	limit := query.Limit
	if limit == 0 {
		limit = defaultChecksLimit
	}

	if query.MonitorID != "" {
		if _, err := s.monitors.FindByIDInOrganization(ctx, organizationID, query.MonitorID); err != nil {
			logging.FromContext(ctx).Warn("monitor check query rejected", "error", err)
			return nil, err
		}
	}

	checks, err := s.monitorChecks.ListByOrganization(ctx, organizationID, query.MonitorID, limit, query.Offset)
	if err != nil {
		logging.FromContext(ctx).Error("list monitor checks failed", "error", err)
		return nil, err
	}

	logging.FromContext(ctx).Debug("monitor checks listed", "count", len(checks))
	return checks, nil
}

func (s *MonitorService) ListActiveForChecking(ctx context.Context) ([]models.Monitor, error) {
	return s.monitors.ListActive(ctx)
}

func (s *MonitorService) RecordCheckResult(ctx context.Context, result MonitorCheckResult) (*models.MonitorCheck, error) {
	ctx = logging.WithMonitorID(ctx, result.MonitorID)

	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		logging.FromContext(ctx).Error("begin monitor check transaction failed", "error", err)
		return nil, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// The worker reports one completed check. The service keeps the two database
	// writes together so check history and the monitor's current status cannot
	// drift apart when one write succeeds and the other fails.
	monitors := repositories.NewMonitorRepository(tx)
	monitorChecks := repositories.NewMonitorCheckRepository(tx)
	monitorAlerts := repositories.NewMonitorAlertRepository(tx)
	emailAlerts := repositories.NewEmailAlertRepository(tx)
	organizations := repositories.NewOrganizationRepository(tx)

	monitor, err := monitors.FindByIDForUpdate(ctx, result.MonitorID)
	if err != nil {
		logging.FromContext(ctx).Error("load monitor for alert transition failed", "error", err)
		return nil, err
	}
	ctx = logging.WithOrganizationID(ctx, monitor.OrganizationID)

	check, err := monitorChecks.Create(ctx, &models.MonitorCheck{
		MonitorID:      result.MonitorID,
		Status:         result.Status,
		StatusCode:     result.StatusCode,
		ResponseTimeMs: result.ResponseTimeMs,
		ErrorMessage:   result.ErrorMessage,
		CheckedAt:      result.CheckedAt,
	})
	if err != nil {
		logging.FromContext(ctx).Error("persist monitor check failed", "error", err)
		return nil, err
	}

	if err := monitors.UpdateStatus(ctx, result.MonitorID, result.Status, result.StatusCode); err != nil {
		logging.FromContext(ctx).Error("update monitor status failed", "error", err)
		return nil, err
	}

	if alertType := MonitorAlertTypeForTransition(monitor.Status, result.Status); alertType != "" {
		// Alert events are created in the same transaction as the state change,
		// but email delivery is only queued here. The separate email worker owns
		// provider calls so uptime checks never wait on external mail services.
		alertService := NewAlertService(monitorAlerts, emailAlerts, organizations)
		if _, err := alertService.CreateAndQueueEmail(ctx, monitor, alertType); err != nil {
			logging.FromContext(ctx).Error("create alert for monitor transition failed", "alert_type", alertType, "error", err)
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		logging.FromContext(ctx).Error("commit monitor check transaction failed", "error", err)
		return nil, err
	}

	return check, nil
}
