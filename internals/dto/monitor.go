package dto

type CreateMonitorRequest struct {
	Name        string `json:"name" binding:"required"`
	URL         string `json:"url" binding:"required,url"`
	IntervalSec int    `json:"interval_sec" binding:"omitempty,min=30"`
	TimeoutMs   int    `json:"timeout_ms" binding:"omitempty,min=100"`
}

type ListMonitorsQuery struct {
	Limit  int `form:"limit" binding:"omitempty,min=1,max=100"`
	Offset int `form:"offset" binding:"omitempty,min=0"`
}

type ListMonitorChecksQuery struct {
	MonitorID string `form:"monitor_id" binding:"omitempty,uuid"`
	Limit     int    `form:"limit" binding:"omitempty,min=1,max=500"`
	Offset    int    `form:"offset" binding:"omitempty,min=0"`
}
