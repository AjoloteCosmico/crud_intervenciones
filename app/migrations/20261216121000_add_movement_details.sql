-- +goose Up
-- Extiende trayectoria sin eliminar ni sobrescribir los datos históricos existentes.
ALTER TABLE trayectoria
    ADD COLUMN fecha_movimiento DATE,
    ADD COLUMN ubicacion_origen_id INTEGER REFERENCES ubicacion (id_ubicacion),
    ADD COLUMN ubicacion_destino_id INTEGER REFERENCES ubicacion (id_ubicacion),
    ADD COLUMN responsable VARCHAR(180),
    ADD COLUMN motivo VARCHAR(500),
    ADD COLUMN observaciones TEXT,
    ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN created_by INTEGER REFERENCES usuario (id_usuario),
    ADD COLUMN updated_by INTEGER REFERENCES usuario (id_usuario);

-- Conserva la fecha que ya existía en los registros anteriores.
UPDATE trayectoria
SET fecha_movimiento = COALESCE(fecha_termino, fecha_inicio)
WHERE fecha_movimiento IS NULL;

CREATE INDEX idx_trayectoria_fecha_movimiento
    ON trayectoria (fecha_movimiento DESC, id_trayectoria DESC);
CREATE INDEX idx_trayectoria_ubicacion_destino
    ON trayectoria (ubicacion_destino_id);

-- +goose Down
DROP INDEX IF EXISTS idx_trayectoria_ubicacion_destino;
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
