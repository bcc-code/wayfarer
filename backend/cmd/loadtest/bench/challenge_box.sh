#!/bin/bash
# Data for the challenge-accept login spike (k6/challenge-accept-rampspike.js)
# on a box provisioned with ansible/loadtest.yml. Runs ON the box as root,
# after betting_box.sh seed.
#
#   challenge_box.sh reset [ignored]   remove the previous run, then create 8
#                                      QuizChallenges (CL01LOADTESTCHAL...001-008),
#                                      each with a quiz of 2 PREDEFINED questions
#                                      and a pre-made OPEN session that every
#                                      user can access. Stop the server first.
#   challenge_box.sh check             the invariants after a run
#
# Every player accepts challenge 001 (the target); 002-008 only fill the
# challenges list. Opening a quiz challenge with an OPEN session makes the app
# start the quiz (QuizChallenge.vue needsToStartQuiz), so a run also creates
# one submission per player on quiz 001. Every user is enrolled in all 8
# challenges by reset, so the run's enrollInChallenge calls (QR path) are
# idempotent re-enrolls.
set -euo pipefail

PSQL=${PSQL:-"sudo -u postgres psql -d interact"}
PROJECT_ID=PR00000000000000000000000001
ADMIN_USER=US00000000000000000000000001
TARGET_CHALLENGE=CL01LOADTESTCHAL000000000001
TARGET_QUIZ=QZ01LOADTESTCHAL000000000001
TARGET_SESSION=QN01LOADTESTCHAL000000000001
COUNT=8

psql_q() { $PSQL -q -v ON_ERROR_STOP=1 "$@"; }

remove_previous_run() {
    echo "=== removing the previous challenge-accept run ==="
    psql_q <<'SQL'
BEGIN;
CREATE TEMP TABLE lt_quizzes ON COMMIT DROP AS
    SELECT id FROM quizzes WHERE id LIKE 'QZ01LOADTESTCHAL%';
DELETE FROM quiz_responses WHERE submission_id IN (
    SELECT id FROM quiz_submissions WHERE quiz_id IN (SELECT id FROM lt_quizzes));
DELETE FROM quiz_submissions WHERE quiz_id IN (SELECT id FROM lt_quizzes);
DELETE FROM quiz_session_access WHERE session_id IN (
    SELECT id FROM quiz_sessions WHERE quiz_id IN (SELECT id FROM lt_quizzes));
DELETE FROM quiz_sessions WHERE quiz_id IN (SELECT id FROM lt_quizzes);
DELETE FROM quiz_predefined_answers WHERE question_id IN (
    SELECT id FROM quiz_questions WHERE quiz_id IN (SELECT id FROM lt_quizzes));
DELETE FROM quiz_questions WHERE quiz_id IN (SELECT id FROM lt_quizzes);
DELETE FROM quizzes WHERE id IN (SELECT id FROM lt_quizzes);
DELETE FROM user_challenge_enrollments WHERE challenge_id LIKE 'CL01LOADTESTCHAL%';
DELETE FROM challenges WHERE id LIKE 'CL01LOADTESTCHAL%';
COMMIT;
SQL
}

create_fixture() {
    echo "=== creating $COUNT quiz challenges with OPEN sessions ==="
    psql_q -v project_id="'$PROJECT_ID'" -v admin="'$ADMIN_USER'" -v n_max="$COUNT" <<'SQL'
BEGIN;
INSERT INTO challenges (id, project_id, challenge_type, name, description, button_text,
    notification_text, published_at, visible_at, started_at)
SELECT 'CL01LOADTESTCHAL' || lpad(n::text, 12, '0'), :project_id, 'QUIZ',
    'Load Test Challenge ' || n, 'Scan the QR code to join quiz ' || n || '.', 'Open quiz', '',
    NOW() - interval '1 minute', NOW() - interval '1 minute', NOW() - interval '1 minute'
FROM generate_series(1, :n_max) n;

INSERT INTO quizzes (id, project_id, challenge_id, name, description, timeout_seconds,
    randomize_questions, reveal_correct_answers, allow_retakes, completion_points)
SELECT 'QZ01LOADTESTCHAL' || lpad(n::text, 12, '0'), :project_id,
    'CL01LOADTESTCHAL' || lpad(n::text, 12, '0'),
    'Load Test Challenge Quiz ' || n, 'Two questions.', 1800, false, false, false, 10
FROM generate_series(1, :n_max) n;

INSERT INTO quiz_questions (id, quiz_id, question_type, question_text, question_order, points,
    allow_multiple_selection, betting_enabled)
SELECT 'QQ01LOADTESTCHAL' || lpad(n::text, 10, '0') || lpad(q::text, 2, '0'),
    'QZ01LOADTESTCHAL' || lpad(n::text, 12, '0'), 'PREDEFINED',
    'Challenge quiz ' || n || ' question ' || q, q, 10, false, false
FROM generate_series(1, :n_max) n, generate_series(1, 2) q;

INSERT INTO quiz_predefined_answers (id, question_id, answer_text, is_correct, answer_order)
SELECT 'QA01LOADTESTCHAL' || lpad(n::text, 9, '0') || q || lpad(a::text, 2, '0'),
    'QQ01LOADTESTCHAL' || lpad(n::text, 10, '0') || lpad(q::text, 2, '0'),
    'Answer ' || a, a = 1, a
FROM generate_series(1, :n_max) n, generate_series(1, 2) q, generate_series(1, 3) a;

INSERT INTO quiz_sessions (id, quiz_id, name, state, created_by)
SELECT 'QN01LOADTESTCHAL' || lpad(n::text, 12, '0'),
    'QZ01LOADTESTCHAL' || lpad(n::text, 12, '0'), 'Challenge Quiz ' || n || ' Session', 'OPEN', :admin
FROM generate_series(1, :n_max) n;

INSERT INTO quiz_session_access (id, session_id, user_id, granted_by, source_type)
SELECT 'QX01LOADTESTCH' || n || upper(lpad(to_hex(row_number() OVER (PARTITION BY n ORDER BY u.id))::text, 13, '0')),
    'QN01LOADTESTCHAL' || lpad(n::text, 12, '0'), u.id, :admin, 'ALL'
FROM users u, generate_series(1, :n_max) n;

-- Everyone is enrolled in all 8 before the run: the QR path's
-- enrollInChallenge then takes the idempotent ON CONFLICT path
INSERT INTO user_challenge_enrollments (user_id, challenge_id)
SELECT u.id, 'CL01LOADTESTCHAL' || lpad(n::text, 12, '0')
FROM users u, generate_series(1, :n_max) n;
COMMIT;
SQL
    psql_q -c "ANALYZE quiz_session_access" -c "ANALYZE user_challenge_enrollments" -c "ANALYZE quiz_submissions"
    $PSQL -Atc "SELECT 'LT challenges=' || (SELECT count(*) FROM challenges WHERE id LIKE 'CL01LOADTESTCHAL%')
        || ', OPEN sessions=' || (SELECT count(*) FROM quiz_sessions WHERE id LIKE 'QN01LOADTESTCHAL%' AND state = 'OPEN')
        || ', access grants=' || (SELECT count(*) FROM quiz_session_access WHERE session_id LIKE 'QN01LOADTESTCHAL%')
        || ', enrollments=' || (SELECT count(*) FROM user_challenge_enrollments WHERE challenge_id LIKE 'CL01LOADTESTCHAL%')
        || ', other active challenges in the project=' || (SELECT count(*) FROM challenges
            WHERE project_id = '$PROJECT_ID' AND id NOT LIKE 'CL01LOADTESTCHAL%' AND published_at <= NOW())"
}

cmd_reset() {
    remove_previous_run
    create_fixture
}

# Every line ends in a count; the "must be 0" ones are marked
cmd_check() {
    $PSQL -At <<SQL
SELECT 'LT enrollments: ' || count(*) || ' (expected ' || (SELECT count(*) FROM users) * $COUNT || ', pre-enrolled)'
FROM user_challenge_enrollments WHERE challenge_id LIKE 'CL01LOADTESTCHAL%';
SELECT 'target quiz submissions: ' || count(*) || ' (' || count(DISTINCT user_id) || ' players)'
FROM quiz_submissions WHERE quiz_id = '$TARGET_QUIZ';
SELECT 'players with more than one submission on the target session (must be 0): ' || count(*)
FROM (SELECT user_id FROM quiz_submissions WHERE session_id = '$TARGET_SESSION'
      GROUP BY user_id HAVING count(*) > 1) d;
SELECT 'submissions on the other 7 LT quizzes (must be 0): ' || count(*)
FROM quiz_submissions WHERE quiz_id LIKE 'QZ01LOADTESTCHAL%' AND quiz_id <> '$TARGET_QUIZ';
SELECT 'deadlocks since stats reset: ' || deadlocks FROM pg_stat_database WHERE datname = current_database();
SQL
}

cmd=${1:-}
shift || true
case "$cmd" in
reset) cmd_reset "$@" ;;
check) cmd_check "$@" ;;
*)
    sed -n '2,16p' "$0" | sed 's/^# \{0,1\}//'
    exit 1
    ;;
esac
