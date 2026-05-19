package services

import (
	"context"
	"errors"

	"github.com/pyd-07/Uptor/internals/dto"
	"github.com/pyd-07/Uptor/internals/models"
	"github.com/pyd-07/Uptor/internals/repositories"
	"github.com/pyd-07/Uptor/internals/utils"
)

type AuthService struct {
	users *repositories.UserRepository
}

func NewAuthService(users *repositories.UserRepository) *AuthService {
	return &AuthService{users: users}
}

func (s *AuthService) SignUp(ctx context.Context, request dto.SignUpRequest) (*dto.AuthResponse, error) {
	passwordHash, err := utils.HashPassword(request.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.users.Create(ctx, &models.User{
		Name:         request.Name,
		Email:        request.Email,
		PasswordHash: passwordHash,
	})
	if err != nil {
		return nil, err
	}

	token, err := utils.GenerateJWT(user.ID)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{Token: token, User: *user}, nil
}

func (s *AuthService) SignIn(ctx context.Context, request dto.SignInRequest) (*dto.AuthResponse, error) {
	user, err := s.users.FindByEmail(ctx, request.Email)
	if err != nil {
		if errors.Is(err, utils.ErrNotFound) {
			return nil, utils.ErrInvalidCredentials
		}
		return nil, err
	}

	if !utils.ComparePasswordHash(user.PasswordHash, request.Password) {
		return nil, utils.ErrInvalidCredentials
	}

	token, err := utils.GenerateJWT(user.ID)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{Token: token, User: *user}, nil
}
