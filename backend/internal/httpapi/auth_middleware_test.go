package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mmaglione1/geekit/backend/internal/domain"
)

func TestAuthenticateAndOnboardingMiddleware(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	parseStub := func(token string) (AuthInfo, error) {
		switch token {
		case "new-user-token":
			return AuthInfo{UserID: "u1", Role: domain.RoleUser, IsNewUser: true}, nil
		case "ready-user-token":
			return AuthInfo{UserID: "u2", Role: domain.RoleUser, IsNewUser: false}, nil
		default:
			return AuthInfo{}, errors.New("invalid token")
		}
	}

	chain := Chain(okHandler, Authenticate(parseStub), RequireCompletedOnboarding())

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
	}{
		{name: "missing header returns 401", authHeader: "", wantStatus: http.StatusUnauthorized},
		{name: "invalid token returns 401", authHeader: "Bearer bad", wantStatus: http.StatusUnauthorized},
		{name: "new user blocked by onboarding returns 403", authHeader: "Bearer new-user-token", wantStatus: http.StatusForbidden},
		{name: "onboarded user allowed returns 200", authHeader: "Bearer ready-user-token", wantStatus: http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/reviews", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()
			chain.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}
