package services

import (
	"context"
	"fmt"

	"github.com/pyd-07/Uptor/internals/logging"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/repositories"
)

const (
	MonitorStatusUp      = "up"
	MonitorStatusDown    = "down"
	MonitorStatusUnknown = "unknown"

	MonitorAlertTypeDown     = "down"
	MonitorAlertTypeRecovery = "recovery"

	EmailAlertStatusPending = "pending"
	EmailAlertStatusSent    = "sent"
	EmailAlertStatusFailed  = "failed"
)

type AlertService struct {
	monitorAlerts *repositories.MonitorAlertRepository
	emailAlerts   *repositories.EmailAlertRepository
	organizations *repositories.OrganizationRepository
}

func NewAlertService(
	monitorAlerts *repositories.MonitorAlertRepository,
	emailAlerts *repositories.EmailAlertRepository,
	organizations *repositories.OrganizationRepository,
) *AlertService {
	return &AlertService{
		monitorAlerts: monitorAlerts,
		emailAlerts:   emailAlerts,
		organizations: organizations,
	}
}

func (s *AlertService) CreateAndQueueEmail(ctx context.Context, monitor *models.Monitor, alertType string) (*models.MonitorAlert, error) {
	ctx = logging.WithOrganizationID(ctx, monitor.OrganizationID)
	ctx = logging.WithMonitorID(ctx, monitor.ID)

	message := monitorAlertMessage(monitor, alertType)
	alert, err := s.monitorAlerts.Create(ctx, &models.MonitorAlert{
		OrganizationID: monitor.OrganizationID,
		MonitorID:      monitor.ID,
		Type:           alertType,
		Message:        message,
	})
	if err != nil {
		logging.FromContext(ctx).Error("create monitor alert failed", "type", alertType, "error", err)
		return nil, err
	}

	organization, err := s.organizations.FindByID(ctx, monitor.OrganizationID)
	if err != nil {
		logging.FromContext(ctx).Error("load organization for alert recipient failed", "error", err)
		return nil, err
	}

	if _, err := s.emailAlerts.Create(ctx, &models.EmailAlert{
		AlertID:        alert.ID,
		RecipientEmail: organization.Email,
		Status:         EmailAlertStatusPending,
	}); err != nil {
		logging.FromContext(ctx).Error("queue email alert failed", "alert_id", alert.ID, "error", err)
		return nil, err
	}

	logging.FromContext(ctx).Info("monitor alert queued", "alert_id", alert.ID, "type", alert.Type, "recipient_email", organization.Email)
	return alert, nil
}

func MonitorAlertTypeForTransition(previousStatus, nextStatus string) string {
	switch {
	case nextStatus == MonitorStatusDown && previousStatus != MonitorStatusDown:
		return MonitorAlertTypeDown
	case nextStatus == MonitorStatusUp && previousStatus == MonitorStatusDown:
		return MonitorAlertTypeRecovery
	default:
		return ""
	}
}

func monitorAlertMessage(monitor *models.Monitor, alertType string) string {
	switch alertType {
	case MonitorAlertTypeRecovery:
		return fmt.Sprintf("Monitor %q has recovered. %s is responding successfully again.", monitor.Name, monitor.URL)
	default:
		return fmt.Sprintf("Monitor %q is down. %s failed its latest uptime check.", monitor.Name, monitor.URL)
	}
}
