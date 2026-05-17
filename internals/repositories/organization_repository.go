package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyd-07/Uptor/internals/models"
)

func GetOrganizationByName(ctx context.Context, db *pgxpool.Pool, name string) (*models.Organization , error) {
	query := `
		SELECT id FROM organizations WHERE name = $1
	`
	var organization models.Organization
	err := db.QueryRow(ctx, query, name).Scan(&organization.ID, &organization.Name)
	return &organization, err
}