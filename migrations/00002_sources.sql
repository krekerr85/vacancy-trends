-- +goose Up
-- +goose StatementBegin
ALTER TABLE vacancies
    ADD COLUMN IF NOT EXISTS source TEXT NOT NULL DEFAULT 'hh',
    ADD COLUMN IF NOT EXISTS external_id TEXT;

UPDATE vacancies
SET external_id = id::text
WHERE external_id IS NULL OR external_id = '';

ALTER TABLE vacancies
    ALTER COLUMN external_id SET NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_vacancies_source_external_id
    ON vacancies (source, external_id);

CREATE INDEX IF NOT EXISTS idx_vacancies_source
    ON vacancies (source);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_vacancies_source;
DROP INDEX IF EXISTS idx_vacancies_source_external_id;
ALTER TABLE vacancies
    DROP COLUMN IF EXISTS external_id,
    DROP COLUMN IF EXISTS source;
-- +goose StatementEnd
