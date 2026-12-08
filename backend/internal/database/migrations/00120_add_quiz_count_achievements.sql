-- +goose Up
-- +goose StatementBegin

ALTER TABLE achievements DROP CONSTRAINT achievements_achievement_type_check;
ALTER TABLE achievements ADD CONSTRAINT achievements_achievement_type_check
    CHECK (achievement_type IN ('SIMPLE', 'CONTENT', 'STREAK', 'QUIZ', 'QUIZ_COUNT'));

CREATE TABLE quiz_count_achievements (
    achievement_id CHAR(28) PRIMARY KEY REFERENCES achievements(id) ON DELETE CASCADE,
    required_count INT NOT NULL CHECK (required_count >= 1),
    min_score_percentage INT NOT NULL DEFAULT 0 CHECK (min_score_percentage BETWEEN 0 AND 100)
);

CREATE TABLE quiz_count_achievement_quizzes (
    achievement_id CHAR(28) NOT NULL REFERENCES quiz_count_achievements(achievement_id) ON DELETE CASCADE,
    quiz_id CHAR(28) NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    sort_order INT NOT NULL DEFAULT 0,
    PRIMARY KEY (achievement_id, quiz_id)
);

CREATE INDEX idx_quiz_count_achievement_quizzes_quiz ON quiz_count_achievement_quizzes(quiz_id);

CREATE INDEX idx_quiz_submissions_user_quiz_finalized
    ON quiz_submissions (user_id, quiz_id)
    WHERE completed_at IS NOT NULL AND NOT auto_submitted;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Quiz count achievements become SIMPLE (manually awarded) so existing awards
-- and score journal entries survive; their quiz list and threshold are lost.
UPDATE achievements SET achievement_type = 'SIMPLE' WHERE achievement_type = 'QUIZ_COUNT';

DROP INDEX IF EXISTS idx_quiz_submissions_user_quiz_finalized;
DROP TABLE IF EXISTS quiz_count_achievement_quizzes;
DROP TABLE IF EXISTS quiz_count_achievements;

ALTER TABLE achievements DROP CONSTRAINT achievements_achievement_type_check;
ALTER TABLE achievements ADD CONSTRAINT achievements_achievement_type_check
    CHECK (achievement_type IN ('SIMPLE', 'CONTENT', 'STREAK', 'QUIZ'));

-- +goose StatementEnd
