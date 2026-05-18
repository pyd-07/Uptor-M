package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyd-07/Uptor/internals/models"
)

func GetOrganization(ctx context.Context, db *pgxpool.Pool, name string, email string) (*models.Organization, error) {
	query := `
		SELECT id, owner_id, created_at
		FROM organizations
		WHERE name = $1 AND email = $2
	`

	var organization models.Organization
	err := db.QueryRow(ctx, query, name, email).Scan(&organization.ID, &organization.OwnerID, &organization.CreatedAt)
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
		RETURNING id, created_at
	`

	_, err := GetOrganization(ctx, db, organization.Name, organization.Email)
	if err == nil {
		return errors.New("ORG_EXISTS")
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	err = db.QueryRow(ctx, query, organization.Name, organization.Email, organization.OwnerID).Scan(&organization.ID, &organization.CreatedAt)
	return err
}

func DeleteOrganization(ctx context.Context, db *pgxpool.Pool, organization *models.DeleteOrganizationRequest) error {
	
	org, err := GetOrganization(ctx, db, organization.Name, organization.Email)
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