package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mmaglione1/geekit/backend/internal/domain"
)

// AccessClaims representa los claims firmados dentro del JWT de acceso.
type AccessClaims struct {
	UserID    string      `json:"uid"`
	Role      domain.Role `json:"role"`
	IsNewUser bool        `json:"isNewUser"`
	jwt.RegisteredClaims
}

// JWTService genera y valida JSON Web Tokens firmados con HMAC-SHA256.
type JWTService struct {
	secret    []byte
	accessTTL time.Duration
}

// NewJWTService construye un JWTService con el secreto y tiempo de vida configurados.
func NewJWTService(secret string, accessTTL time.Duration) *JWTService {
	return &JWTService{
		secret:    []byte(secret),
		accessTTL: accessTTL,
	}
}

// GenerateAccessToken firma un nuevo Access Token para el usuario indicado.
func (s *JWTService) GenerateAccessToken(user domain.User) (string, error) {
	now := time.Now()
	claims := AccessClaims{
		UserID:    user.ID,
		Role:      user.Role,
		IsNewUser: user.IsNewUser,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

// ParseAccessToken valida la firma y expiración del JWT y devuelve sus claims.
func (s *JWTService) ParseAccessToken(tokenString string) (AccessClaims, error) {
	var claims AccessClaims

	token, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return AccessClaims{}, fmt.Errorf("parse access token: %w", err)
	}
	if !token.Valid || claims.UserID == "" {
		return AccessClaims{}, errors.New("invalid access token")
	}

	return claims, nil
}
