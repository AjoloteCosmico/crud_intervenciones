package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
)

func (s *Service) register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, errorBody("method_not_allowed", "Método no permitido"))
		return
	}
	if !sameOrigin(r) {
		writeJSON(w, http.StatusForbidden, errorBody("origin_rejected", "Origen no permitido"))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	defer r.Body.Close()
	var input struct {
		Name string `json:"nombre"`
		Email string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_request", "Revisa los datos del registro"))
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	if input.Name == "" || len([]rune(input.Name)) > 150 || len(input.Email) > 254 ||
		!strings.Contains(input.Email, "@") || strings.ContainsAny(input.Email, " \t\r\n") {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_user", "Nombre o correo electrónico no válido"))
		return
	}
	hash, err := HashPassword(input.Password)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody("invalid_password", "La contraseña debe tener entre 12 y 1024 bytes"))
		return
	}
	var userID int64
	err = s.db.QueryRowContext(r.Context(), `
INSERT INTO usuario (nombre, email, password_hash, id_rol)
SELECT $1, $2, $3, id_rol FROM rol
WHERE clave='consulta' AND activo=TRUE
RETURNING id_usuario`, input.Name, input.Email, hash).Scan(&userID)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusServiceUnavailable, errorBody("registration_unavailable", "El registro no está disponible temporalmente"))
		return
	}
	if err != nil {
		// The unique lower(email) index handles concurrent duplicate registrations.
		if strings.Contains(strings.ToLower(err.Error()), "uq_usuario_email_lower") {
			writeJSON(w, http.StatusConflict, errorBody("email_exists", "Ya existe una cuenta con ese correo electrónico"))
			return
		}
		writeJSON(w, http.StatusInternalServerError, errorBody("registration_failed", "No fue posible crear la cuenta"))
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{
		"id_usuario": userID, "nombre": input.Name, "email": input.Email,
		"rol": "consulta", "mensaje": "Cuenta creada. Ya puedes iniciar sesión.",
	}})
}
