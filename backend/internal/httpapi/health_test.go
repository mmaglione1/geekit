package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

type stubPinger struct {
	err error
}

func (s stubPinger) Ping(context.Context) error {
	return s.err
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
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
			router := NewRouter(testLogger(), stubPinger{err: tc.pingErr}, "http://localhost:5173")
			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}

			var got healthResponse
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
	router := NewRouter(testLogger(), stubPinger{}, "http://localhost:5173")
	req := httptest.NewRequest(http.MethodOptions, "/health", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("Allow-Origin = %q, want %q", got, "http://localhost:5173")
	}
}
