package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/AjoloteCosmico/crud_intervenciones/app/internal/auth"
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

	mux.HandleFunc("GET /api/v1/objetos/{id}", func(w http.ResponseWriter, r *http.Request) {
		getObject(w, r, db)
	})

	mux.HandleFunc("/api/v1/catalogos/tipos", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			listTypes(w, r, db)
		case http.MethodPost:
			if requireEditor(w, r) {
				createType(w, r, db)
			}
		default:
			w.Header().Set("Allow", "GET, POST")
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Método no permitido")
		}
	})
	mux.HandleFunc("PUT /api/v1/catalogos/tipos/{id}", func(w http.ResponseWriter, r *http.Request) {
		if requireEditor(w, r) {
			updateType(w, r, db)
		}
	})
	mux.HandleFunc("DELETE /api/v1/catalogos/tipos/{id}", func(w http.ResponseWriter, r *http.Request) {
		if requireEditor(w, r) {
			deleteType(w, r, db)
		}
	})
}

type objectDetail struct {
	ID                 int64    `json:"id_objeto"`
	Nombre             *string  `json:"nombre"`
	Tema               *string  `json:"tema"`
	PrimerAutor        *string  `json:"primer_autor"`
	SegundoAutor       *string  `json:"segundo_autor"`
	TercerAutor        *string  `json:"tercer_autor"`
	PrimaPrincipal     *string  `json:"prima_principal"`
	PrimaSecundaria    *string  `json:"prima_secundaria"`
	PrimaTerciaria     *string  `json:"prima_terciaria"`
	TecnicaPrincipal   *string  `json:"tecnica_principal"`
	TecnicaSecundaria  *string  `json:"tecnica_secundaria"`
	TecnicaTerciaria   *string  `json:"tecnica_terciaria"`
	Inscripcion        *string  `json:"inscripcion"`
	Epoca              *string  `json:"epoca"`
	Origen             *string  `json:"origen"`
	LargoAlto          *float64 `json:"largo_alto"`
	Ancho              *float64 `json:"ancho"`
	Espesor            *float64 `json:"espesor"`
	Diametro           *float64 `json:"diametro"`
	Descripcion        *string  `json:"descripcion"`
	Anotacion          *string  `json:"anotacion"`
	CalidadImagen      *string  `json:"calidad_imagen"`
	UbicacionImagen    *string  `json:"ubicacion_imagen"`
	InventarioAnterior *string  `json:"inventario_anterior"`
	FolioRealImagen    *string  `json:"folio_real_imagen"`
	TipoID             *int64   `json:"id_tipo"`
	UbicacionID        *int64   `json:"id_ubicacion"`
	AdquisicionID      *int64   `json:"id_adquisicion"`
}

func RegisterObjectWrites(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("POST /api/v1/objetos", func(w http.ResponseWriter, r *http.Request) {
		if !requireEditor(w, r) {
			return
		}
		session, _ := auth.CurrentSession(r)
		createObject(w, r, db, session.UserID)
	})
	mux.HandleFunc("PUT /api/v1/objetos/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !requireEditor(w, r) {
			return
		}
		session, _ := auth.CurrentSession(r)
		updateObject(w, r, db, session.UserID)
	})
	mux.HandleFunc("DELETE /api/v1/objetos/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !requireEditor(w, r) {
			return
		}
		deleteObject(w, r, db)
	})
}

func requireEditor(w http.ResponseWriter, r *http.Request) bool {
	session, ok := auth.CurrentSession(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "Se requiere una sesión activa")
		return false
	}
	if session.RoleKey != "edicion" && session.RoleKey != "administrador" {
		writeError(w, http.StatusForbidden, "forbidden", "No tienes permisos para modificar objetos")
		return false
	}
	return true
}

func decodeRequest(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "El cuerpo JSON no es válido")
		return false
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid_request", "El cuerpo debe contener un solo objeto JSON")
		return false
	}
	return true
}

func getObject(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid_object_id", "El identificador del objeto no es válido")
		return
	}

	var item objectDetail
	var textValues [20]sql.NullString
	var numbers [4]sql.NullFloat64
	var ids [3]sql.NullInt64
	err = db.QueryRowContext(r.Context(), `
SELECT id_objeto, nombre, tema, primer_autor, segundo_autor, tercer_autor,
       prima_principal, prima_secundaria, prima_terciaria,
       tecnica_principal, tecnica_secundaria, tecnica_terciaria,
       inscripcion, epoca, origen, descripcion, anotacion, calidad_imagen,
       ubicacion_imagen, inventario_anterior, folio_real_imagen,
       largo_alto, ancho, espesor, diametro, id_tipo, id_ubicacion, id_adquisicion
FROM objeto WHERE id_objeto = $1 AND deleted_at IS NULL`, id).Scan(
		&item.ID,
		&textValues[0], &textValues[1], &textValues[2], &textValues[3], &textValues[4],
		&textValues[5], &textValues[6], &textValues[7], &textValues[8], &textValues[9],
		&textValues[10], &textValues[11], &textValues[12], &textValues[13], &textValues[14],
		&textValues[15], &textValues[16], &textValues[17], &textValues[18], &textValues[19],
		&numbers[0], &numbers[1], &numbers[2], &numbers[3],
		&ids[0], &ids[1], &ids[2],
	)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "object_not_found", "El objeto no existe")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar el objeto")
		return
	}

	textTargets := []**string{
		&item.Nombre, &item.Tema, &item.PrimerAutor, &item.SegundoAutor, &item.TercerAutor,
		&item.PrimaPrincipal, &item.PrimaSecundaria, &item.PrimaTerciaria,
		&item.TecnicaPrincipal, &item.TecnicaSecundaria, &item.TecnicaTerciaria,
		&item.Inscripcion, &item.Epoca, &item.Origen, &item.Descripcion, &item.Anotacion,
		&item.CalidadImagen, &item.UbicacionImagen, &item.InventarioAnterior, &item.FolioRealImagen,
	}
	for i, value := range textValues {
		*textTargets[i] = stringPointer(value)
	}
	item.LargoAlto = float64Pointer(numbers[0])
	item.Ancho = float64Pointer(numbers[1])
	item.Espesor = float64Pointer(numbers[2])
	item.Diametro = float64Pointer(numbers[3])
	item.TipoID = int64Pointer(ids[0])
	item.UbicacionID = int64Pointer(ids[1])
	item.AdquisicionID = int64Pointer(ids[2])
	writeJSON(w, http.StatusOK, map[string]any{"data": item})
}

type objectInput struct {
	Nombre             *string  `json:"nombre"`
	Tema               *string  `json:"tema"`
	PrimerAutor        *string  `json:"primer_autor"`
	SegundoAutor       *string  `json:"segundo_autor"`
	TercerAutor        *string  `json:"tercer_autor"`
	PrimaPrincipal     *string  `json:"prima_principal"`
	PrimaSecundaria    *string  `json:"prima_secundaria"`
	PrimaTerciaria     *string  `json:"prima_terciaria"`
	TecnicaPrincipal   *string  `json:"tecnica_principal"`
	TecnicaSecundaria  *string  `json:"tecnica_secundaria"`
	TecnicaTerciaria   *string  `json:"tecnica_terciaria"`
	Inscripcion        *string  `json:"inscripcion"`
	Epoca              *string  `json:"epoca"`
	Origen             *string  `json:"origen"`
	LargoAlto          *float64 `json:"largo_alto"`
	Ancho              *float64 `json:"ancho"`
	Espesor            *float64 `json:"espesor"`
	Diametro           *float64 `json:"diametro"`
	Descripcion        *string  `json:"descripcion"`
	Anotacion          *string  `json:"anotacion"`
	CalidadImagen      *string  `json:"calidad_imagen"`
	UbicacionImagen    *string  `json:"ubicacion_imagen"`
	InventarioAnterior *string  `json:"inventario_anterior"`
	FolioRealImagen    *string  `json:"folio_real_imagen"`
	TipoID             *int64   `json:"id_tipo"`
	UbicacionID        *int64   `json:"id_ubicacion"`
	AdquisicionID      *int64   `json:"id_adquisicion"`
}

func (input objectInput) values() []any {
	return []any{
		input.Nombre, input.Tema, input.PrimerAutor, input.SegundoAutor, input.TercerAutor,
		input.PrimaPrincipal, input.PrimaSecundaria, input.PrimaTerciaria,
		input.TecnicaPrincipal, input.TecnicaSecundaria, input.TecnicaTerciaria,
		input.Inscripcion, input.Epoca, input.Origen, input.LargoAlto, input.Ancho,
		input.Espesor, input.Diametro, input.Descripcion, input.Anotacion,
		input.CalidadImagen, input.UbicacionImagen, input.InventarioAnterior,
		input.FolioRealImagen, input.TipoID, input.UbicacionID, input.AdquisicionID,
	}
}

func validateObjectInput(w http.ResponseWriter, input objectInput) bool {
	if input.Nombre == nil || strings.TrimSpace(*input.Nombre) == "" {
		writeError(w, http.StatusBadRequest, "invalid_nombre", "El nombre del objeto es obligatorio")
		return false
	}
	if input.Nombre != nil && len(strings.TrimSpace(*input.Nombre)) > 150 {
		writeError(w, http.StatusBadRequest, "invalid_nombre", "nombre no puede superar 150 caracteres")
		return false
	}
	for _, value := range []*float64{input.LargoAlto, input.Ancho, input.Espesor, input.Diametro} {
		if value != nil && (*value < 0 || *value > 99999999.99) {
			writeError(w, http.StatusBadRequest, "invalid_dimension", "Las dimensiones deben ser positivas y tener como máximo 8 enteros y 2 decimales")
			return false
		}
	}
	for _, value := range []*int64{input.TipoID, input.UbicacionID, input.AdquisicionID} {
		if value != nil && *value < 1 {
			writeError(w, http.StatusBadRequest, "invalid_reference", "Los identificadores de catálogo deben ser positivos")
			return false
		}
	}
	return true
}

func createObject(w http.ResponseWriter, r *http.Request, db *sql.DB, userID int64) {
	var input objectInput
	if !decodeRequest(w, r, &input) || !validateObjectInput(w, input) {
		return
	}

	// La ubicación cambia únicamente mediante un movimiento para que siempre
	// exista un registro de trayectoria asociado al cambio.
	var currentLocation sql.NullInt64
	if err := db.QueryRowContext(r.Context(),
		"SELECT id_ubicacion FROM objeto WHERE id_objeto = $1 AND deleted_at IS NULL", id,
	).Scan(&currentLocation); errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, "object_not_found", "El objeto no existe")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible consultar la ubicación actual")
		return
	}
	locationChanged := (input.UbicacionID == nil && currentLocation.Valid) ||
		(input.UbicacionID != nil && (!currentLocation.Valid || *input.UbicacionID != currentLocation.Int64))
	if locationChanged {
		writeError(w, http.StatusConflict, "movement_required", "Para cambiar la ubicación registra un movimiento en el módulo Trayectorias y movimientos")
		return
	}

	values := input.values()
	columns := []string{"nombre", "tema", "primer_autor", "segundo_autor", "tercer_autor", "prima_principal", "prima_secundaria", "prima_terciaria", "tecnica_principal", "tecnica_secundaria", "tecnica_terciaria", "inscripcion", "epoca", "origen", "largo_alto", "ancho", "espesor", "diametro", "descripcion", "anotacion", "calidad_imagen", "ubicacion_imagen", "inventario_anterior", "folio_real_imagen", "id_tipo", "id_ubicacion", "id_adquisicion"}
	columns = append(columns, "created_at", "updated_at", "created_by", "updated_by")
	placeholders := make([]string, len(values)+4)
	for i := range values {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}
	placeholders[len(values)] = "NOW()"
	placeholders[len(values)+1] = "NOW()"
	placeholders[len(values)+2] = fmt.Sprintf("$%d", len(values)+1)
	placeholders[len(values)+3] = fmt.Sprintf("$%d", len(values)+1)
	query := "INSERT INTO objeto (" + strings.Join(columns, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ") RETURNING id_objeto"
	values = append(values, userID)
	var id int64
	if err := db.QueryRowContext(r.Context(), query, values...).Scan(&id); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_object", "No fue posible guardar el objeto; revisa sus referencias y valores")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{"id_objeto": id}})
}

func updateObject(w http.ResponseWriter, r *http.Request, db *sql.DB, userID int64) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid_object_id", "El identificador del objeto no es válido")
		return
	}
	var input objectInput
	if !decodeRequest(w, r, &input) || !validateObjectInput(w, input) {
		return
	}
	values := input.values()
	columns := []string{"nombre", "tema", "primer_autor", "segundo_autor", "tercer_autor", "prima_principal", "prima_secundaria", "prima_terciaria", "tecnica_principal", "tecnica_secundaria", "tecnica_terciaria", "inscripcion", "epoca", "origen", "largo_alto", "ancho", "espesor", "diametro", "descripcion", "anotacion", "calidad_imagen", "ubicacion_imagen", "inventario_anterior", "folio_real_imagen", "id_tipo", "id_ubicacion", "id_adquisicion"}
	assignments := make([]string, len(columns))
	for i, column := range columns {
		assignments[i] = fmt.Sprintf("%s = $%d", column, i+1)
	}
	values = append(values, id, userID)
	result, err := db.ExecContext(r.Context(), "UPDATE objeto SET "+strings.Join(assignments, ", ")+", updated_at = NOW(), updated_by = $29 WHERE id_objeto = $28 AND deleted_at IS NULL", values...)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_object", "No fue posible actualizar el objeto; revisa sus referencias y valores")
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible confirmar la actualización")
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "object_not_found", "El objeto no existe")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id_objeto": id}})
}

func deleteObject(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid_object_id", "El identificador del objeto no es válido")
		return
	}
	session, ok := auth.CurrentSession(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "Se requiere una sesión activa")
		return
	}
	result, err := db.ExecContext(r.Context(), "UPDATE objeto SET deleted_at = NOW(), deleted_by = $2, updated_at = NOW(), updated_by = $2 WHERE id_objeto = $1 AND deleted_at IS NULL", id, session.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible dar de baja el objeto")
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible confirmar la baja del objeto")
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "object_not_found", "El objeto no existe o ya fue dado de baja")
		return
	}
	w.WriteHeader(http.StatusNoContent)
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

	conditions := []string{"o.deleted_at IS NULL"}
	args := make([]any, 0, 3)
	if query != "" {
		args = append(args, "%"+query+"%")
		p := fmt.Sprintf("$%d", len(args))
		conditions = append(conditions, "(o.id_objeto::text ILIKE "+p+" OR o.nombre ILIKE "+p+" OR o.tema ILIKE "+p+" OR o.primer_autor ILIKE "+p+" OR o.segundo_autor ILIKE "+p+" OR o.tercer_autor ILIKE "+p+" OR o.epoca ILIKE "+p+")")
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

type typeInput struct {
	Nombre string `json:"nombre"`
}

func parseTypeID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid_type_id", "El identificador del tipo no es válido")
		return 0, false
	}
	return id, true
}

func validateTypeName(w http.ResponseWriter, name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "invalid_type_name", "El nombre del tipo es obligatorio")
		return "", false
	}
	if len([]rune(name)) > 100 {
		writeError(w, http.StatusBadRequest, "invalid_type_name", "El nombre del tipo no puede superar 100 caracteres")
		return "", false
	}
	return name, true
}

func createType(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	var input typeInput
	if !decodeRequest(w, r, &input) {
		return
	}
	name, ok := validateTypeName(w, input.Nombre)
	if !ok {
		return
	}
	var exists bool
	if err := db.QueryRowContext(r.Context(), "SELECT EXISTS (SELECT 1 FROM tipo WHERE LOWER(BTRIM(nombre)) = LOWER($1))", name).Scan(&exists); err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible validar el nombre del tipo")
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "duplicate_type", "Ya existe un tipo con ese nombre")
		return
	}
	var id int64
	if err := db.QueryRowContext(r.Context(), "INSERT INTO tipo (nombre) VALUES ($1) RETURNING id_tipo", name).Scan(&id); err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible crear el tipo")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{"id_tipo": id, "nombre": name}})
}

func updateType(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	id, ok := parseTypeID(w, r)
	if !ok {
		return
	}
	var input typeInput
	if !decodeRequest(w, r, &input) {
		return
	}
	name, ok := validateTypeName(w, input.Nombre)
	if !ok {
		return
	}
	var exists bool
	if err := db.QueryRowContext(r.Context(), "SELECT EXISTS (SELECT 1 FROM tipo WHERE LOWER(BTRIM(nombre)) = LOWER($1) AND id_tipo <> $2)", name, id).Scan(&exists); err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible validar el nombre del tipo")
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "duplicate_type", "Ya existe otro tipo con ese nombre")
		return
	}
	result, err := db.ExecContext(r.Context(), "UPDATE tipo SET nombre = $1 WHERE id_tipo = $2", name, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible actualizar el tipo")
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible confirmar la actualización")
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "type_not_found", "El tipo no existe")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id_tipo": id, "nombre": name}})
}

func deleteType(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	id, ok := parseTypeID(w, r)
	if !ok {
		return
	}
	result, err := db.ExecContext(r.Context(), "DELETE FROM tipo WHERE id_tipo = $1", id)
	if err != nil {
		// La llave foránea impide borrar tipos que ya están asignados a objetos.
		writeError(w, http.StatusConflict, "type_in_use", "No se puede eliminar este tipo porque está asignado a uno o más objetos")
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database_error", "No fue posible confirmar la eliminación")
		return
	}
	if affected == 0 {
		writeError(w, http.StatusNotFound, "type_not_found", "El tipo no existe")
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
