package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	sessionCookieName = "intervenciones_session"
	csrfCookieName    = "intervenciones_csrf"
	sessionLifetime   = 8 * time.Hour
)

type contextKey string

const sessionContextKey contextKey = "authenticated-session"

type Session struct {
	UserID   int64  `json:"id_usuario"`
	Name     string `json:"nombre"`
	Email    string `json:"email"`
	RoleKey  string `json:"rol"`
	RoleName string `json:"nombre_rol"`
	CSRFHash []byte `json:"-"`
}

type Service struct {
	db     *sql.DB
	secure bool
}

func New(db *sql.DB, secureCookies bool) *Service {
	return &Service{db: db, secure: secureCookies}
}

func (s *Service) RegisterPublic(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/auth/login", s.login)
	mux.HandleFunc("/api/v1/auth/me", s.me)
	mux.HandleFunc("/api/v1/auth/logout", s.logout)
}

func (s *Service) RequireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookieName)
		if err != nil || cookie.Value == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": map[string]string{"code": "unauthenticated", "message": "Se requiere una sesión activa"}})
			return
		}
		tokenHash := sha256.Sum256([]byte(cookie.Value))
		var session Session
		err = s.db.QueryRowContext(r.Context(), `
SELECT u.id_usuario, u.nombre, u.email, ro.clave, ro.nombre, se.csrf_token_hash
FROM auth_session se
JOIN usuario u ON u.id_usuario = se.id_usuario
JOIN rol ro ON ro.id_rol = u.id_rol
WHERE se.token_hash = $1
  AND se.revoked_at IS NULL
  AND se.expires_at > NOW()
  AND u.activo = TRUE
  AND ro.activo = TRUE`, tokenHash[:]).Scan(
			&session.UserID, &session.Name, &session.Email, &session.RoleKey, &session.RoleName, &session.CSRFHash,
		)
		if errors.Is(err, sql.ErrNoRows) {
			clearAuthCookies(w, s.secure)
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": map[string]string{"code": "session_expired", "message": "La sesión no es válida o ha expirado"}})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": map[string]string{"code": "authentication_unavailable", "message": "No fue posible validar la sesión"}})
			return
		}
		if isUnsafeMethod(r.Method) {
			if !sameOrigin(r) {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": map[string]string{"code": "origin_rejected", "message": "Origen no permitido"}})
				return
			}
			csrfCookie, cookieErr := r.Cookie(csrfCookieName)
			header := r.Header.Get("X-CSRF-Token")
			if cookieErr != nil || header == "" || subtle.ConstantTimeCompare([]byte(header), []byte(csrfCookie.Value)) != 1 {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": map[string]string{"code": "csrf_invalid", "message": "Token CSRF inválido"}})
				return
			}
			csrfHash := sha256.Sum256([]byte(header))
			if subtle.ConstantTimeCompare(csrfHash[:], session.CSRFHash) != 1 {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": map[string]string{"code": "csrf_invalid", "message": "Token CSRF inválido"}})
				return
			}
		}
		ctx := context.WithValue(r.Context(), sessionContextKey, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func CurrentSession(r *http.Request) (Session, bool) {
	session, ok := r.Context().Value(sessionContextKey).(Session)
	return session, ok
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, errorBody("method_not_allowed", "Método no permitido"))
		return
	}
	if !sameOrigin(r) {
		writeJSON(w, http.StatusForbidden, errorBody("origin_rejected", "Origen no permitido"))
		return
	}
	ip := clientIP(r)
	// The rate limit is persisted in PostgreSQL so restarts and multiple app
	// processes cannot reset or bypass the failed-login window.
	inputEmail := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("unused")))
	_ = inputEmail

	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	defer r.Body.Close()
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || strings.TrimSpace(input.Email) == "" || len(input.Password) == 0 || len(input.Password) > 1024 {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_request", "Proporciona correo y contraseña válidos"))
		return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	blocked, err := s.loginBlocked(r.Context(), ip, input.Email)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorBody("authentication_unavailable", "No fue posible validar el acceso"))
		return
	}
	if blocked {
		w.Header().Set("Retry-After", "900")
		writeJSON(w, http.StatusTooManyRequests, errorBody("rate_limited", "Demasiados intentos. Intenta nuevamente más tarde."))
		return
	}

	var userID int64
	var name, email, passwordHash, roleKey, roleName string
	var active, roleActive bool
	err := s.db.QueryRowContext(r.Context(), `
SELECT u.id_usuario, u.nombre, u.email, u.password_hash, u.activo, ro.clave, ro.nombre, ro.activo
FROM usuario u JOIN rol ro ON ro.id_rol = u.id_rol
WHERE LOWER(u.email) = $1`, input.Email).Scan(&userID, &name, &email, &passwordHash, &active, &roleKey, &roleName, &roleActive)
	valid := err == nil && active && roleActive && VerifyPassword(passwordHash, input.Password)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusInternalServerError, errorBody("authentication_unavailable", "No fue posible iniciar sesión"))
		return
	}
	if !valid {
		// Keep the response identical for unknown, inactive and incorrect accounts.
		_ = VerifyPassword("$argon2id$v=19$m=65536,t=3,p=2$MDEyMzQ1Njc4OWFiY2RlZg$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", input.Password)
		if err := s.recordLoginFailure(r.Context(), ip, input.Email); err != nil {
			writeJSON(w, http.StatusInternalServerError, errorBody("authentication_unavailable", "No fue posible validar el acceso"))
			return
		}
		writeJSON(w, http.StatusUnauthorized, errorBody("invalid_credentials", "Correo o contraseña incorrectos"))
		return
	}

	token, err := randomToken()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorBody("session_error", "No fue posible crear la sesión"))
		return
	}
	csrf, err := randomToken()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorBody("session_error", "No fue posible crear la sesión"))
		return
	}
	tokenHash := sha256.Sum256([]byte(token))
	csrfHash := sha256.Sum256([]byte(csrf))
	_, err = s.db.ExecContext(r.Context(), `
INSERT INTO auth_session (id_usuario, token_hash, csrf_token_hash, expires_at)
VALUES ($1, $2, $3, NOW() + INTERVAL '8 hours')`, userID, tokenHash[:], csrfHash[:])
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorBody("session_error", "No fue posible crear la sesión"))
		return
	}
	setCookie(w, sessionCookieName, token, true, s.secure, sessionLifetime)
	setCookie(w, csrfCookieName, csrf, false, s.secure, sessionLifetime)
	writeJSON(w, http.StatusOK, map[string]any{"data": Session{UserID: userID, Name: name, Email: email, RoleKey: roleKey, RoleName: roleName}})
}

func (s *Service) me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, errorBody("method_not_allowed", "Método no permitido"))
		return
	}
	s.RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, _ := CurrentSession(r)
		writeJSON(w, http.StatusOK, map[string]any{"data": session})
	})).ServeHTTP(w, r)
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, errorBody("method_not_allowed", "Método no permitido"))
		return
	}
	s.RequireSession(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, _ := r.Cookie(sessionCookieName)
		tokenHash := sha256.Sum256([]byte(cookie.Value))
		_, err := s.db.ExecContext(r.Context(), "UPDATE auth_session SET revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL", tokenHash[:])
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, errorBody("logout_failed", "No fue posible cerrar la sesión"))
			return
		}
		clearAuthCookies(w, s.secure)
		w.WriteHeader(http.StatusNoContent)
	})).ServeHTTP(w, r)
}

func sameOrigin(r *http.Request) bool {
	raw := strings.TrimSpace(r.Header.Get("Origin"))
	if raw == "" {
		return false
	}
	origin, err := url.Parse(raw)
	if err != nil || origin.Host == "" || (origin.Scheme != "https" && origin.Scheme != "http") {
		return false
	}
	return strings.EqualFold(origin.Host, r.Host)
}

func isUnsafeMethod(method string) bool {
	return method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete
}

func setCookie(w http.ResponseWriter, name, value string, httpOnly, secure bool, maxAge time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", HttpOnly: httpOnly, Secure: secure,
		SameSite: http.SameSiteLaxMode, MaxAge: int(maxAge.Seconds()),
	})
}

func clearAuthCookies(w http.ResponseWriter, secure bool) {
	for _, name := range []string{sessionCookieName, csrfCookieName} {
		http.SetCookie(w, &http.Cookie{Name: name, Value: "", Path: "/", HttpOnly: name == sessionCookieName, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	}
}

func randomToken() (string, error) {
	value := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func randomBytes(n int) ([]byte, error) {
	value := make([]byte, n)
	_, err := io.ReadFull(rand.Reader, value)
	return value, err
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func errorBody(code, message string) map[string]any {
	return map[string]any{"error": map[string]string{"code": code, "message": message}}
}

func (s *Service) loginBlocked(ctx context.Context, ip, email string) (bool, error) {
	emailHash := sha256.Sum256([]byte(email))
	var ipCount, emailCount int
	if err := s.db.QueryRowContext(ctx, `
SELECT
	(SELECT COUNT(*) FROM auth_login_attempt WHERE ip_address = $1::inet AND attempted_at > NOW() - INTERVAL '15 minutes'),
	(SELECT COUNT(*) FROM auth_login_attempt WHERE email_hash = $2 AND attempted_at > NOW() - INTERVAL '15 minutes')`, ip, emailHash[:]).Scan(&ipCount, &emailCount); err != nil {
		return false, err
	}
	return ipCount >= 10 || emailCount >= 10, nil
}

func (s *Service) recordLoginFailure(ctx context.Context, ip, email string) error {
	emailHash := sha256.Sum256([]byte(email))
	_, err := s.db.ExecContext(ctx, `
INSERT INTO auth_login_attempt (ip_address, email_hash)
VALUES ($1::inet, $2)`, ip, emailHash[:])
	if err != nil {
		return err
	}
	// Bound storage growth; old attempts no longer contribute to throttling.
	_, err = s.db.ExecContext(ctx, "DELETE FROM auth_login_attempt WHERE attempted_at < NOW() - INTERVAL '24 hours'")
	return err
}

func clientIP(r *http.Request) string {
	// The app is bound to localhost behind Apache. Apache appends the real
	// client address to X-Forwarded-For; use the last hop, not user input.
	forwarded := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	if len(forwarded) > 0 {
		candidate := strings.TrimSpace(forwarded[len(forwarded)-1])
		if ip := net.ParseIP(candidate); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func ParseBool(value string, fallback bool) bool {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}
