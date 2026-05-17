package models


type User struct {
	Name           string    `db:"name" json:"name"`
	Email          string    `db:"email" json:"email"`
	Password       string    `db:"password" json:"-"`
	OrganizationId uint      `db:"organization_id" json:"organization_id"`
}