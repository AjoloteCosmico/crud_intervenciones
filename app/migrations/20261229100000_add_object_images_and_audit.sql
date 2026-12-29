-- +goose Up
ALTER TABLE objeto
    ADD COLUMN IF NOT EXISTS imagen_path TEXT;

CREATE TABLE IF NOT EXISTS imagen_auditoria (
    id_imagen_auditoria BIGSERIAL PRIMARY KEY,
    id_objeto BIGINT NOT NULL REFERENCES objeto(id_objeto),
    id_usuario BIGINT NOT NULL REFERENCES usuario(id_usuario),
    ruta_guardada TEXT NOT NULL,
    formato TEXT NOT NULL CHECK (formato IN ('jpeg', 'png', 'webp')),
    ancho_original INTEGER NOT NULL CHECK (ancho_original > 0),
    alto_original INTEGER NOT NULL CHECK (alto_original > 0),
    ancho_guardado INTEGER NOT NULL CHECK (ancho_guardado > 0),
    alto_guardado INTEGER NOT NULL CHECK (alto_guardado > 0),
    bytes_recibidos BIGINT NOT NULL CHECK (bytes_recibidos > 0),
    bytes_guardados BIGINT NOT NULL CHECK (bytes_guardados > 0),
    procesada BOOLEAN NOT NULL DEFAULT FALSE,
    motivo_procesamiento TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_imagen_auditoria_objeto_fecha
    ON imagen_auditoria (id_objeto, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS imagen_auditoria;
ALTER TABLE objeto DROP COLUMN IF EXISTS imagen_path;
