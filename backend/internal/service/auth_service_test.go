package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mmaglione1/geekit/backend/internal/domain"
)

type memoryUserRepo struct {
	usersByID    map[string]domain.User
	usersByEmail map[string]domain.User
	usernames    map[string]bool
}

func newMemoryUserRepo() *memoryUserRepo {
	return &memoryUserRepo{
		usersByID:    make(map[string]domain.User),
		usersByEmail: make(map[string]domain.User),
		usernames:    make(map[string]bool),
	}
}

func (m *memoryUserRepo) Create(_ context.Context, firstName, lastName, email, passwordHash string) (domain.User, error) {
	if _, exists := m.usersByEmail[email]; exists {
		return domain.User{}, domain.ErrEmailAlreadyExists
	}
	u := domain.User{
		ID:           "user-1",
		FirstName:    firstName,
		LastName:     lastName,
		Email:        email,
		IsNewUser:    true,
		PasswordHash: passwordHash,
		Role:         domain.RoleUser,
	}
	m.usersByID[u.ID] = u
	m.usersByEmail[u.Email] = u
	return u, nil
}

func (m *memoryUserRepo) FindByEmail(_ context.Context, email string) (domain.User, error) {
	u, ok := m.usersByEmail[email]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

func (m *memoryUserRepo) FindByID(_ context.Context, id string) (domain.User, error) {
	u, ok := m.usersByID[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

func (m *memoryUserRepo) CompleteOnboarding(_ context.Context, userID, username string) (domain.User, error) {
	u, ok := m.usersByID[userID]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	if !u.IsNewUser {
		return domain.User{}, domain.ErrOnboardingAlreadyDone
	}
	if m.usernames[username] {
		return domain.User{}, domain.ErrUsernameAlreadyExists
	}
	m.usernames[username] = true
	u.Username = &username
	u.IsNewUser = false
	m.usersByID[userID] = u
	m.usersByEmail[u.Email] = u
	return u, nil
}

func TestAuthAndOnboardingFlow(t *testing.T) {
	repo := newMemoryUserRepo()
	jwtSvc := NewJWTService("test-secret", 15*time.Minute)
	authSvc := NewAuthService(repo, jwtSvc)
	userSvc := NewUserService(repo, jwtSvc)
	ctx := context.Background()

	// 1. Register válido
	regRes, err := authSvc.Register(ctx, RegisterInput{
		FirstName: "Ada",
		LastName:  "Lovelace",
		Email:     "ada@example.com",
		Password:  "supersecret123",
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if !regRes.User.IsNewUser || regRes.User.Username != nil {
		t.Fatalf("expected new user without username, got %+v", regRes.User)
	}

	claims, err := jwtSvc.ParseAccessToken(regRes.AccessToken)
	if err != nil {
		t.Fatalf("ParseAccessToken failed: %v", err)
	}
	if !claims.IsNewUser || claims.UserID != regRes.User.ID {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	// 2. Login con contraseña incorrecta
	if _, err := authSvc.Login(ctx, LoginInput{Email: "ada@example.com", Password: "wrong"}); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	// 3. Login válido
	loginRes, err := authSvc.Login(ctx, LoginInput{Email: "ada@example.com", Password: "supersecret123"})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if loginRes.AccessToken == "" {
		t.Fatal("expected non-empty access token")
	}

	// 4. Onboarding con username inválido
	if _, err := userSvc.CompleteOnboarding(ctx, regRes.User.ID, "a"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for short username, got %v", err)
	}

	// 5. Onboarding válido reemite JWT con IsNewUser=false
	onboardRes, err := userSvc.CompleteOnboarding(ctx, regRes.User.ID, "ada_music")
	if err != nil {
		t.Fatalf("CompleteOnboarding failed: %v", err)
	}
	if onboardRes.User.IsNewUser || onboardRes.User.Username == nil || *onboardRes.User.Username != "ada_music" {
		t.Fatalf("unexpected onboarded user: %+v", onboardRes.User)
	}

	updatedClaims, err := jwtSvc.ParseAccessToken(onboardRes.AccessToken)
	if err != nil {
		t.Fatalf("ParseAccessToken after onboarding failed: %v", err)
	}
	if updatedClaims.IsNewUser {
		t.Fatal("expected updated JWT to have IsNewUser=false")
	}
}
