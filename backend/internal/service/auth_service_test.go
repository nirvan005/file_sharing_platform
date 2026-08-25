package service

import (
	"context"
	"testing"

	"file_sharing_platform/internal/config"
	"file_sharing_platform/internal/models"
)

type mockUserRepo struct {
	users map[string]*models.User
}

func (m *mockUserRepo) CreateUser(ctx context.Context, email, passwordHash string) (*models.User, error) {
	if _, exists := m.users[email]; exists {
		return nil, models.ErrUserAlreadyExists
	}
	user := &models.User{
		ID:           "test-id",
		Email:        email,
		PasswordHash: passwordHash,
	}
	m.users[email] = user
	return user, nil
}

func (m *mockUserRepo) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user, exists := m.users[email]
	if !exists {
		return nil, models.ErrUserNotFound
	}
	return user, nil
}

func TestAuthService_RegisterAndLogin(t *testing.T) {
	repo := &mockUserRepo{users: make(map[string]*models.User)}
	cfg := &config.Config{JWTSecret: "secret"}
	svc := NewAuthService(repo, cfg)

	ctx := context.Background()
	email := "test@example.com"
	password := "password123"

	// Test Registration
	_, err := svc.RegisterUser(ctx, email, password)
	if err != nil {
		t.Fatalf("expected no error during registration, got %v", err)
	}

	// Test Duplicate Registration
	_, err = svc.RegisterUser(ctx, email, password)
	if err != models.ErrUserAlreadyExists {
		t.Fatalf("expected ErrUserAlreadyExists, got %v", err)
	}

	// Test Login
	token, err := svc.LoginUser(ctx, email, password)
	if err != nil {
		t.Fatalf("expected no error during login, got %v", err)
	}
	if token == "" {
		t.Fatalf("expected a valid JWT token")
	}

	// Test Invalid Login
	_, err = svc.LoginUser(ctx, email, "wrongpassword")
	if err != models.ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}
