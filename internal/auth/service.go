package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/chumaachike/cinema-booking-system/internal/user"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) (bool, error)
}

type TokenGenerator interface {
	GenerateAccessToken(userID string) (string, time.Time, error)
}

type AuthService struct {
	userRepo       user.UserRepository
	hasher         PasswordHasher
	tokenGenerator TokenGenerator
}

func NewAuthService(userRepo user.UserRepository, hasher PasswordHasher, tokenGenerator TokenGenerator) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		hasher:         hasher,
		tokenGenerator: tokenGenerator,
	}
}

func (s *AuthService) Register(ctx context.Context, in RegisterRequest) (*user.User, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := &user.User{
		FirstName:    in.FirstName,
		LastName:     in.LastName,
		Email:        email,
		PasswordHash: hash,
		PhoneNumber:  in.PhoneNumber,
		Role:         user.RoleCustomer,
		IsActive:     true,
	}

	if err := s.userRepo.Create(ctx, u); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

func (s *AuthService) Login(ctx context.Context, in LoginRequest) (*LoginResponse, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))

	u, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, user.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("get user by email: %w", err)
	}

	ok, err := s.hasher.Compare(u.PasswordHash, in.Password)
	if err != nil {
		return nil, fmt.Errorf("compare password: %w", err)
	}
	if !ok {
		return nil, user.ErrInvalidCredentials
	}

	if !u.IsActive {
		return nil, user.ErrInActiveUser
	}

	token, expiresAt, err := s.tokenGenerator.GenerateAccessToken(u.ID.String())

	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	return &LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(time.Until(expiresAt).Seconds()),
	}, nil
}
