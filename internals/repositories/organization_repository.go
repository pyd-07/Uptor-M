package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyd-07/Uptor/internals/models"
)

func GetOrganizationById(ctx context.Context, db *pgxpool.Pool, organizationId string) (*models.Organization, error) {
	query := `
		SELECT id, owner_id, created_at
		FROM organizations
		WHERE id = $1
	`

	var organization models.Organization
	err := db.QueryRow(ctx, query, organizationId).Scan(&organization.ID, &organization.OwnerID, &organization.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &organization, nil
}

func CreateOrganization(ctx context.Context, db *pgxpool.Pool, organization *models.Organization) error {
	query := `
		INSERT INTO organizations 
		(name, email, owner_id) 
		VALUES ($1, $2, $3) 
		ON CONFLICT ON CONSTRAINT unique_org_name_email DO NOTHING
		RETURNING id, created_at
	`

	err := db.QueryRow(ctx, query, organization.Name, organization.Email, organization.OwnerID).Scan(&organization.ID, &organization.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return errors.New("ORG_EXISTS")
		}
		return err
	}
	return nil
}

func DeleteOrganization(ctx context.Context, db *pgxpool.Pool, organizationId string) error {

	org, err := GetOrganizationById(ctx, db, organizationId)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("ORG_NOT_FOUND")
		}
		return err
	}

	query := `
		DELETE FROM organizations
		WHERE id = $1
	`
	_, err = db.Exec(ctx, query, org.ID)
	return err
}
