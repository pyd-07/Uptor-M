package models

import "time"

type Organization struct {
	ID        string    `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	Email     string    `db:"email" json:"email"`
	OwnerID   string    `db:"owner_id" json:"owner_id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type OrganizationRole string

const (
	OrganizationRoleOwner  OrganizationRole = "owner"
	OrganizationRoleAdmin  OrganizationRole = "admin"
	OrganizationRoleMember OrganizationRole = "member"
	OrganizationRoleViewer OrganizationRole = "viewer"
)

type OrganizationMember struct {
	UserID         string           `db:"user_id" json:"user_id"`
	OrganizationID string           `db:"organization_id" json:"organization_id"`
	Role           OrganizationRole `db:"role" json:"role"`
	JoinedAt       time.Time        `db:"joined_at" json:"joined_at"`
}
