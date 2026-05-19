package repositories

import (
	"context"

	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/utils"
)

type OrganizationRepository struct {
	db DBTX
}

func NewOrganizationRepository(db DBTX) *OrganizationRepository {
	return &OrganizationRepository{db: db}
}

func (r *OrganizationRepository) Create(ctx context.Context, organization *models.Organization) (*models.Organization, error) {
	query := `
		INSERT INTO organizations (name, email, owner_id)
		VALUES ($1, $2, $3)
		RETURNING id, name, email, owner_id, created_at
	`

	var created models.Organization
	err := r.db.QueryRow(ctx, query, organization.Name, organization.Email, organization.OwnerID).Scan(
		&created.ID,
		&created.Name,
		&created.Email,
		&created.OwnerID,
		&created.CreatedAt,
	)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	return &created, nil
}

func (r *OrganizationRepository) FindByID(ctx context.Context, organizationID string) (*models.Organization, error) {
	query := `
		SELECT id, name, email, owner_id, created_at
		FROM organizations
		WHERE id = $1
	`

	var organization models.Organization
	err := r.db.QueryRow(ctx, query, organizationID).Scan(
		&organization.ID,
		&organization.Name,
		&organization.Email,
		&organization.OwnerID,
		&organization.CreatedAt,
	)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	return &organization, nil
}

func (r *OrganizationRepository) DeleteByID(ctx context.Context, organizationID string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM organizations WHERE id = $1`, organizationID)
	if err != nil {
		return mapRepositoryError(err)
	}
	if tag.RowsAffected() == 0 {
		return utils.ErrNotFound
	}
	return nil
}

func (r *OrganizationRepository) AddMember(ctx context.Context, member *models.OrganizationMember) (*models.OrganizationMember, error) {
	query := `
		INSERT INTO organization_members (user_id, organization_id, role)
		VALUES ($1, $2, $3)
		RETURNING user_id, organization_id, role, joined_at
	`

	var created models.OrganizationMember
	err := r.db.QueryRow(ctx, query, member.UserID, member.OrganizationID, member.Role).Scan(
		&created.UserID,
		&created.OrganizationID,
		&created.Role,
		&created.JoinedAt,
	)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	return &created, nil
}

func (r *OrganizationRepository) GetMember(ctx context.Context, organizationID, userID string) (*models.OrganizationMember, error) {
	query := `
		SELECT user_id, organization_id, role, joined_at
		FROM organization_members
		WHERE organization_id = $1 AND user_id = $2
	`

	var member models.OrganizationMember
	err := r.db.QueryRow(ctx, query, organizationID, userID).Scan(
		&member.UserID,
		&member.OrganizationID,
		&member.Role,
		&member.JoinedAt,
	)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	return &member, nil
}

func (r *OrganizationRepository) ListByUser(ctx context.Context, userID string) ([]models.Organization, error) {
	query := `
		SELECT o.id, o.name, o.email, o.owner_id, o.created_at
		FROM organizations o
		INNER JOIN organization_members om ON om.organization_id = o.id
		WHERE om.user_id = $1
		ORDER BY o.created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, mapRepositoryError(err)
	}
	defer rows.Close()

	var organizations []models.Organization
	for rows.Next() {
		var organization models.Organization
		if err := rows.Scan(
			&organization.ID,
			&organization.Name,
			&organization.Email,
			&organization.OwnerID,
			&organization.CreatedAt,
		); err != nil {
			return nil, mapRepositoryError(err)
		}
		organizations = append(organizations, organization)
	}
	if err := rows.Err(); err != nil {
		return nil, mapRepositoryError(err)
	}

	return organizations, nil
}
