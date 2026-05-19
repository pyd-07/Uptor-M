package models

type SignUpRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type SignInRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type CreateOrganizationRequest struct {
	Name              string `json:"name" binding:"required"`
	OrganizationEmail string `json:"organization_email" binding:"required,email"`
}

type CreateMonitorRequest struct {
	OrganizationID string `json:"organization_id" binding:"required"`
	Name           string `json:"name" binding:"required"`
	URL            string `json:"url" binding:"required,url"`
	IntervalSec    int    `json:"interval_sec" binding:"required,min=300"`
	TimeoutMs      int    `json:"timeout_ms" binding:"required,min=1000"`
}

type DeleteUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type GetMonitorsRequest struct {
	OrganizationID string `form:"organization_id" binding:"required"`
	Limit          int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Offset         int    `form:"offset" binding:"omitempty,min=0"`
}

type DeleteMonitorRequest struct {
	MonitorId string `json:"monitor_id" binding:"required"`
}

type GetMonitorChecksRequest struct {
	MonitorId string `form:"monitor_id" binding:"required"`
}