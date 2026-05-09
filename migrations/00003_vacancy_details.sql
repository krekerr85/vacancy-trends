-- +goose Up
-- +goose StatementBegin
ALTER TABLE vacancies
    ADD COLUMN IF NOT EXISTS url TEXT,
    ADD COLUMN IF NOT EXISTS company_name TEXT,
    ADD COLUMN IF NOT EXISTS location TEXT,
    ADD COLUMN IF NOT EXISTS description TEXT,
    ADD COLUMN IF NOT EXISTS conditions TEXT;

CREATE INDEX IF NOT EXISTS idx_vacancies_source_published_at
    ON vacancies (source, published_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_vacancies_source_published_at;
ALTER TABLE vacancies
    DROP COLUMN IF EXISTS conditions,
    DROP COLUMN IF EXISTS description,
    DROP COLUMN IF EXISTS location,
    DROP COLUMN IF EXISTS company_name,
    DROP COLUMN IF EXISTS url;
-- +goose StatementEnd
