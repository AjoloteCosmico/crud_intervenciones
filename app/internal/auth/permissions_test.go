package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireRoles(t *testing.T) {
	tests := []struct {
		name       string
		session    *Session
		allowed    []string
		wantStatus int
	}{
		{
			name:       "allows matching role",
			session:    &Session{UserID: 7, RoleKey: "edicion"},
			allowed:    []string{"edicion", "administrador"},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "rejects role not in allowlist",
			session:    &Session{UserID: 7, RoleKey: "consulta"},
			allowed:    []string{"edicion", "administrador"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "rejects missing session",
			session:    nil,
			allowed:    []string{"consulta"},
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})
			handler := RequireRoles(next, tt.allowed...)
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tt.session != nil {
				ctx := context.WithValue(req.Context(), sessionContextKey, *tt.session)
				req = req.WithContext(ctx)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}
