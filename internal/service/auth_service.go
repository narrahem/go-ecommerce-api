package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/narrahem/go-ecommerce-api/internal/domain"
	"github.com/narrahem/go-ecommerce-api/internal/repository"
	"github.com/narrahem/go-ecommerce-api/pkg/auth"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

type RegisterInput struct {
	Name     string
	Email    string
	Phone    string
	Password string
}

func (s *AuthService) Register(ctx context.Context, input RegisterInput) (*domain.User, error) {
	// Normalize email
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" || input.Password == "" || input.Name == "" {
		return nil, errors.New("name, email, and password are required")
	}

	// Check if email already exists
	existingUser, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New("email is already registered")
	}

	// Check if phone already exists (if provided)
	phone := strings.TrimSpace(input.Phone)
	if phone != "" {
		existingPhoneUser, err := s.userRepo.GetUserByPhone(ctx, phone)
		if err != nil {
			return nil, err
		}
		if existingPhoneUser != nil {
			return nil, errors.New("phone number is already registered")
		}
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &domain.User{
		Name:         strings.TrimSpace(input.Name),
		Email:        email,
		Phone:        strings.TrimSpace(input.Phone),
		PasswordHash: hashedPassword,
	}

	if err := s.userRepo.CreateUser(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
