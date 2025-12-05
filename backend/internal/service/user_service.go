package service

import (
	"context"

	"github.com/apiwatdev/go-rbac-playground/backend/internal/domain"
	"github.com/apiwatdev/go-rbac-playground/backend/internal/repository"
)

type UserService struct {
	userRepository repository.UserRepository
}

func NewUserService(userRepository repository.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (s *UserService) FindByID(ctx context.Context, id uint) (*domain.User, error) {
	return s.userRepository.FindByID(ctx, id)
}

func (s *UserService) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return s.userRepository.FindByEmail(ctx, email)
}

func (s *UserService) Create(ctx context.Context, user *domain.User) error {
	return s.userRepository.Create(ctx, user)
}

func (s *UserService) Update(ctx context.Context, user *domain.User) error {
	return s.userRepository.Update(ctx, user)
}
