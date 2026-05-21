package services

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/pyd-07/Uptor/internals/logging"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/repositories"
)

const defaultEmailMaxAttempts = 3

type EmailMessage struct {
	To      string
	Subject string
	Text    string
}

type EmailSender interface {
	Send(ctx context.Context, message EmailMessage) error
}

type EmailService struct {
	emailAlerts *repositories.EmailAlertRepository
	sender      EmailSender
	logger      *slog.Logger
	maxAttempts int
}

func NewEmailService(emailAlerts *repositories.EmailAlertRepository, sender EmailSender, logger *slog.Logger) *EmailService {
	if logger == nil {
		logger = slog.Default()
	}

	return &EmailService{
		emailAlerts: emailAlerts,
		sender:      sender,
		logger:      logger,
		maxAttempts: defaultEmailMaxAttempts,
	}
}

func (s *EmailService) ListPending(ctx context.Context, limit int) ([]models.EmailAlertDelivery, error) {
	return s.emailAlerts.ListPendingForDelivery(ctx, limit, s.maxAttempts)
}

func (s *EmailService) ProcessEmailAlert(ctx context.Context, alert models.EmailAlertDelivery) error {
	ctx = logging.WithOrganizationID(ctx, alert.OrganizationID)
	ctx = logging.WithMonitorID(ctx, alert.MonitorID)

	message := EmailMessage{
		To:      alert.RecipientEmail,
		Subject: emailAlertSubject(alert),
		Text:    emailAlertBody(alert),
	}

	if err := s.sender.Send(ctx, message); err != nil {
		updated, updateErr := s.emailAlerts.RecordFailure(ctx, alert.ID, truncateError(err.Error()), s.maxAttempts)
		if updateErr != nil {
			s.logger.Error("record email alert failure failed", "email_alert_id", alert.ID, "error", updateErr)
			return updateErr
		}

		fields := []any{
			"email_alert_id", alert.ID,
			"recipient_email", alert.RecipientEmail,
			"attempts", updated.Attempts,
			"status", updated.Status,
			"error", err,
		}
		if updated.Status == EmailAlertStatusFailed {
			s.logger.Error("email alert failed permanently", fields...)
		} else {
			s.logger.Warn("email alert send failed; will retry", fields...)
		}
		return err
	}

	if err := s.emailAlerts.MarkSent(ctx, alert.ID); err != nil {
		s.logger.Error("mark email alert sent failed", "email_alert_id", alert.ID, "error", err)
		return err
	}

	s.logger.Info("email alert sent", "email_alert_id", alert.ID, "recipient_email", alert.RecipientEmail)
	return nil
}

func emailAlertSubject(alert models.EmailAlertDelivery) string {
	switch alert.AlertType {
	case MonitorAlertTypeRecovery:
		return fmt.Sprintf("[Uptor] Recovery: %s", alert.MonitorName)
	default:
		return fmt.Sprintf("[Uptor] Down: %s", alert.MonitorName)
	}
}

func emailAlertBody(alert models.EmailAlertDelivery) string {
	return fmt.Sprintf("%s\n\nMonitor: %s\nURL: %s\nAlert ID: %s", alert.AlertMessage, alert.MonitorName, alert.MonitorURL, alert.AlertID)
}

func truncateError(message string) string {
	const maxLength = 1000
	if len(message) <= maxLength {
		return message
	}
	return message[:maxLength]
}
