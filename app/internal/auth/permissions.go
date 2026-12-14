package auth

import "net/http"

// RequireRoles enforces authorization after RequireSession has populated the
// authenticated session in the request context.
func RequireRoles(next http.Handler, allowed ...string) http.Handler {
	roles := make(map[string]struct{}, len(allowed))
	for _, role := range allowed {
		roles[role] = struct{}{}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, ok := CurrentSession(r)
		if !ok {
			writeJSON(w, http.StatusUnauthorized, errorBody("unauthenticated", "Se requiere una sesión activa"))
			return
		}
		if _, ok := roles[session.RoleKey]; !ok {
			writeJSON(w, http.StatusForbidden, errorBody("forbidden", "No tienes permisos para realizar esta operación"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
