package models

import "time"

type Organization struct {
	ID        uint      `db:"id"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	OwnerID   uint      `db:"owner_id"`
	CreatedAt time.Time `db:"created_at"`
}
