package services

import (
	"context"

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
	monitors      *repositories.MonitorRepository
	monitorChecks *repositories.MonitorCheckRepository
}

func NewMonitorService(monitors *repositories.MonitorRepository, monitorChecks *repositories.MonitorCheckRepository) *MonitorService {
	return &MonitorService{monitors: monitors, monitorChecks: monitorChecks}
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
