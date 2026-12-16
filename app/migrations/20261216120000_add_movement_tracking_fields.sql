-- +goose Up
-- Extend the legacy trajectory records with structured movement information.
-- Existing fecha_inicio, fecha_termino and destino values remain untouched.
ALTER TABLE trayectoria
    ADD COLUMN fecha_movimiento DATE,
    ADD COLUMN ubicacion_origen_id INTEGER REFERENCES ubicacion (id_ubicacion),
    ADD COLUMN ubicacion_destino_id INTEGER REFERENCES ubicacion (id_ubicacion),
    ADD COLUMN responsable VARCHAR(180),
    ADD COLUMN motivo VARCHAR(500),
    ADD COLUMN observaciones TEXT,
    ADD COLUMN created_at TIMESTAMPTZ,
    ADD COLUMN updated_at TIMESTAMPTZ,
    ADD COLUMN created_by INTEGER REFERENCES usuario (id_usuario),
    ADD COLUMN updated_by INTEGER REFERENCES usuario (id_usuario);

CREATE INDEX idx_trayectoria_fecha_movimiento
    ON trayectoria (fecha_movimiento DESC, id_trayectoria DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_trayectoria_fecha_movimiento;

ALTER TABLE trayectoria
    DROP COLUMN IF EXISTS updated_by,
    DROP COLUMN IF EXISTS created_by,
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS created_at,
    DROP COLUMN IF EXISTS observaciones,
    DROP COLUMN IF EXISTS motivo,
    DROP COLUMN IF EXISTS responsable,
    DROP COLUMN IF EXISTS ubicacion_destino_id,
    DROP COLUMN IF EXISTS ubicacion_origen_id,
    DROP COLUMN IF EXISTS fecha_movimiento;
