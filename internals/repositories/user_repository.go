package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyd-07/Uptor/internals/models"
)

func CreateUser(ctx context.Context, db *pgxpool.Pool, user *models.User) error {
	query := `
		INSERT INTO users (name, email, password, organization_id)
		VALUES ($1, $2, $3, $4)
	`
	_, err := db.Exec(ctx, query, user.Name, user.Email, user.Password, user.OrganizationId)
	return err
}
