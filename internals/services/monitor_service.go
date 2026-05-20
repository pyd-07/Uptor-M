package services

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyd-07/Uptor/internals/dto"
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
	intervalSec := request.IntervalSec
	if intervalSec == 0 {
		intervalSec = defaultMonitorIntervalSec
	}

	timeoutMs := request.TimeoutMs
	if timeoutMs == 0 {
		timeoutMs = defaultMonitorTimeoutMs
	}

	return s.monitors.Create(ctx, &models.Monitor{
		OrganizationID: organizationID,
		Name:           request.Name,
		URL:            request.URL,
		IntervalSec:    intervalSec,
		TimeoutMs:      timeoutMs,
	})
}

func (s *MonitorService) List(ctx context.Context, organizationID string, query dto.ListMonitorsQuery) ([]models.Monitor, error) {
	limit := query.Limit
	if limit == 0 {
		limit = defaultPageLimit
	}

	return s.monitors.ListByOrganization(ctx, organizationID, limit, query.Offset)
}

func (s *MonitorService) Delete(ctx context.Context, organizationID, monitorID string) error {
	return s.monitors.DeleteByIDInOrganization(ctx, organizationID, monitorID)
}

func (s *MonitorService) ListChecks(ctx context.Context, organizationID string, query dto.ListMonitorChecksQuery) ([]models.MonitorCheck, error) {
	limit := query.Limit
	if limit == 0 {
		limit = defaultChecksLimit
	}

	if query.MonitorID != "" {
		if _, err := s.monitors.FindByIDInOrganization(ctx, organizationID, query.MonitorID); err != nil {
			return nil, err
		}
	}

	return s.monitorChecks.ListByOrganization(ctx, organizationID, query.MonitorID, limit, query.Offset)
}

func (s *MonitorService) ListActiveForChecking(ctx context.Context) ([]models.Monitor, error) {
	return s.monitors.ListActive(ctx)
}

func (s *MonitorService) RecordCheckResult(ctx context.Context, result MonitorCheckResult) (*models.MonitorCheck, error) {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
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

	check, err := monitorChecks.Create(ctx, &models.MonitorCheck{
		MonitorID:      result.MonitorID,
		Status:         result.Status,
		StatusCode:     result.StatusCode,
		ResponseTimeMs: result.ResponseTimeMs,
		ErrorMessage:   result.ErrorMessage,
		CheckedAt:      result.CheckedAt,
	})
	if err != nil {
		return nil, err
	}

	if err := monitors.UpdateStatus(ctx, result.MonitorID, result.Status, result.StatusCode); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return check, nil
}
