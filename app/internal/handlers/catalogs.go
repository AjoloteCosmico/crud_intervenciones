package handlers

import (
	"database/sql"
	"net/http"
	"strings"
)

type locationItem struct {
	ID         int64   `json:"id_ubicacion"`
	Sala       string  `json:"sala"`
	Rack       string  `json:"rack"`
	Contenedor string  `json:"contenedor"`
	Charola    string  `json:"charola"`
	Almacen    string  `json:"almacen"`
	Caja       string  `json:"caja"`
	Nombre     string  `json:"nombre"`
}

func RegisterCatalogs(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("/api/v1/catalogos/ubicaciones", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Método no permitido")
			return
		}
		listLocations(w, r, db)
	})
	mux.HandleFunc("/api/v1/catalogos/adquisiciones", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Método no permitido")
			return
		}
		listAcquisitions(w, r, db)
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
		ID     int64   `json:"id_adquisicion"`
		Nombre string  `json:"nombre"`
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
