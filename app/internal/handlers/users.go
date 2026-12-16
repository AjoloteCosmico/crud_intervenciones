package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/AjoloteCosmico/crud_intervenciones/app/internal/auth"
)

func RegisterUsers(mux *http.ServeMux, db *sql.DB) {
	mux.Handle("GET /api/v1/admin/usuarios", auth.RequireRoles(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(), `
SELECT u.id_usuario, u.nombre, u.email, u.activo, ro.clave, ro.nombre, u.created_at
FROM usuario u JOIN rol ro ON ro.id_rol = u.id_rol
ORDER BY u.created_at DESC, u.id_usuario DESC`)
		if err != nil { writeError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar los usuarios"); return }
		defer rows.Close()
		type user struct {
			ID int64 `json:"id_usuario"`
			Name string `json:"nombre"`
			Email string `json:"email"`
			Active bool `json:"activo"`
			Role string `json:"rol"`
			RoleName string `json:"nombre_rol"`
			CreatedAt time.Time `json:"created_at"`
		}
		items := make([]user, 0)
		for rows.Next() {
			var item user
			if err := rows.Scan(&item.ID, &item.Name, &item.Email, &item.Active, &item.Role, &item.RoleName, &item.CreatedAt); err != nil {
				writeError(w, http.StatusInternalServerError, "database_error", "No fue posible leer los usuarios"); return
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil { writeError(w, http.StatusInternalServerError, "database_error", "No fue posible completar la consulta"); return }
		writeJSON(w, http.StatusOK, map[string]any{"data": items})
	}), "administrador"))

	mux.Handle("GET /api/v1/admin/roles", auth.RequireRoles(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(), "SELECT clave, nombre, descripcion, activo FROM rol ORDER BY id_rol")
		if err != nil { writeError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar los roles"); return }
		defer rows.Close()
		type role struct {
			Key string `json:"clave"`
			Name string `json:"nombre"`
			Description string `json:"descripcion"`
			Active bool `json:"activo"`
			Permissions []string `json:"permisos"`
		}
		permissions := map[string][]string{
			"consulta": {"Consultar objetos", "Consultar catálogos", "Consultar trayectorias e historial"},
			"edicion": {"Consultar objetos y catálogos", "Crear y modificar objetos", "Administrar catálogos", "Registrar movimientos"},
			"administrador": {"Todos los permisos de edición", "Consultar usuarios", "Cambiar roles y activar/desactivar cuentas"},
		}
		items := make([]role, 0)
		for rows.Next() {
			var item role
			if err := rows.Scan(&item.Key, &item.Name, &item.Description, &item.Active); err != nil {
				writeError(w, http.StatusInternalServerError, "database_error", "No fue posible leer los roles"); return
			}
			item.Permissions = permissions[item.Key]
			items = append(items, item)
		}
		if err := rows.Err(); err != nil { writeError(w, http.StatusInternalServerError, "database_error", "No fue posible completar la consulta"); return }
		writeJSON(w, http.StatusOK, map[string]any{"data": items})
	}), "administrador"))

	mux.Handle("PATCH /api/v1/admin/usuarios/{id}", auth.RequireRoles(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id < 1 { writeError(w, http.StatusBadRequest, "invalid_user_id", "El identificador del usuario no es válido"); return }
		var input struct {
			Role *string `json:"rol"`
			Active *bool `json:"activo"`
		}
		if !decodeRequest(w, r, &input) { return }
		if input.Role == nil && input.Active == nil { writeError(w, http.StatusBadRequest, "empty_update", "No hay cambios para guardar"); return }
		if input.Role != nil {
			*input.Role = strings.TrimSpace(*input.Role)
			if *input.Role != "consulta" && *input.Role != "edicion" && *input.Role != "administrador" {
				writeError(w, http.StatusBadRequest, "invalid_role", "El rol seleccionado no es válido"); return
			}
		}
		session, _ := auth.CurrentSession(r)
		if session.UserID == id { writeError(w, http.StatusConflict, "self_update_forbidden", "No puedes cambiar tu propio rol o estado desde este panel"); return }

		tx, err := db.BeginTx(r.Context(), nil)
		if err != nil { writeError(w, http.StatusInternalServerError, "database_error", "No fue posible iniciar la actualización"); return }
		defer tx.Rollback()
		// Serialize administrator demotions/deactivations so concurrent requests cannot remove the final active admin.
		if _, err := tx.ExecContext(r.Context(), "SELECT pg_advisory_xact_lock(741852963)"); err != nil {
			writeError(w, http.StatusInternalServerError, "database_error", "No fue posible validar los permisos administrativos"); return
		}
		var currentRole string
		var currentActive bool
		if err := tx.QueryRowContext(r.Context(), "SELECT ro.clave, u.activo FROM usuario u JOIN rol ro ON ro.id_rol=u.id_rol WHERE u.id_usuario=$1 FOR UPDATE OF u", id).Scan(&currentRole, &currentActive); err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "user_not_found", "El usuario no existe"); return
		} else if err != nil { writeError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar el usuario"); return }
		newRole := currentRole
		if input.Role != nil { newRole = *input.Role }
		newActive := currentActive
		if input.Active != nil { newActive = *input.Active }
		if currentRole == "administrador" && currentActive && (newRole != "administrador" || !newActive) {
			var admins int
			if err := tx.QueryRowContext(r.Context(), `SELECT COUNT(*) FROM usuario u JOIN rol ro ON ro.id_rol=u.id_rol WHERE ro.clave='administrador' AND u.activo=TRUE`).Scan(&admins); err != nil {
				writeError(w, http.StatusInternalServerError, "database_error", "No fue posible validar administradores"); return
			}
			if admins <= 1 { writeError(w, http.StatusConflict, "last_admin", "No puedes desactivar o degradar al último administrador activo"); return }
		}
		_, err = tx.ExecContext(r.Context(), `
UPDATE usuario SET id_rol=(SELECT id_rol FROM rol WHERE clave=$1), activo=$2, updated_at=NOW()
WHERE id_usuario=$3`, newRole, newActive, id)
		if err != nil { writeError(w, http.StatusInternalServerError, "database_error", "No fue posible actualizar el usuario"); return }
		if !newActive {
			if _, err := tx.ExecContext(r.Context(), "UPDATE auth_session SET revoked_at=NOW() WHERE id_usuario=$1 AND revoked_at IS NULL", id); err != nil {
				writeError(w, http.StatusInternalServerError, "database_error", "No fue posible revocar sus sesiones"); return
			}
		}
		if err := tx.Commit(); err != nil { writeError(w, http.StatusInternalServerError, "database_error", "No fue posible confirmar los cambios"); return }
		writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id_usuario": id, "rol": newRole, "activo": newActive}})
	}), "administrador"))
}
