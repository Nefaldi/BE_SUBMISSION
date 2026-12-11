package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"library-api/internal/dto"
	"library-api/internal/model"
	"library-api/internal/repository"
	"library-api/internal/service"
	jwtpkg "library-api/pkg/jwt"
)

type mockUserRepo struct {
	users  map[string]*model.User
	nextID uint
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users:  make(map[string]*model.User),
		nextID: 1,
	}
}

func (m *mockUserRepo) Create(_ context.Context, user *model.User) error {
	user.ID = m.nextID
	m.nextID++
	cp := *user
	m.users[user.Email] = &cp
	return nil
}

func (m *mockUserRepo) FindByEmail(_ context.Context, email string) (*model.User, error) {
	u, ok := m.users[email]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *mockUserRepo) FindByID(_ context.Context, id uint) (*model.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			cp := *u
			return &cp, nil
		}
	}
	return nil, repository.ErrNotFound
}

func TestAuthServiceRegisterLoginAndProfile(t *testing.T) {
	repo := newMockUserRepo()
	jwtMgr := jwtpkg.NewManager("test-secret", time.Hour)
	authSvc := service.NewAuthService(repo, jwtMgr)
	ctx := context.Background()

	regRes, err := authSvc.Register(ctx, dto.RegisterRequest{
		Name:     "Budi Santoso",
		Email:    "budi@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if regRes.Token == "" || regRes.User.ID == 0 {
		t.Fatalf("expected token and user ID, got: %+v", regRes)
	}

	// Duplicate email should fail
	if _, err := authSvc.Register(ctx, dto.RegisterRequest{
		Name:     "Budi Duplicate",
		Email:    "budi@example.com",
		Password: "password123",
	}); !errors.Is(err, service.ErrEmailAlreadyExists) {
		t.Fatalf("expected ErrEmailAlreadyExists, got: %v", err)
	}

	// Valid login
	loginRes, err := authSvc.Login(ctx, dto.LoginRequest{
		Email:    "budi@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if loginRes.Token == "" {
		t.Fatal("expected non-empty token on login")
	}

	// Wrong password
	if _, err := authSvc.Login(ctx, dto.LoginRequest{
		Email:    "budi@example.com",
		Password: "wrongpassword",
	}); !errors.Is(err, service.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got: %v", err)
	}

	// Get profile
	profile, err := authSvc.GetProfile(ctx, regRes.User.ID)
	if err != nil {
		t.Fatalf("GetProfile failed: %v", err)
	}
	if profile.Email != "budi@example.com" {
		t.Fatalf("expected budi@example.com, got %s", profile.Email)
	}
}
