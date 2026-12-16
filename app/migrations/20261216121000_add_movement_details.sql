-- +goose Up
-- Completa el esquema de movimientos de forma compatible con instalaciones
-- donde la migración 20261214140000 ya creó algunas o todas estas columnas.
ALTER TABLE trayectoria
    ADD COLUMN IF NOT EXISTS fecha_movimiento DATE,
    ADD COLUMN IF NOT EXISTS ubicacion_origen_id INTEGER REFERENCES ubicacion (id_ubicacion),
    ADD COLUMN IF NOT EXISTS ubicacion_destino_id INTEGER REFERENCES ubicacion (id_ubicacion),
    ADD COLUMN IF NOT EXISTS responsable VARCHAR(180),
    ADD COLUMN IF NOT EXISTS motivo VARCHAR(500),
    ADD COLUMN IF NOT EXISTS observaciones TEXT,
    ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS created_by INTEGER REFERENCES usuario (id_usuario),
    ADD COLUMN IF NOT EXISTS updated_by INTEGER REFERENCES usuario (id_usuario);

-- Mantiene las fechas y datos históricos; solo completa fechas faltantes.
UPDATE trayectoria
SET fecha_movimiento = COALESCE(fecha_movimiento, fecha_termino, fecha_inicio),
    created_at = COALESCE(created_at, NOW()),
    updated_at = COALESCE(updated_at, created_at, NOW());

ALTER TABLE trayectoria
    ALTER COLUMN created_at SET DEFAULT NOW(),
    ALTER COLUMN created_at SET NOT NULL,
    ALTER COLUMN updated_at SET DEFAULT NOW(),
    ALTER COLUMN updated_at SET NOT NULL;

CREATE INDEX IF NOT EXISTS idx_trayectoria_fecha_movimiento
    ON trayectoria (fecha_movimiento DESC, id_trayectoria DESC);
CREATE INDEX IF NOT EXISTS idx_trayectoria_ubicacion_destino
    ON trayectoria (ubicacion_destino_id);

-- +goose Down
DROP INDEX IF EXISTS idx_trayectoria_ubicacion_destino;
DROP INDEX IF EXISTS idx_trayectoria_fecha_movimiento;

-- No se eliminan columnas: pueden contener datos históricos o haber sido
-- creadas por una migración anterior en instalaciones ya desplegadas.
