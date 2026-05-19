package services

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pyd-07/Uptor/internals/dto"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/repositories"
	"github.com/pyd-07/Uptor/internals/utils"
)

type OrganizationService struct {
	db            *pgxpool.Pool
	organizations *repositories.OrganizationRepository
	users         *repositories.UserRepository
}

func NewOrganizationService(db *pgxpool.Pool, organizations *repositories.OrganizationRepository, users *repositories.UserRepository) *OrganizationService {
	return &OrganizationService{db: db, organizations: organizations, users: users}
}

func (s *OrganizationService) Create(ctx context.Context, userID string, request dto.CreateOrganizationRequest) (*models.Organization, error) {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	organizations := repositories.NewOrganizationRepository(tx)
	organization, err := organizations.Create(ctx, &models.Organization{
		Name:    request.Name,
		Email:   request.Email,
		OwnerID: userID,
	})
	if err != nil {
		return nil, err
	}

	_, err = organizations.AddMember(ctx, &models.OrganizationMember{
		UserID:         userID,
		OrganizationID: organization.ID,
		Role:           models.OrganizationRoleOwner,
	})
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return organization, nil
}

func (s *OrganizationService) ListForUser(ctx context.Context, userID string) ([]models.Organization, error) {
	return s.organizations.ListByUser(ctx, userID)
}

func (s *OrganizationService) Delete(ctx context.Context, userID, organizationID string) error {
	organization, err := s.organizations.FindByID(ctx, organizationID)
	if err != nil {
		return err
	}
	if organization.OwnerID != userID {
		return utils.ErrForbidden
	}

	return s.organizations.DeleteByID(ctx, organizationID)
}

func (s *OrganizationService) AddMember(ctx context.Context, actorUserID, organizationID string, request dto.AddOrganizationMemberRequest) (*models.OrganizationMember, error) {
	actor, err := s.GetMembership(ctx, organizationID, actorUserID)
	if err != nil {
		return nil, err
	}
	if actor.Role != models.OrganizationRoleOwner && actor.Role != models.OrganizationRoleAdmin {
		return nil, utils.ErrForbidden
	}

	if _, err := s.users.FindByID(ctx, request.UserID); err != nil {
		return nil, err
	}

	role := models.OrganizationRole(request.Role)
	if role == models.OrganizationRoleOwner {
		return nil, utils.ErrForbidden
	}

	return s.organizations.AddMember(ctx, &models.OrganizationMember{
		UserID:         request.UserID,
		OrganizationID: organizationID,
		Role:           role,
	})
}

func (s *OrganizationService) GetMembership(ctx context.Context, organizationID, userID string) (*models.OrganizationMember, error) {
	member, err := s.organizations.GetMember(ctx, organizationID, userID)
	if err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			return nil, utils.ErrForbidden
		}
		return nil, err
	}
	return member, nil
}
