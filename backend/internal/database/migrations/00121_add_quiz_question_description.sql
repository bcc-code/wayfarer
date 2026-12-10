-- +goose Up
ALTER TABLE quiz_questions ADD COLUMN IF NOT EXISTS description TEXT;
ALTER TABLE quiz_question_translations ADD COLUMN IF NOT EXISTS description TEXT;

-- +goose Down
ALTER TABLE quiz_question_translations DROP COLUMN IF EXISTS description;
ALTER TABLE quiz_questions DROP COLUMN IF EXISTS description;
