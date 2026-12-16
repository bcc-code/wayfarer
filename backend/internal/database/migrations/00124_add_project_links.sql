-- +goose Up
-- +goose StatementBegin

-- Links shown on a project's front page. Until now the only such link was 
-- hardcoded in the frontend; one row per link lets an
-- admin add them per project, and gives the translation pipeline something to
-- key titles and descriptions to.
CREATE TABLE IF NOT EXISTS project_links (
    id CHAR(28) PRIMARY KEY CHECK (id ~ '^PL[0-9A-Z]{26}$'),
    project_id CHAR(28) NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    url VARCHAR(2048) NOT NULL,
    image_url VARCHAR(500),
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Every read is "the links of one project, in order".
CREATE INDEX IF NOT EXISTS idx_project_links_project
    ON project_links(project_id, sort_order);

-- sort_order is deliberately not unique: reordering can then write the new
-- positions in a single pass, unlike quiz_questions.
CREATE TABLE IF NOT EXISTS project_link_translations (
    project_link_id CHAR(28) NOT NULL REFERENCES project_links(id) ON DELETE CASCADE,
    language_code VARCHAR(10) NOT NULL,
    title VARCHAR(255),
    description TEXT,
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now(),
    PRIMARY KEY (project_link_id, language_code)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS project_link_translations;
DROP TABLE IF EXISTS project_links;

-- +goose StatementEnd
