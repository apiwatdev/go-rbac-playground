package service

import (
	"context"
	"errors"
	"time"

	"github.com/apiwatdev/go-rbac-playground/backend/internal/auth"
	"github.com/apiwatdev/go-rbac-playground/backend/internal/domain"
	"github.com/apiwatdev/go-rbac-playground/backend/internal/rbac"
	"github.com/apiwatdev/go-rbac-playground/backend/internal/repository"
)

var (
	ErrInvalidCredential = errors.New("invalid credential")
	ErrUserAlreadyExists = errors.New("user already exists")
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

func (s *UserService) RegisterWithEmail(ctx context.Context, email, password, name string) (*domain.User, error) {

	exitUser, err := s.userRepository.FindByEmail(ctx, email)

	if err != nil {
		return nil, err
	}

	if exitUser != nil {
		return nil, ErrUserAlreadyExists
	}

	hashedPassword, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:               email,
		PasswordHash:        hashedPassword,
		Name:                name,
		Role:                string(rbac.RoleMember),
		LastLoginAt:         nil,
		RefreshTokenVersion: 1,
	}

	if err := s.userRepository.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) AuthenticateWithEmail(ctx context.Context, email, password string) (*domain.User, error) {
	user, err := s.userRepository.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrInvalidCredential
	}

	if err := auth.CheckPasswordHash(password, user.PasswordHash); err != nil {
		return nil, ErrInvalidCredential
	}

	now := time.Now()
	user.LastLoginAt = &now
	_ = s.userRepository.Update(ctx, user)

	return user, nil
}
