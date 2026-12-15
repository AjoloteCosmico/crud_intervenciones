package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type objectItem struct {
	ID               int64    `json:"id_objeto"`
	Nombre           string   `json:"nombre"`
	TipoID           *int64   `json:"id_tipo"`
	Tipo             *string  `json:"tipo"`
	Autor            string   `json:"autor"`
	Epoca            string   `json:"epoca"`
	UbicacionID      *int64   `json:"id_ubicacion"`
	Ubicacion        string   `json:"ubicacion"`
	LargoAlto        *float64 `json:"largo_alto"`
	Ancho            *float64 `json:"ancho"`
	CalidadImagen    string   `json:"calidad_imagen"`
	UltimoMovimiento *string  `json:"ultimo_movimiento"`
}

type pagination struct {
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
	Total  int64 `json:"total"`
}

func Register(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("/api/v1/objetos", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Método no permitido")
			return
		}
		listObjects(w, r, db)
	})

	mux.HandleFunc("/api/v1/catalogos/tipos", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Método no permitido")
			return
		}
		listTypes(w, r, db)
	})
}

func listObjects(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	quality := strings.TrimSpace(r.URL.Query().Get("calidad_imagen"))
	typeID, err := optionalInt(r.URL.Query().Get("tipo_id"))
	if err != nil || (typeID != nil && *typeID < 1) {
		writeError(w, http.StatusBadRequest, "invalid_tipo_id", "tipo_id debe ser un entero positivo")
		return
	}

	limit := 25
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 100 {
			writeError(w, http.StatusBadRequest, "invalid_limit", "limit debe estar entre 1 y 100")
			return
		}
	}
	offset := 0
	if raw := r.URL.Query().Get("offset"); raw != "" {
		offset, err = strconv.Atoi(raw)
		if err != nil || offset < 0 {
			writeError(w, http.StatusBadRequest, "invalid_offset", "offset debe ser un entero igual o mayor que cero")
			return
		}
	}

	conditions := make([]string, 0, 3)
	args := make([]any, 0, 3)
	if query != "" {
		args = append(args, "%"+query+"%")
		p := fmt.Sprintf("$%d", len(args))
		conditions = append(conditions, "(o.nombre ILIKE "+p+" OR o.tema ILIKE "+p+" OR o.primer_autor ILIKE "+p+" OR o.segundo_autor ILIKE "+p+" OR o.tercer_autor ILIKE "+p+" OR o.epoca ILIKE "+p+")")
	}
	if typeID != nil {
		args = append(args, *typeID)
		conditions = append(conditions, fmt.Sprintf("o.id_tipo = $%d", len(args)))
	}
	if quality != "" {
		args = append(args, quality)
		conditions = append(conditions, fmt.Sprintf("o.calidad_imagen = $%d", len(args)))
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	ctx := r.Context()
	var total int64
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM objeto o"+where, args...).Scan(&total); err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar el catálogo")
		return
	}

	listArgs := append(append([]any{}, args...), limit, offset)
	limitParam := len(args) + 1
	offsetParam := len(args) + 2
	statement := `
SELECT
	o.id_objeto,
	COALESCE(o.nombre, ''),
	o.id_tipo,
	t.nombre,
	COALESCE(NULLIF(BTRIM(CONCAT_WS(' ', o.primer_autor, o.segundo_autor, o.tercer_autor)), ''), ''),
	COALESCE(o.epoca, ''),
	o.id_ubicacion,
	COALESCE(NULLIF(CONCAT_WS(' · ',
		NULLIF(BTRIM(u.sala), ''),
		CASE WHEN NULLIF(BTRIM(u.rack), '') IS NOT NULL THEN 'Rack ' || BTRIM(u.rack) END,
		CASE WHEN NULLIF(BTRIM(u.contenedor), '') IS NOT NULL THEN 'Contenedor ' || BTRIM(u.contenedor) END,
		CASE WHEN NULLIF(BTRIM(u.charola), '') IS NOT NULL THEN 'Charola ' || BTRIM(u.charola) END,
		NULLIF(BTRIM(u.almacen), ''),
		CASE WHEN NULLIF(BTRIM(u.caja), '') IS NOT NULL THEN 'Caja ' || BTRIM(u.caja) END
	), ''), ''),
	o.largo_alto,
	o.ancho,
	COALESCE(o.calidad_imagen, ''),
	(
		SELECT TO_CHAR(COALESCE(tr.fecha_movimiento, tr.fecha_inicio), 'YYYY-MM-DD')
		FROM trayectoria tr
		WHERE tr.id_objeto = o.id_objeto
		ORDER BY COALESCE(tr.fecha_movimiento, tr.fecha_inicio) DESC NULLS LAST, tr.id_trayectoria DESC
		LIMIT 1
	)
FROM objeto o
LEFT JOIN tipo t ON t.id_tipo = o.id_tipo
LEFT JOIN ubicacion u ON u.id_ubicacion = o.id_ubicacion` + where +
		fmt.Sprintf(" ORDER BY o.id_objeto DESC LIMIT $%d OFFSET $%d", limitParam, offsetParam)

	rows, err := db.QueryContext(ctx, statement, listArgs...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar el catálogo")
		return
	}
	defer rows.Close()

	items := make([]objectItem, 0)
	for rows.Next() {
		var item objectItem
		var typeIDValue, locationID sql.NullInt64
		var typeName, lastMovement sql.NullString
		var length, width sql.NullFloat64

		if err := rows.Scan(
			&item.ID, &item.Nombre, &typeIDValue, &typeName, &item.Autor,
			&item.Epoca, &locationID, &item.Ubicacion, &length, &width,
			&item.CalidadImagen, &lastMovement,
		); err != nil {
			writeError(w, http.StatusInternalServerError, "database_error", "No fue posible leer el catálogo")
			return
		}

		item.TipoID = int64Pointer(typeIDValue)
		item.Tipo = stringPointer(typeName)
		item.UbicacionID = int64Pointer(locationID)
		item.LargoAlto = float64Pointer(length)
		item.Ancho = float64Pointer(width)
		item.UltimoMovimiento = stringPointer(lastMovement)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible completar la consulta")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data":       items,
		"pagination": pagination{Limit: limit, Offset: offset, Total: total},
	})
}

func listTypes(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	rows, err := db.QueryContext(r.Context(), "SELECT id_tipo, nombre FROM tipo ORDER BY nombre, id_tipo")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar los tipos")
		return
	}
	defer rows.Close()

	type item struct {
		ID     int64  `json:"id_tipo"`
		Nombre string `json:"nombre"`
	}
	items := make([]item, 0)
	for rows.Next() {
		var value item
		if err := rows.Scan(&value.ID, &value.Nombre); err != nil {
			writeError(w, http.StatusInternalServerError, "database_error", "No fue posible leer los tipos")
			return
		}
		items = append(items, value)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible completar la consulta")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func optionalInt(raw string) (*int64, error) {
	if raw == "" {
		return nil, nil
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func int64Pointer(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}

func float64Pointer(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	return &value.Float64
}

func stringPointer(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}
