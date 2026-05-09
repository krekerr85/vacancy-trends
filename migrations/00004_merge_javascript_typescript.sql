-- +goose Up
-- +goose StatementBegin
-- Merge TypeScript into JavaScript (single category: JS / ECMAScript stack).
DO $$
DECLARE
    js_id INT;
    ts_id INT;
BEGIN
    SELECT id INTO js_id FROM languages WHERE code = 'javascript';
    SELECT id INTO ts_id FROM languages WHERE code = 'typescript';
    IF ts_id IS NULL THEN
        RETURN;
    END IF;
    IF js_id IS NULL THEN
        RAISE EXCEPTION 'javascript language row missing';
    END IF;

    DELETE FROM vacancy_languages AS vl
    USING vacancy_languages AS vl_js
    WHERE vl.language_id = ts_id
      AND vl_js.vacancy_id = vl.vacancy_id
      AND vl_js.language_id = js_id;

    UPDATE vacancy_languages SET language_id = js_id WHERE language_id = ts_id;

    DELETE FROM daily_language_counts WHERE language_id = ts_id;
    DELETE FROM daily_salary_stats WHERE language_id = ts_id;
    DELETE FROM daily_geo_stats WHERE language_id = ts_id;
    DELETE FROM daily_skills_stats WHERE language_id = ts_id;
    DELETE FROM daily_employment_stats WHERE language_id = ts_id;
    DELETE FROM daily_employer_stats WHERE language_id = ts_id;

    DELETE FROM languages WHERE id = ts_id;

    UPDATE languages
    SET display_name = 'JavaScript',
        search_query = '("javascript" OR "typescript" OR "node.js" OR "nodejs" OR "angular" OR "nestjs")'
    WHERE id = js_id;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Best-effort: restore TypeScript row (vacancy links are not split back).
INSERT INTO languages (code, display_name, search_query)
VALUES ('typescript', 'TypeScript', '("typescript" OR "angular" OR "nestjs")')
ON CONFLICT (code) DO NOTHING;

UPDATE languages
SET search_query = '("javascript" OR "node.js" OR "nodejs")',
    display_name = 'JavaScript'
WHERE code = 'javascript';
-- +goose StatementEnd
