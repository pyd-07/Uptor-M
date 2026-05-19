package services

import (
	"context"

	"github.com/pyd-07/Uptor/internals/repositories"
)

type UserService struct {
	users *repositories.UserRepository
}

func NewUserService(users *repositories.UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) DeleteCurrentUser(ctx context.Context, userID string) error {
	return s.users.DeleteByID(ctx, userID)
}
