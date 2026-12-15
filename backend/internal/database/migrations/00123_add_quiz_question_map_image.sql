-- +goose Up
-- +goose StatementBegin

-- The map gets a column of its own, so image_url means the same thing on every
-- question type: the image shown above the question text. Until now a MAP_PIN
-- question's image_url was the map itself, which left it no way to show a
-- header image — the photo the question asks about — above the map.
ALTER TABLE quiz_questions ADD COLUMN IF NOT EXISTS map_image_url VARCHAR(500);

-- Move the existing maps across. Narrow enough to be a no-op on a second run,
-- and on a MAP_PIN question that has since been given a header image.
UPDATE quiz_questions
SET map_image_url = image_url,
    image_url = NULL
WHERE question_type = 'MAP_PIN'
  AND map_image_url IS NULL
  AND image_url IS NOT NULL;

-- Gated like every other map_* column: only a MAP_PIN question has a map. It
-- stays nullable there — a map question with no map yet is rejected by the
-- admin editor, not by the database, the same as before this column existed.
ALTER TABLE quiz_questions
DROP CONSTRAINT IF EXISTS quiz_questions_map_pin_check;

ALTER TABLE quiz_questions
ADD CONSTRAINT quiz_questions_map_pin_check
CHECK (COALESCE(
    CASE
        WHEN question_type <> 'MAP_PIN' THEN
            map_scoring_mode IS NULL
            AND map_width IS NULL
            AND map_height IS NULL
            AND map_target IS NULL
            AND map_full_points_radius IS NULL
            AND map_zero_points_radius IS NULL
            AND map_polygon IS NULL
            AND map_image_url IS NULL
        WHEN map_scoring_mode = 'POINT_RADIUS' THEN
            map_width > 0
            AND map_height > 0
            AND points > 0
            AND NOT betting_enabled
            AND map_target[0] BETWEEN 0 AND map_width
            AND map_target[1] BETWEEN 0 AND map_height
            AND map_target[0] = trunc(map_target[0])
            AND map_target[1] = trunc(map_target[1])
            AND map_full_points_radius >= 0
            AND map_zero_points_radius > map_full_points_radius
            AND map_polygon IS NULL
        WHEN map_scoring_mode = 'POLYGON' THEN
            map_width > 0
            AND map_height > 0
            AND points > 0
            AND NOT betting_enabled
            AND cardinality(map_polygon) BETWEEN 3 AND 100
            AND map_target IS NULL
            AND map_full_points_radius IS NULL
            AND map_zero_points_radius IS NULL
        ELSE false
    END,
    false
));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- The map goes back into image_url, overwriting any header image added since:
-- a map question without its map is unanswerable, a header image is not.
UPDATE quiz_questions
SET image_url = map_image_url
WHERE question_type = 'MAP_PIN'
  AND map_image_url IS NOT NULL;

ALTER TABLE quiz_questions
DROP CONSTRAINT IF EXISTS quiz_questions_map_pin_check;

ALTER TABLE quiz_questions
ADD CONSTRAINT quiz_questions_map_pin_check
CHECK (COALESCE(
    CASE
        WHEN question_type <> 'MAP_PIN' THEN
            map_scoring_mode IS NULL
            AND map_width IS NULL
            AND map_height IS NULL
            AND map_target IS NULL
            AND map_full_points_radius IS NULL
            AND map_zero_points_radius IS NULL
            AND map_polygon IS NULL
        WHEN map_scoring_mode = 'POINT_RADIUS' THEN
            map_width > 0
            AND map_height > 0
            AND points > 0
            AND NOT betting_enabled
            AND map_target[0] BETWEEN 0 AND map_width
            AND map_target[1] BETWEEN 0 AND map_height
            AND map_target[0] = trunc(map_target[0])
            AND map_target[1] = trunc(map_target[1])
            AND map_full_points_radius >= 0
            AND map_zero_points_radius > map_full_points_radius
            AND map_polygon IS NULL
        WHEN map_scoring_mode = 'POLYGON' THEN
            map_width > 0
            AND map_height > 0
            AND points > 0
            AND NOT betting_enabled
            AND cardinality(map_polygon) BETWEEN 3 AND 100
            AND map_target IS NULL
            AND map_full_points_radius IS NULL
            AND map_zero_points_radius IS NULL
        ELSE false
    END,
    false
));

ALTER TABLE quiz_questions DROP COLUMN IF EXISTS map_image_url;

-- +goose StatementEnd
