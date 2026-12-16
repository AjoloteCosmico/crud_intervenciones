package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
)

type locationItem struct {
	ID         int64  `json:"id_ubicacion"`
	Sala       string `json:"sala"`
	Rack       string `json:"rack"`
	Contenedor string `json:"contenedor"`
	Charola    string `json:"charola"`
	Almacen    string `json:"almacen"`
	Caja       string `json:"caja"`
	Nombre     string `json:"nombre"`
}

func RegisterCatalogs(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("/api/v1/catalogos/ubicaciones", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			listLocations(w, r, db)
		case http.MethodPost:
			if requireEditor(w, r) {
				createLocation(w, r, db)
			}
		default:
			w.Header().Set("Allow", "GET, POST")
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Método no permitido")
		}
	})
	mux.HandleFunc("PUT /api/v1/catalogos/ubicaciones/{id}", func(w http.ResponseWriter, r *http.Request) {
		if requireEditor(w, r) {
			updateLocation(w, r, db)
		}
	})
	mux.HandleFunc("DELETE /api/v1/catalogos/ubicaciones/{id}", func(w http.ResponseWriter, r *http.Request) {
		if requireEditor(w, r) {
			deleteLocation(w, r, db)
		}
	})
	mux.HandleFunc("/api/v1/catalogos/adquisiciones", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			listAcquisitions(w, r, db)
		case http.MethodPost:
			if requireEditor(w, r) {
				createAcquisition(w, r, db)
			}
		default:
			w.Header().Set("Allow", "GET, POST")
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Método no permitido")
		}
	})
	mux.HandleFunc("PUT /api/v1/catalogos/adquisiciones/{id}", func(w http.ResponseWriter, r *http.Request) {
		if requireEditor(w, r) {
			updateAcquisition(w, r, db)
		}
	})
	mux.HandleFunc("DELETE /api/v1/catalogos/adquisiciones/{id}", func(w http.ResponseWriter, r *http.Request) {
		if requireEditor(w, r) {
			deleteAcquisition(w, r, db)
		}
	})
}

func listLocations(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	const base = `SELECT id_ubicacion,
		COALESCE(sala, ''), COALESCE(rack, ''), COALESCE(contenedor, ''),
		COALESCE(charola, ''), COALESCE(almacen, ''), COALESCE(caja, '')
	FROM ubicacion`
	rows, err := db.QueryContext(r.Context(), base+`
	WHERE $1 = '' OR CONCAT_WS(' ', sala, rack, contenedor, charola, almacen, caja) ILIKE '%' || $1 || '%'
	ORDER BY almacen, sala, rack, contenedor, charola, caja, id_ubicacion`, query)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar las ubicaciones")
		return
	}
	defer rows.Close()
	items := make([]locationItem, 0)
	for rows.Next() {
		var item locationItem
		if err := rows.Scan(&item.ID, &item.Sala, &item.Rack, &item.Contenedor, &item.Charola, &item.Almacen, &item.Caja); err != nil {
			writeError(w, http.StatusInternalServerError, "database_error", "No fue posible leer las ubicaciones")
			return
		}
		item.Nombre = formatLocation(item.Sala, item.Rack, item.Contenedor, item.Charola, item.Almacen, item.Caja)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible completar la consulta")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func listAcquisitions(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	rows, err := db.QueryContext(r.Context(), `
SELECT id_adquisicion, nombre
FROM adquisicion
WHERE $1 = '' OR nombre ILIKE '%' || $1 || '%'
ORDER BY nombre, id_adquisicion`, query)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar las adquisiciones")
		return
	}
	defer rows.Close()
	type acquisitionItem struct {
		ID     int64  `json:"id_adquisicion"`
		Nombre string `json:"nombre"`
	}
	items := make([]acquisitionItem, 0)
	for rows.Next() {
		var item acquisitionItem
		if err := rows.Scan(&item.ID, &item.Nombre); err != nil {
			writeError(w, http.StatusInternalServerError, "database_error", "No fue posible leer las adquisiciones")
			return
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible completar la consulta")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func formatLocation(sala, rack, contenedor, charola, almacen, caja string) string {
	parts := make([]string, 0, 6)
	for _, value := range []string{sala, rack, contenedor, charola, almacen, caja} {
		if value = strings.TrimSpace(value); value != "" {
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, " · ")
}

type locationInput struct {
	Sala       string `json:"sala"`
	Rack       string `json:"rack"`
	Contenedor string `json:"contenedor"`
	Charola    string `json:"charola"`
	Almacen    string `json:"almacen"`
	Caja       string `json:"caja"`
}

func parseLocationID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid_location_id", "El identificador de la ubicación no es válido")
		return 0, false
	}
	return id, true
}

func validateLocationInput(w http.ResponseWriter, input *locationInput) bool {
	input.Sala = strings.TrimSpace(input.Sala)
	input.Rack = strings.TrimSpace(input.Rack)
	input.Contenedor = strings.TrimSpace(input.Contenedor)
	input.Charola = strings.TrimSpace(input.Charola)
	input.Almacen = strings.TrimSpace(input.Almacen)
	input.Caja = strings.TrimSpace(input.Caja)
	values := []struct {
		name  string
		value string
		max   int
	}{
		{"sala", input.Sala, 100},
		{"rack", input.Rack, 50},
		{"contenedor", input.Contenedor, 50},
		{"charola", input.Charola, 50},
		{"almacen", input.Almacen, 100},
		{"caja", input.Caja, 50},
	}
	hasValue := false
	for _, field := range values {
		if field.value != "" {
			hasValue = true
		}
		if len([]rune(field.value)) > field.max {
			writeError(w, http.StatusBadRequest, "invalid_location_"+field.name, "El campo "+field.name+" supera la longitud permitida")
			return false
		}
	}
	if !hasValue {
		writeError(w, http.StatusBadRequest, "empty_location", "Captura al menos un dato para identificar la ubicación")
		return false
	}
	return true
}

func createLocation(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	var input locationInput
	if !decodeRequest(w, r, &input) || !validateLocationInput(w, &input) {
		return
	}
	var id int64
	err := db.QueryRowContext(r.Context(), `
		INSERT INTO ubicacion (sala, rack, contenedor, charola, almacen, caja)
		VALUES (NULLIF($1, ''), NULLIF($2, ''), NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''))
		RETURNING id_ubicacion`,
		input.Sala, input.Rack, input.Contenedor, input.Charola, input.Almacen, input.Caja).Scan(&id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible crear la ubicación")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{
		"id_ubicacion": id, "sala": input.Sala, "rack": input.Rack,
		"contenedor": input.Contenedor, "charola": input.Charola, "almacen": input.Almacen, "caja": input.Caja,
	}})
}

func updateLocation(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	id, ok := parseLocationID(w, r)
	if !ok {
		return
	}
	var input locationInput
	if !decodeRequest(w, r, &input) || !validateLocationInput(w, &input) { return }
	result, err := db.ExecContext(r.Context(), `
		UPDATE ubicacion SET sala = NULLIF($1, ''), rack = NULLIF($2, ''),
		contenedor = NULLIF($3, ''), charola = NULLIF($4, ''),
		almacen = NULLIF($5, ''), caja = NULLIF($6, '')
		WHERE id_ubicacion = $7`,
		input.Sala, input.Rack, input.Contenedor, input.Charola, input.Almacen, input.Caja, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible actualizar la ubicación")
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible confirmar la actualización")
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "location_not_found", "La ubicación no existe")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id_ubicacion": id}})
}

func deleteLocation(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	id, ok := parseLocationID(w, r)
	if !ok { return }
	result, err := db.ExecContext(r.Context(), "DELETE FROM ubicacion WHERE id_ubicacion = $1", id)
	if err != nil {
		writeError(w, http.StatusConflict, "location_in_use", "No se puede eliminar esta ubicación porque está asignada a uno o más objetos")
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible confirmar la eliminación")
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "location_not_found", "La ubicación no existe")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type acquisitionInput struct {
	Nombre string `json:"nombre"`
}

func parseAcquisitionID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid_acquisition_id", "El identificador de la adquisición no es válido")
		return 0, false
	}
	return id, true
}

func validateAcquisitionName(w http.ResponseWriter, name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "invalid_acquisition_name", "El nombre de la adquisición es obligatorio")
		return "", false
	}
	if len([]rune(name)) > 100 {
		writeError(w, http.StatusBadRequest, "invalid_acquisition_name", "El nombre de la adquisición no puede superar 100 caracteres")
		return "", false
	}
	return name, true
}

func createAcquisition(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	var input acquisitionInput
	if !decodeRequest(w, r, &input) {
		return
	}
	name, ok := validateAcquisitionName(w, input.Nombre)
	if !ok {
		return
	}
	var exists bool
	if err := db.QueryRowContext(r.Context(), "SELECT EXISTS (SELECT 1 FROM adquisicion WHERE LOWER(BTRIM(nombre)) = LOWER($1))", name).Scan(&exists); err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible validar el nombre de la adquisición")
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "duplicate_acquisition", "Ya existe una adquisición con ese nombre")
		return
	}
	var id int64
	if err := db.QueryRowContext(r.Context(), "INSERT INTO adquisicion (nombre) VALUES ($1) RETURNING id_adquisicion", name).Scan(&id); err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible crear la adquisición")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{"id_adquisicion": id, "nombre": name}})
}

func updateAcquisition(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	id, ok := parseAcquisitionID(w, r)
	if !ok {
		return
	}
	var input acquisitionInput
	if !decodeRequest(w, r, &input) {
		return
	}
	name, ok := validateAcquisitionName(w, input.Nombre)
	if !ok {
		return
	}
	var exists bool
	if err := db.QueryRowContext(r.Context(), "SELECT EXISTS (SELECT 1 FROM adquisicion WHERE LOWER(BTRIM(nombre)) = LOWER($1) AND id_adquisicion <> $2)", name, id).Scan(&exists); err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible validar el nombre de la adquisición")
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "duplicate_acquisition", "Ya existe otra adquisición con ese nombre")
		return
	}
	result, err := db.ExecContext(r.Context(), "UPDATE adquisicion SET nombre = $1 WHERE id_adquisicion = $2", name, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible actualizar la adquisición")
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible confirmar la actualización")
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "acquisition_not_found", "La adquisición no existe")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id_adquisicion": id, "nombre": name}})
}

func deleteAcquisition(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	id, ok := parseAcquisitionID(w, r)
	if !ok {
		return
	}
	result, err := db.ExecContext(r.Context(), "DELETE FROM adquisicion WHERE id_adquisicion = $1", id)
	if err != nil {
		writeError(w, http.StatusConflict, "acquisition_in_use", "No se puede eliminar esta adquisición porque está asignada a uno o más objetos")
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible confirmar la eliminación")
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "acquisition_not_found", "La adquisición no existe")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
