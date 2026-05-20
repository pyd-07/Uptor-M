package models

import "time"

type Monitor struct {
	ID             string    `db:"id" json:"id"`
	OrganizationID string    `db:"organization_id" json:"organization_id"`
	Name           string    `db:"name" json:"name"`
	URL            string    `db:"url" json:"url"`
	Status         string    `db:"status" json:"status"`
	StatusCode     int       `db:"status_code" json:"status_code"`
	IntervalSec    int       `db:"interval_sec" json:"interval_sec"`
	TimeoutMs      int       `db:"timeout_ms" json:"timeout_ms"`
	Active         bool      `db:"active" json:"active"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
}

type MonitorCheck struct {
	ID             string    `db:"id" json:"id"`
	MonitorID      string    `db:"monitor_id" json:"monitor_id"`
	Status         string    `db:"status" json:"status"`
	StatusCode     int       `db:"status_code" json:"status_code"`
	ResponseTimeMs int       `db:"response_time_ms" json:"response_time_ms"`
	ErrorMessage   *string   `db:"error_message" json:"error_message,omitempty"`
	CheckedAt      time.Time `db:"checked_at" json:"checked_at"`
}
