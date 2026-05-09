-- +goose Up
-- +goose StatementBegin
ALTER TABLE vacancies
    ADD COLUMN IF NOT EXISTS last_seen_open_fetch_at TIMESTAMPTZ;

COMMENT ON COLUMN vacancies.last_seen_open_fetch_at IS 'When this vacancy last appeared in external fetcher search results (UTC); NULL = never tracked or legacy row';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE vacancies DROP COLUMN IF EXISTS last_seen_open_fetch_at;
-- +goose StatementEnd
