package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mmaglione1/geekit/backend/internal/domain"
)

const userSelectColumns = `
	id, first_name, last_name, email, username, is_new_user,
	password_hash, role, bio, avatar_url, created_at, updated_at
`

// UserRepository persiste y consulta usuarios en PostgreSQL usando pgx.
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository construye un UserRepository conectado al pool de PostgreSQL.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// Create inserta un usuario nuevo (con username NULL e is_new_user = TRUE).
func (r *UserRepository) Create(ctx context.Context, firstName, lastName, email, passwordHash string) (domain.User, error) {
	query := `
		INSERT INTO users (first_name, last_name, email, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING ` + userSelectColumns

	user, err := scanUser(r.pool.QueryRow(ctx, query, firstName, lastName, email, passwordHash))
	if err != nil {
		return domain.User{}, mapPgError(err)
	}
	return user, nil
}

// FindByEmail busca un usuario por correo electrónico (insensible a mayúsculas gracias a citext).
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	query := `SELECT ` + userSelectColumns + ` FROM users WHERE email = $1`
	user, err := scanUser(r.pool.QueryRow(ctx, query, email))
	if err != nil {
		return domain.User{}, mapPgError(err)
	}
	return user, nil
}

// FindByID busca un usuario por su UUID.
func (r *UserRepository) FindByID(ctx context.Context, id string) (domain.User, error) {
	query := `SELECT ` + userSelectColumns + ` FROM users WHERE id = $1`
	user, err := scanUser(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		return domain.User{}, mapPgError(err)
	}
	return user, nil
}

// CompleteOnboarding asigna el username y marca is_new_user = FALSE de forma atómica.
func (r *UserRepository) CompleteOnboarding(ctx context.Context, userID, username string) (domain.User, error) {
	query := `
		UPDATE users
		SET username = $2,
			is_new_user = FALSE,
			updated_at = NOW()
		WHERE id = $1 AND is_new_user = TRUE
		RETURNING ` + userSelectColumns

	user, err := scanUser(r.pool.QueryRow(ctx, query, userID, username))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Distinguimos si el usuario no existe o si ya completó el onboarding.
			existing, findErr := r.FindByID(ctx, userID)
			if findErr != nil {
				return domain.User{}, findErr
			}
			if !existing.IsNewUser {
				return domain.User{}, domain.ErrOnboardingAlreadyDone
			}
		}
		return domain.User{}, mapPgError(err)
	}

	return user, nil
}

func scanUser(row pgx.Row) (domain.User, error) {
	var u domain.User
	var role string
	err := row.Scan(
		&u.ID,
		&u.FirstName,
		&u.LastName,
		&u.Email,
		&u.Username,
		&u.IsNewUser,
		&u.PasswordHash,
		&role,
		&u.Bio,
		&u.AvatarURL,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, err
	}
	u.Role = domain.Role(role)
	return u, nil
}

func mapPgError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch {
		case strings.Contains(pgErr.ConstraintName, "email"):
			return domain.ErrEmailAlreadyExists
		case strings.Contains(pgErr.ConstraintName, "username"):
			return domain.ErrUsernameAlreadyExists
		}
	}

	return fmt.Errorf("database error: %w", err)
}
