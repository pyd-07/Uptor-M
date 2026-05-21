package models

import "time"

type MonitorAlert struct {
	ID             string    `db:"id" json:"id"`
	OrganizationID string    `db:"organization_id" json:"organization_id"`
	MonitorID      string    `db:"monitor_id" json:"monitor_id"`
	Type           string    `db:"type" json:"type"`
	Message        string    `db:"message" json:"message"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
}

type EmailAlert struct {
	ID             string     `db:"id" json:"id"`
	AlertID        string     `db:"alert_id" json:"alert_id"`
	RecipientEmail string     `db:"recipient_email" json:"recipient_email"`
	Status         string     `db:"status" json:"status"`
	Attempts       int        `db:"attempts" json:"attempts"`
	LastError      *string    `db:"last_error" json:"last_error,omitempty"`
	SentAt         *time.Time `db:"sent_at" json:"sent_at,omitempty"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
}

type EmailAlertDelivery struct {
	EmailAlert
	AlertType      string `db:"alert_type" json:"alert_type"`
	AlertMessage   string `db:"alert_message" json:"alert_message"`
	OrganizationID string `db:"organization_id" json:"organization_id"`
	MonitorID      string `db:"monitor_id" json:"monitor_id"`
	MonitorName    string `db:"monitor_name" json:"monitor_name"`
	MonitorURL     string `db:"monitor_url" json:"monitor_url"`
}
