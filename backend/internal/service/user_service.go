package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/mmaglione1/geekit/backend/internal/domain"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,24}$`)

// UserOnboardingRepository define la persistencia necesaria para completar el onboarding.
type UserOnboardingRepository interface {
	CompleteOnboarding(ctx context.Context, userID, username string) (domain.User, error)
}

// UserService gestiona operaciones sobre el perfil y estado del usuario.
type UserService struct {
	users  UserOnboardingRepository
	tokens TokenIssuer
}

// NewUserService construye un UserService con sus dependencias inyectadas.
func NewUserService(users UserOnboardingRepository, tokens TokenIssuer) *UserService {
	return &UserService{
		users:  users,
		tokens: tokens,
	}
}

// CompleteOnboarding valida el username, actualiza is_new_user = false y reemite el Access Token.
func (s *UserService) CompleteOnboarding(ctx context.Context, userID, rawUsername string) (AuthResult, error) {
	username := strings.TrimSpace(rawUsername)
	if !usernamePattern.MatchString(username) {
		return AuthResult{}, fmt.Errorf(
			"%w: username must be 3-24 characters using letters, numbers or underscores",
			domain.ErrInvalidInput,
		)
	}

	user, err := s.users.CompleteOnboarding(ctx, userID, username)
	if err != nil {
		return AuthResult{}, err
	}

	// Reemitimos el JWT para que el claim isNewUser=false quede actualizado de inmediato.
	token, err := s.tokens.GenerateAccessToken(user)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:        user,
		AccessToken: token,
	}, nil
}
