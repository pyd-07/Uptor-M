package models

import "time"

type Monitor struct {
	ID 				string 		`db:"id"`
	OrganizationID 	string 		`db:"organization_id"`
	Name 			string 		`db:"name"`
	URL 			string 		`db:"url"`
	Status			string		`db:"status"`
	StatusCode		int			`db:"status_code"`
	IntervalSec 	int 		`db:"interval_sec"`
	TimeoutMs 		int 		`db:"timeout_ms"`
	CreatedAt 		time.Time 	`db:"created_at"`
	Active 			bool 		`db:"active"`
}

type MonitorCheck struct {
	ID 				string 		`db:"id"`
	MonitorID 		string		`db:"monitor_id"`
	StatusCode 		int 		`db:"status_code"`
	ResponseTimeMs 	int 		`db:"response_time_ms"`
	ErrorMessage 	string 		`db:"error_message"`
	CheckedAt 		time.Time 	`db:"checked_at"`
}