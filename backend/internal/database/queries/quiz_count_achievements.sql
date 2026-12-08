-- Keep the qualifying-submission condition identical in every query here.

-- name: CreateQuizCountAchievement :exec
INSERT INTO quiz_count_achievements (achievement_id, required_count, min_score_percentage)
VALUES (@achievement_id::text, @required_count::int, @min_score_percentage::int);

-- name: UpdateQuizCountAchievementCriteria :exec
UPDATE quiz_count_achievements
SET required_count = @required_count::int,
    min_score_percentage = @min_score_percentage::int
WHERE achievement_id = @achievement_id::char(28);

-- name: CreateQuizCountAchievementQuizzes :exec
INSERT INTO quiz_count_achievement_quizzes (achievement_id, quiz_id, sort_order)
SELECT @achievement_id::text, q.quiz_id, (q.ord - 1)::int
FROM unnest(@quiz_ids::text[]) WITH ORDINALITY AS q(quiz_id, ord);

-- name: DeleteQuizCountAchievementQuizzes :exec
DELETE FROM quiz_count_achievement_quizzes
WHERE achievement_id = @achievement_id::char(28);

-- name: GetQuizCountAchievementQuizzes :many
SELECT achievement_id, quiz_id, sort_order
FROM quiz_count_achievement_quizzes
WHERE achievement_id = ANY(@achievement_ids::char(28)[])
ORDER BY achievement_id, sort_order;

-- name: GetQuizCountAchievementIDsByQuizID :many
SELECT achievement_id
FROM quiz_count_achievement_quizzes
WHERE quiz_id = @quiz_id::char(28);

-- name: GetQuizCountAchievementIDsByChallengeID :many
SELECT DISTINCT qcq.achievement_id
FROM quiz_count_achievement_quizzes qcq
INNER JOIN quizzes q ON q.id = qcq.quiz_id
WHERE q.challenge_id = @challenge_id::char(28);

-- name: CountQuizzesInProject :one
SELECT COUNT(*)
FROM quizzes
WHERE id = ANY(@quiz_ids::char(28)[])
    AND project_id = @project_id::char(28);

-- name: LockUserQuizCountAwards :exec
-- Serializes a user's quiz count checks until the transaction ends.
SELECT pg_advisory_xact_lock(hashtextextended('quiz_count:' || @user_id::text, 0));

-- name: GetQuizCountAchievementsMetForUser :many
SELECT qca.achievement_id
FROM quiz_count_achievements qca
INNER JOIN achievements a ON a.id = qca.achievement_id
CROSS JOIN LATERAL (
    SELECT
        COUNT(*) AS list_size,
        COUNT(*) FILTER (WHERE EXISTS (
            SELECT 1
            FROM quiz_submissions qs
            WHERE qs.user_id = @user_id::char(28)
                AND qs.quiz_id = qcq.quiz_id
                AND qs.completed_at IS NOT NULL
                AND NOT qs.auto_submitted
                AND (qca.min_score_percentage = 0
                    OR qs.max_score = 0
                    OR (qs.score IS NOT NULL AND qs.max_score IS NOT NULL
                        AND qs.score * 100 >= qca.min_score_percentage * qs.max_score))
        )) AS passed
    FROM quiz_count_achievement_quizzes qcq
    WHERE qcq.achievement_id = qca.achievement_id
) c
WHERE qca.achievement_id = ANY(@achievement_ids::char(28)[])
    AND (a.awardable_from IS NULL OR a.awardable_from <= now())
    AND LEAST(qca.required_count, c.list_size) > 0
    AND c.passed >= LEAST(qca.required_count, c.list_size);

-- name: GetUserQuizCountPassedQuizzes :many
SELECT k.user_id::char(28) AS user_id, qcq.achievement_id, qcq.quiz_id
FROM (
    SELECT unnest(@user_ids::char(28)[]) AS user_id, unnest(@achievement_ids::char(28)[]) AS achievement_id
) k
INNER JOIN quiz_count_achievements qca ON qca.achievement_id = k.achievement_id
INNER JOIN quiz_count_achievement_quizzes qcq ON qcq.achievement_id = qca.achievement_id
WHERE EXISTS (
    SELECT 1
    FROM quiz_submissions qs
    WHERE qs.user_id = k.user_id
        AND qs.quiz_id = qcq.quiz_id
        AND qs.completed_at IS NOT NULL
        AND NOT qs.auto_submitted
        AND (qca.min_score_percentage = 0
            OR qs.max_score = 0
            OR (qs.score IS NOT NULL AND qs.max_score IS NOT NULL
                AND qs.score * 100 >= qca.min_score_percentage * qs.max_score))
)
ORDER BY qcq.achievement_id, qcq.sort_order;

-- name: GetUsersWithUnclaimedQuizCountAchievement :many
WITH ach AS (
    SELECT
        qca.achievement_id,
        qca.min_score_percentage,
        LEAST(qca.required_count, (
            SELECT COUNT(*)
            FROM quiz_count_achievement_quizzes qcq
            WHERE qcq.achievement_id = qca.achievement_id
        )) AS needed
    FROM quiz_count_achievements qca
    INNER JOIN achievements a ON a.id = qca.achievement_id
    WHERE qca.achievement_id = @achievement_id::char(28)
        AND a.project_id = @project_id::char(28)
)
SELECT qs.user_id
FROM ach
INNER JOIN quiz_count_achievement_quizzes qcq ON qcq.achievement_id = ach.achievement_id
INNER JOIN quiz_submissions qs ON qs.quiz_id = qcq.quiz_id
WHERE ach.needed > 0
    AND qs.completed_at IS NOT NULL
    AND NOT qs.auto_submitted
    AND (ach.min_score_percentage = 0
        OR qs.max_score = 0
        OR (qs.score IS NOT NULL AND qs.max_score IS NOT NULL
            AND qs.score * 100 >= ach.min_score_percentage * qs.max_score))
    AND NOT EXISTS (
        SELECT 1
        FROM user_achievements ua
        WHERE ua.user_id = qs.user_id
            AND ua.achievement_id = ach.achievement_id
    )
GROUP BY qs.user_id, ach.needed
HAVING COUNT(DISTINCT qs.quiz_id) >= ach.needed;
