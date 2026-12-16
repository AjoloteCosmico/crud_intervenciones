-- +goose Up
-- Object lifecycle and audit metadata. A baja is logical: trajectory and
-- related records remain available for historical traceability.
ALTER TABLE objeto
    ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN created_by INTEGER REFERENCES usuario (id_usuario),
    ADD COLUMN updated_by INTEGER REFERENCES usuario (id_usuario),
    ADD COLUMN deleted_at TIMESTAMPTZ,
    ADD COLUMN deleted_by INTEGER REFERENCES usuario (id_usuario);

CREATE INDEX idx_objeto_active ON objeto (id_objeto) WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_objeto_active;

ALTER TABLE objeto
    DROP COLUMN IF EXISTS deleted_by,
    DROP COLUMN IF EXISTS deleted_at,
    DROP COLUMN IF EXISTS updated_by,
    DROP COLUMN IF EXISTS created_by,
    DROP COLUMN IF EXISTS updated_at,
    DROP COLUMN IF EXISTS created_at;
