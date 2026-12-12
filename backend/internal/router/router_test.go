package router

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mmaglione1/geekit/backend/internal/domain"
	"github.com/mmaglione1/geekit/backend/internal/httpapi"
	"github.com/mmaglione1/geekit/backend/internal/service"
)

type stubPinger struct {
	err error
}

func (s stubPinger) Ping(context.Context) error {
	return s.err
}

type stubAuthUseCase struct{}

func (stubAuthUseCase) Register(_ context.Context, in service.RegisterInput) (service.AuthResult, error) {
	return service.AuthResult{
		User: domain.User{
			ID:        "u1",
			FirstName: in.FirstName,
			LastName:  in.LastName,
			Email:     in.Email,
			IsNewUser: true,
			Role:      domain.RoleUser,
		},
		AccessToken: "valid-token",
	}, nil
}

func (stubAuthUseCase) Login(context.Context, service.LoginInput) (service.AuthResult, error) {
	return service.AuthResult{}, nil
}

func (stubAuthUseCase) Me(_ context.Context, userID string) (domain.User, error) {
	return domain.User{ID: userID, Email: "ada@example.com", IsNewUser: true, Role: domain.RoleUser}, nil
}

type stubUserUseCase struct{}

func (stubUserUseCase) CompleteOnboarding(_ context.Context, userID, username string) (service.AuthResult, error) {
	return service.AuthResult{
		User: domain.User{
			ID:        userID,
			Username:  &username,
			IsNewUser: false,
			Role:      domain.RoleUser,
		},
		AccessToken: "updated-token",
	}, nil
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newTestRouter(pingErr error) http.Handler {
	return New(Dependencies{
		Logger:        testLogger(),
		Pinger:        stubPinger{err: pingErr},
		AllowedOrigin: "http://localhost:5173",
		Auth:          stubAuthUseCase{},
		Users:         stubUserUseCase{},
		ParseToken: func(token string) (httpapi.AuthInfo, error) {
			if token == "valid-token" {
				return httpapi.AuthInfo{UserID: "u1", Role: domain.RoleUser, IsNewUser: true}, nil
			}
			return httpapi.AuthInfo{}, errors.New("invalid token")
		},
	})
}

func TestHealthEndpoint(t *testing.T) {
	tests := []struct {
		name           string
		pingErr        error
		wantStatus     int
		wantBodyStatus string
		wantDB         string
	}{
		{
			name:           "healthy database returns 200",
			pingErr:        nil,
			wantStatus:     http.StatusOK,
			wantBodyStatus: "ok",
			wantDB:         "up",
		},
		{
			name:           "unreachable database returns 503",
			pingErr:        errors.New("connection refused"),
			wantStatus:     http.StatusServiceUnavailable,
			wantBodyStatus: "degraded",
			wantDB:         "down",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			handler := newTestRouter(tc.pingErr)
			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}

			var got struct {
				Status   string `json:"status"`
				Database string `json:"database"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}

			if got.Status != tc.wantBodyStatus || got.Database != tc.wantDB {
				t.Fatalf("got %+v, want status=%q database=%q", got, tc.wantBodyStatus, tc.wantDB)
			}
		})
	}
}

func TestCORSPreflight(t *testing.T) {
	handler := newTestRouter(nil)
	req := httptest.NewRequest(http.MethodOptions, "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("Allow-Origin = %q, want %q", got, "http://localhost:5173")
	}
}

func TestAuthRoutes(t *testing.T) {
	handler := newTestRouter(nil)

	// POST /auth/register
	body := bytes.NewBufferString(`{"firstName":"Ada","lastName":"Lovelace","email":"ada@example.com","password":"password123"}`)
	req := httptest.NewRequest(http.MethodPost, "/auth/register", body)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d", rec.Code, http.StatusCreated)
	}

	// GET /auth/me sin token -> 401
	meNoAuth := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	meNoAuthRec := httptest.NewRecorder()
	handler.ServeHTTP(meNoAuthRec, meNoAuth)
	if meNoAuthRec.Code != http.StatusUnauthorized {
		t.Fatalf("me without auth status = %d, want %d", meNoAuthRec.Code, http.StatusUnauthorized)
	}

	// GET /auth/me con token válido -> 200
	meAuth := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	meAuth.Header.Set("Authorization", "Bearer valid-token")
	meAuthRec := httptest.NewRecorder()
	handler.ServeHTTP(meAuthRec, meAuth)
	if meAuthRec.Code != http.StatusOK {
		t.Fatalf("me with auth status = %d, want %d", meAuthRec.Code, http.StatusOK)
	}

	// PATCH /users/me/onboarding con token válido -> 200
	onboardReq := httptest.NewRequest(http.MethodPatch, "/users/me/onboarding", bytes.NewBufferString(`{"username":"ada_music"}`))
	onboardReq.Header.Set("Authorization", "Bearer valid-token")
	onboardRec := httptest.NewRecorder()
	handler.ServeHTTP(onboardRec, onboardReq)
	if onboardRec.Code != http.StatusOK {
		t.Fatalf("onboarding status = %d, want %d", onboardRec.Code, http.StatusOK)
	}
}
