-- +goose Up
-- +goose StatementBegin

CREATE TABLE languages (
    id SERIAL PRIMARY KEY,
    code TEXT UNIQUE NOT NULL,
    display_name TEXT NOT NULL,
    search_query TEXT NOT NULL
);

CREATE TABLE areas (
    id INT PRIMARY KEY,
    name TEXT NOT NULL,
    parent_id INT REFERENCES areas(id)
);

CREATE TABLE employers (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL,
    url TEXT,
    trusted BOOLEAN DEFAULT FALSE
);

CREATE TABLE vacancies (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL,
    employer_id BIGINT REFERENCES employers(id),
    area_id INT REFERENCES areas(id),
    experience TEXT,
    employment TEXT,
    schedule TEXT,
    salary_from NUMERIC,
    salary_to NUMERIC,
    salary_currency TEXT,
    salary_gross BOOLEAN,
    published_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ,
    archived BOOLEAN DEFAULT FALSE,
    raw JSONB NOT NULL DEFAULT '{}',
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_vacancies_published_at ON vacancies (published_at);
CREATE INDEX idx_vacancies_employer ON vacancies (employer_id);
CREATE INDEX idx_vacancies_area ON vacancies (area_id);
CREATE INDEX idx_vacancies_raw ON vacancies USING GIN (raw jsonb_path_ops);

CREATE TABLE vacancy_languages (
    vacancy_id BIGINT NOT NULL REFERENCES vacancies(id) ON DELETE CASCADE,
    language_id INT NOT NULL REFERENCES languages(id),
    PRIMARY KEY (vacancy_id, language_id)
);

CREATE TABLE vacancy_skills (
    vacancy_id BIGINT NOT NULL REFERENCES vacancies(id) ON DELETE CASCADE,
    skill TEXT NOT NULL,
    PRIMARY KEY (vacancy_id, skill)
);

CREATE TABLE vacancy_snapshots (
    vacancy_id BIGINT NOT NULL REFERENCES vacancies(id) ON DELETE CASCADE,
    snapshot_date DATE NOT NULL,
    status TEXT,
    salary_rub_avg NUMERIC,
    PRIMARY KEY (vacancy_id, snapshot_date)
);

CREATE INDEX idx_snapshots_date ON vacancy_snapshots (snapshot_date);

CREATE TABLE currency_rates (
    rate_date DATE NOT NULL,
    currency TEXT NOT NULL,
    rate_to_rub NUMERIC NOT NULL,
    PRIMARY KEY (rate_date, currency)
);

CREATE TABLE daily_language_counts (
    stat_date DATE NOT NULL,
    language_id INT NOT NULL REFERENCES languages(id),
    total INT NOT NULL DEFAULT 0,
    new_count INT NOT NULL DEFAULT 0,
    closed_count INT NOT NULL DEFAULT 0,
    PRIMARY KEY (stat_date, language_id)
);

CREATE TABLE daily_salary_stats (
    stat_date DATE NOT NULL,
    language_id INT NOT NULL REFERENCES languages(id),
    currency TEXT NOT NULL,
    p25 NUMERIC,
    p50 NUMERIC,
    p75 NUMERIC,
    avg_salary NUMERIC,
    count_with_salary INT NOT NULL DEFAULT 0,
    PRIMARY KEY (stat_date, language_id, currency)
);

CREATE TABLE daily_geo_stats (
    stat_date DATE NOT NULL,
    language_id INT NOT NULL REFERENCES languages(id),
    area_id INT NOT NULL,
    count INT NOT NULL DEFAULT 0,
    PRIMARY KEY (stat_date, language_id, area_id)
);

CREATE TABLE daily_skills_stats (
    stat_date DATE NOT NULL,
    language_id INT NOT NULL REFERENCES languages(id),
    skill TEXT NOT NULL,
    count INT NOT NULL DEFAULT 0,
    PRIMARY KEY (stat_date, language_id, skill)
);

CREATE TABLE daily_employment_stats (
    stat_date DATE NOT NULL,
    language_id INT NOT NULL REFERENCES languages(id),
    experience TEXT NOT NULL DEFAULT '',
    employment TEXT NOT NULL DEFAULT '',
    schedule TEXT NOT NULL DEFAULT '',
    count INT NOT NULL DEFAULT 0,
    PRIMARY KEY (stat_date, language_id, experience, employment, schedule)
);

CREATE INDEX idx_daily_employment_stats_date ON daily_employment_stats (stat_date);

CREATE TABLE daily_employer_stats (
    stat_date DATE NOT NULL,
    language_id INT NOT NULL REFERENCES languages(id),
    employer_id BIGINT NOT NULL,
    count INT NOT NULL DEFAULT 0,
    PRIMARY KEY (stat_date, language_id, employer_id)
);

-- Seed languages
INSERT INTO languages (code, display_name, search_query) VALUES
('go', 'Go', '("golang" OR "go developer" OR "разработчик go")'),
('python', 'Python', '("python" OR "django" OR "fastapi")'),
('javascript', 'JavaScript', '("javascript" OR "typescript" OR "node.js" OR "nodejs" OR "angular" OR "nestjs")'),
('java', 'Java', '("java" OR "spring")'),
('csharp', 'C#', '("c#" OR ".net" OR "aspnet")'),
('cpp', 'C++', '("c++" OR "cpp")'),
('rust', 'Rust', 'rust'),
('kotlin', 'Kotlin', 'kotlin'),
('swift', 'Swift', 'swift'),
('php', 'PHP', 'php'),
('ruby', 'Ruby', '("ruby" OR "rails")'),
('scala', 'Scala', 'scala'),
('elixir', 'Elixir', '("elixir" OR "phoenix")');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS daily_employer_stats;
DROP TABLE IF EXISTS daily_employment_stats;
DROP TABLE IF EXISTS daily_skills_stats;
DROP TABLE IF EXISTS daily_geo_stats;
DROP TABLE IF EXISTS daily_salary_stats;
DROP TABLE IF EXISTS daily_language_counts;
DROP TABLE IF EXISTS currency_rates;
DROP TABLE IF EXISTS vacancy_snapshots;
DROP TABLE IF EXISTS vacancy_skills;
DROP TABLE IF EXISTS vacancy_languages;
DROP TABLE IF EXISTS vacancies;
DROP TABLE IF EXISTS employers;
DROP TABLE IF EXISTS areas;
DROP TABLE IF EXISTS languages;
-- +goose StatementEnd
