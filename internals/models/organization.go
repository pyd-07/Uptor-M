package models

import "time"

type Organization struct {
	ID        string      `db:"id"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	OwnerID   string    `db:"owner_id"`
	CreatedAt time.Time `db:"created_at"`
}
