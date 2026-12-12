package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/mmaglione1/geekit/backend/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

// AuthUserRepository define las operaciones de persistencia que necesita AuthService.
type AuthUserRepository interface {
	Create(ctx context.Context, firstName, lastName, email, passwordHash string) (domain.User, error)
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	FindByID(ctx context.Context, id string) (domain.User, error)
}

// TokenIssuer abstrae la emisión de tokens de acceso.
type TokenIssuer interface {
	GenerateAccessToken(user domain.User) (string, error)
}

// RegisterInput agrupa los datos requeridos para registrar una cuenta nueva.
type RegisterInput struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
}

// LoginInput agrupa las credenciales de inicio de sesión.
type LoginInput struct {
	Email    string
	Password string
}

// AuthResult contiene el usuario autenticado junto con su Access Token.
type AuthResult struct {
	User        domain.User `json:"user"`
	AccessToken string      `json:"accessToken"`
}

// AuthService encapsula la lógica de negocio de registro, login y perfil actual.
type AuthService struct {
	users  AuthUserRepository
	tokens TokenIssuer
}

// NewAuthService construye un AuthService con sus dependencias inyectadas.
func NewAuthService(users AuthUserRepository, tokens TokenIssuer) *AuthService {
	return &AuthService{
		users:  users,
		tokens: tokens,
	}
}

// Register valida los datos, hashea la contraseña, crea el usuario y emite su JWT.
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (AuthResult, error) {
	firstName := strings.TrimSpace(in.FirstName)
	lastName := strings.TrimSpace(in.LastName)
	email := strings.TrimSpace(strings.ToLower(in.Email))

	if firstName == "" || lastName == "" {
		return AuthResult{}, fmt.Errorf("%w: first name and last name are required", domain.ErrInvalidInput)
	}
	if _, err := mail.ParseAddress(email); err != nil || email == "" {
		return AuthResult{}, fmt.Errorf("%w: invalid email address", domain.ErrInvalidInput)
	}
	if len(in.Password) < 8 {
		return AuthResult{}, fmt.Errorf("%w: password must be at least 8 characters", domain.ErrInvalidInput)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.users.Create(ctx, firstName, lastName, email, string(hash))
	if err != nil {
		return AuthResult{}, err
	}

	token, err := s.tokens.GenerateAccessToken(user)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:        user,
		AccessToken: token,
	}, nil
}

// Login verifica correo y contraseña y emite un nuevo Access Token.
func (s *AuthService) Login(ctx context.Context, in LoginInput) (AuthResult, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if email == "" || in.Password == "" {
		return AuthResult{}, fmt.Errorf("%w: email and password are required", domain.ErrInvalidInput)
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return AuthResult{}, domain.ErrInvalidCredentials
		}
		return AuthResult{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return AuthResult{}, domain.ErrInvalidCredentials
	}

	token, err := s.tokens.GenerateAccessToken(user)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:        user,
		AccessToken: token,
	}, nil
}

// Me devuelve los datos actualizados del usuario autenticado.
func (s *AuthService) Me(ctx context.Context, userID string) (domain.User, error) {
	return s.users.FindByID(ctx, userID)
}
