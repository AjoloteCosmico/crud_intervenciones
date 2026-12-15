package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/AjoloteCosmico/crud_intervenciones/app/internal/auth"
)

type movementInput struct {
	DestinationLocationID int64  `json:"ubicacion_destino_id"`
	Date                  string `json:"fecha_movimiento"`
	Responsible           string `json:"responsable"`
	Reason                string `json:"motivo"`
	Observations          string `json:"observaciones"`
}

type movementItem struct {
	ID                    int64      `json:"id_trayectoria"`
	ObjectID              int64      `json:"id_objeto"`
	Date                  *string    `json:"fecha_movimiento"`
	OriginLocationID      *int64     `json:"ubicacion_origen_id"`
	Origin                *string    `json:"ubicacion_origen"`
	DestinationLocationID *int64     `json:"ubicacion_destino_id"`
	Destination           *string    `json:"ubicacion_destino"`
	Responsible           *string    `json:"responsable"`
	Reason                *string    `json:"motivo"`
	Observations          *string    `json:"observaciones"`
	CreatedAt             *time.Time `json:"created_at"`
	CreatedBy             *int64     `json:"created_by"`
}

func RegisterMovements(mux *http.ServeMux, db *sql.DB) {
	mux.Handle("/api/v1/objetos/", auth.RequireRoles(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handleObjectMovements(w, r, db)
	}), "consulta", "edicion", "administrador"))
}

func handleObjectMovements(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	const prefix = "/api/v1/objetos/"
	rest := strings.TrimPrefix(r.URL.Path, prefix)
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) != 2 || parts[1] != "trayectorias" {
		movementError(w, http.StatusNotFound, "not_found", "Recurso no encontrado")
		return
	}
	objectID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || objectID < 1 {
		movementError(w, http.StatusBadRequest, "invalid_object_id", "El identificador del objeto no es válido")
		return
	}

	switch r.Method {
	case http.MethodGet:
		listMovements(w, r, db, objectID)
	case http.MethodPost:
		session, ok := auth.CurrentSession(r)
		if !ok {
			movementError(w, http.StatusUnauthorized, "unauthenticated", "Se requiere una sesión activa")
			return
		}
		if session.RoleKey != "edicion" && session.RoleKey != "administrador" {
			movementError(w, http.StatusForbidden, "forbidden", "No tienes permisos para registrar movimientos")
			return
		}
		createMovement(w, r, db, objectID, session.UserID)
	default:
		w.Header().Set("Allow", "GET, POST")
		movementError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Método no permitido")
	}
}

func listMovements(w http.ResponseWriter, r *http.Request, db *sql.DB, objectID int64) {
	var exists bool
	if err := db.QueryRowContext(r.Context(), "SELECT EXISTS (SELECT 1 FROM objeto WHERE id_objeto = $1)", objectID).Scan(&exists); err != nil {
		movementError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar el objeto")
		return
	}
	if !exists {
		movementError(w, http.StatusNotFound, "object_not_found", "El objeto no existe")
		return
	}
	rows, err := db.QueryContext(r.Context(), `
SELECT tr.id_trayectoria, tr.id_objeto,
       TO_CHAR(COALESCE(tr.fecha_movimiento, tr.fecha_inicio), 'YYYY-MM-DD'),
       tr.ubicacion_origen_id, tr.ubicacion_destino_id,
       tr.responsable, tr.motivo, tr.observaciones,
       tr.created_at, tr.created_by,
       NULLIF(BTRIM(CONCAT_WS(' · ',
           NULLIF(BTRIM(uo.sala), ''), NULLIF(BTRIM(uo.rack), ''),
           NULLIF(BTRIM(uo.contenedor), ''), NULLIF(BTRIM(uo.charola), ''),
           NULLIF(BTRIM(uo.almacen), ''), NULLIF(BTRIM(uo.caja), ''))), ''),
       COALESCE(NULLIF(BTRIM(CONCAT_WS(' · ',
           NULLIF(BTRIM(ud.sala), ''), NULLIF(BTRIM(ud.rack), ''),
           NULLIF(BTRIM(ud.contenedor), ''), NULLIF(BTRIM(ud.charola), ''),
           NULLIF(BTRIM(ud.almacen), ''), NULLIF(BTRIM(ud.caja), ''))), ''),
           NULLIF(BTRIM(tr.destino), ''))
FROM trayectoria tr
LEFT JOIN ubicacion uo ON uo.id_ubicacion = tr.ubicacion_origen_id
LEFT JOIN ubicacion ud ON ud.id_ubicacion = tr.ubicacion_destino_id
WHERE tr.id_objeto = $1
ORDER BY COALESCE(tr.fecha_movimiento, tr.fecha_inicio) DESC NULLS LAST, tr.id_trayectoria DESC`, objectID)
	if err != nil {
		movementError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar el historial")
		return
	}
	defer rows.Close()

	items := make([]movementItem, 0)
	for rows.Next() {
		var item movementItem
		var date, responsible, reason, observations, originName, destinationName sql.NullString
		var originID, destinationID, createdBy sql.NullInt64
		var createdAt sql.NullTime
		if err := rows.Scan(&item.ID, &item.ObjectID, &date, &originID, &destinationID,
			&responsible, &reason, &observations, &createdAt, &createdBy, &originName, &destinationName); err != nil {
			movementError(w, http.StatusInternalServerError, "database_error", "No fue posible leer el historial")
			return
		}
		item.Date = nullableString(date)
		if createdAt.Valid {
			item.CreatedAt = &createdAt.Time
		}
		item.OriginLocationID = nullableInt(originID)
		item.DestinationLocationID = nullableInt(destinationID)
		item.Responsible = nullableString(responsible)
		item.Reason = nullableString(reason)
		item.Observations = nullableString(observations)
		item.Origin = nullableString(originName)
		item.Destination = nullableString(destinationName)
		item.CreatedBy = nullableInt(createdBy)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		movementError(w, http.StatusInternalServerError, "database_error", "No fue posible completar la consulta")
		return
	}
	movementJSON(w, http.StatusOK, map[string]any{"data": items})
}

func createMovement(w http.ResponseWriter, r *http.Request, db *sql.DB, objectID, userID int64) {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	defer r.Body.Close()
	var input movementInput
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		movementError(w, http.StatusBadRequest, "invalid_request", "El cuerpo JSON no es válido")
		return
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		movementError(w, http.StatusBadRequest, "invalid_request", "El cuerpo debe contener un solo objeto JSON")
		return
	}
	if input.DestinationLocationID < 1 || strings.TrimSpace(input.Responsible) == "" ||
		strings.TrimSpace(input.Reason) == "" || len(input.Responsible) > 180 ||
		len(input.Reason) > 500 || len(input.Observations) > 10000 {
		movementError(w, http.StatusBadRequest, "invalid_movement", "Destino, responsable y motivo son obligatorios; revisa sus longitudes")
		return
	}
	movementDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil || movementDate.Format("2006-01-02") != input.Date {
		movementError(w, http.StatusBadRequest, "invalid_date", "fecha_movimiento debe tener formato YYYY-MM-DD")
		return
	}

	tx, err := db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		movementError(w, http.StatusInternalServerError, "database_error", "No fue posible iniciar el movimiento")
		return
	}
	defer tx.Rollback()

	var currentLocation sql.NullInt64
	err = tx.QueryRowContext(r.Context(), "SELECT id_ubicacion FROM objeto WHERE id_objeto = $1 FOR UPDATE", objectID).Scan(&currentLocation)
	if errors.Is(err, sql.ErrNoRows) {
		movementError(w, http.StatusNotFound, "object_not_found", "El objeto no existe")
		return
	}
	if err != nil {
		movementError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar el objeto")
		return
	}
	if currentLocation.Valid && currentLocation.Int64 == input.DestinationLocationID {
		movementError(w, http.StatusConflict, "same_location", "El objeto ya se encuentra en esa ubicación")
		return
	}

	var destination string
	err = tx.QueryRowContext(r.Context(), `
SELECT COALESCE(NULLIF(BTRIM(CONCAT_WS(' · ',
	NULLIF(BTRIM(sala), ''), NULLIF(BTRIM(rack), ''),
	NULLIF(BTRIM(contenedor), ''), NULLIF(BTRIM(charola), ''),
	NULLIF(BTRIM(almacen), ''), NULLIF(BTRIM(caja), ''))), ''), '')
FROM ubicacion WHERE id_ubicacion = $1`, input.DestinationLocationID).Scan(&destination)
	if errors.Is(err, sql.ErrNoRows) {
		movementError(w, http.StatusUnprocessableEntity, "invalid_destination", "La ubicación destino no existe")
		return
	}
	if err != nil {
		movementError(w, http.StatusInternalServerError, "database_error", "No fue posible validar la ubicación destino")
		return
	}

	var movementID int64
	err = tx.QueryRowContext(r.Context(), `
INSERT INTO trayectoria
	(destino, id_objeto, fecha_movimiento,
	 ubicacion_origen_id, ubicacion_destino_id, responsable, motivo,
	 observaciones, created_at, updated_at, created_by, updated_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), NOW(), NOW(), $9, $9)
RETURNING id_trayectoria`,
		destination, objectID, movementDate, nullableIntArg(currentLocation), input.DestinationLocationID,
		strings.TrimSpace(input.Responsible), strings.TrimSpace(input.Reason),
		strings.TrimSpace(input.Observations), userID).Scan(&movementID)
	if err != nil {
		movementError(w, http.StatusInternalServerError, "database_error", "No fue posible registrar el movimiento")
		return
	}
	if _, err := tx.ExecContext(r.Context(), "UPDATE objeto SET id_ubicacion = $1 WHERE id_objeto = $2", input.DestinationLocationID, objectID); err != nil {
		movementError(w, http.StatusInternalServerError, "database_error", "No fue posible actualizar la ubicación actual")
		return
	}
	if err := tx.Commit(); err != nil {
		movementError(w, http.StatusInternalServerError, "database_error", "No fue posible confirmar el movimiento")
		return
	}
	movementJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{
		"id_trayectoria": movementID, "id_objeto": objectID,
		"fecha_movimiento": input.Date, "ubicacion_origen_id": nullableInt(currentLocation),
		"ubicacion_destino_id": input.DestinationLocationID, "ubicacion_destino": destination,
		"responsable": strings.TrimSpace(input.Responsible), "motivo": strings.TrimSpace(input.Reason),
		"observaciones": strings.TrimSpace(input.Observations), "created_by": userID,
	}})
}

func nullableInt(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func nullableIntArg(value sql.NullInt64) any {
	if !value.Valid {
		return nil
	}
	return value.Int64
}

func movementJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func movementError(w http.ResponseWriter, status int, code, message string) {
	movementJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
