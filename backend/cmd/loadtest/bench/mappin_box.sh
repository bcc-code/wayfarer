#!/bin/bash
# Data for the MAP_PIN ("find the position in the temple") and quiz count
# achievement load tests (k6/mappin-rampspike.js, k6/mappin-multisession.js,
# k6/quizcount-marathon.js) on a box provisioned with ansible/loadtest.yml.
# Runs ON the box as root, after betting_box.sh seed.
#
#   mappin_box.sh reset [points] [achievements]
#                                  remove the previous run (submissions, QUIZ
#                                  and LT quiz count award points, awards, LT
#                                  achievements), then create the MAP_PIN quiz
#                                  and six quiz count quizzes (QC1..QC6), each
#                                  with an OPEN session and access for every
#                                  user. Stop the server first.
#                                  achievements: none (default), temple (one
#                                  "1 of 1" listing the MAP_PIN quiz, so every
#                                  finalize takes the quiz count award path) or
#                                  marathon (the QC1..QC6 set, see below).
#   mappin_box.sh reset-multi [buckets] [webhook_url] [points]
#                                  betting_box.sh reset-multi (load-test
#                                  churches + church admins), then the MAP_PIN
#                                  quiz with NO session. Stop the server first.
#   mappin_box.sh check            the invariants after a run (all must be 0)
#
# The fixture's quiz count achievements (AC01LOADTESTQC...) exist before the
# run, so creating them awards nobody. Achievements created during a run (the
# backfill under load) go through the API; every achievement named "LT QC ..."
# is removed by the next reset.
set -euo pipefail

PSQL=${PSQL:-"sudo -u postgres psql -d interact"}
BENCH_DIR=${BENCH_DIR:-$(cd "$(dirname "$0")" && pwd)}
PROJECT_ID=PR00000000000000000000000001
ADMIN_USER=US00000000000000000000000001
MP_QUIZ=QZ01LOADTESTMAPPIN0000000000
MP_CHALLENGE=CL01LOADTESTMAPPIN0000000000
MP_SESSION=QN01LOADTESTMAPPIN0000000000

psql_q() { $PSQL -q -v ON_ERROR_STOP=1 "$@"; }

# Every quiz of these tests: the MAP_PIN quiz and QC1..QC6
QUIZZES_SQL="SELECT id FROM quizzes WHERE id LIKE 'QZ01LOADTESTMAPPIN%' OR id LIKE 'QZ01LOADTESTQC%'"

remove_previous_run() {
    echo "=== removing the previous MAP_PIN / quiz count run ==="
    while [ "$($PSQL -Atc 'SELECT drain_leaderboard_apply_queue(5000)')" != 0 ]; do :; done
    psql_q <<SQL
BEGIN;
CREATE TEMP TABLE lt_quizzes ON COMMIT DROP AS $QUIZZES_SQL;
CREATE TEMP TABLE lt_achievements ON COMMIT DROP AS
    SELECT id FROM achievements WHERE name LIKE 'LT QC %';
DELETE FROM quiz_responses WHERE submission_id IN (
    SELECT id FROM quiz_submissions WHERE quiz_id IN (SELECT id FROM lt_quizzes));
DELETE FROM quiz_submissions WHERE quiz_id IN (SELECT id FROM lt_quizzes);
ALTER TABLE score_journal DISABLE TRIGGER trigger_score_journal_leaderboard;
DELETE FROM score_journal
WHERE (source_type = 'QUIZ' AND source_id IN (SELECT id FROM lt_quizzes))
   OR (source_type = 'ACHIEVEMENT' AND source_id IN (SELECT id FROM lt_achievements));
DELETE FROM user_achievements WHERE achievement_id IN (SELECT id FROM lt_achievements);
DELETE FROM achievements WHERE id IN (SELECT id FROM lt_achievements);
ALTER TABLE score_journal ENABLE TRIGGER trigger_score_journal_leaderboard;
SELECT regenerate_leaderboards();
DELETE FROM quiz_sessions WHERE quiz_id IN (SELECT id FROM lt_quizzes);
DELETE FROM quizzes WHERE id IN (SELECT id FROM lt_quizzes);
DELETE FROM challenges WHERE id LIKE 'CL01LOADTESTMAPPIN%' OR id LIKE 'CL01LOADTESTQC%';
COMMIT;
SQL
    # Nothing of the previous run may survive: an idempotent award or a
    # leftover submission would hide what the next run did
    local left
    left=$($PSQL -Atc "SELECT (SELECT count(*) FROM quiz_submissions WHERE quiz_id LIKE 'QZ01LOADTESTMAPPIN%' OR quiz_id LIKE 'QZ01LOADTESTQC%')
        + (SELECT count(*) FROM achievements WHERE name LIKE 'LT QC %')
        + (SELECT count(*) FROM score_journal WHERE source_type = 'QUIZ' AND (source_id LIKE 'QZ01LOADTESTMAPPIN%' OR source_id LIKE 'QZ01LOADTESTQC%'))
        + (SELECT count(*) FROM leaderboard_apply_queue)")
    if [ "$left" != 0 ]; then
        echo "reset left $left rows of the previous run" >&2
        exit 1
    fi
}

create_mappin_quiz() {
    local points=$1
    echo "=== creating the MAP_PIN quiz (completion_points=$points) ==="
    # Five MAP_PIN questions covering both modes and the scoring edges, plus
    # one PREDEFINED, as a camp quiz mixes them:
    #   1 POINT_RADIUS 2000x1400, target (812,430), full 40, zero 200, 100 pts
    #   2 POINT_RADIUS 1600x1600, target (0,0) in the corner, full 0 (plain
    #     linear falloff), zero 300, 50 pts
    #   3 POLYGON 2000x1400, concave 8-vertex U, 100 pts
    #   4 POLYGON 3000x2000, 99-vertex star (the most expensive inside test), 80 pts
    #   5 POINT_RADIUS 1000x700, target (1000,700) in the far corner, full 8,
    #     zero 10, 5 pts: a pin at distance 9 scores exactly 2.5 (round half
    #     away from zero gives 3, half to even would give 2)
    #   6 PREDEFINED (answer_order 1 is correct)
    psql_q -v project_id="'$PROJECT_ID'" -v points="$points" <<'SQL'
INSERT INTO challenges (id, project_id, challenge_type, name, description, button_text,
    notification_text, published_at, visible_at, started_at)
VALUES ('CL01LOADTESTMAPPIN0000000000', :project_id, 'QUIZ', 'Load Test Temple Quiz',
    'Find the position in the temple.', 'Open quiz', '', NOW(), NOW(), NOW());

INSERT INTO quizzes (id, project_id, challenge_id, name, description, timeout_seconds,
    randomize_questions, reveal_correct_answers, allow_retakes, completion_points)
VALUES ('QZ01LOADTESTMAPPIN0000000000', :project_id, 'CL01LOADTESTMAPPIN0000000000',
    'Load Test Temple Quiz', 'Five map pins and one question.', 1800, false, false, false, :points);

INSERT INTO quiz_questions (id, quiz_id, question_type, question_text, question_order, points,
    image_url, betting_enabled, map_scoring_mode, map_width, map_height, map_target,
    map_full_points_radius, map_zero_points_radius, map_polygon)
VALUES
  ('QQ01LOADTESTMAPPIN0000000001','QZ01LOADTESTMAPPIN0000000000','MAP_PIN','Where was photo 1 taken?',1,100,
   'https://example.invalid/temple-2000x1400.png',false,'POINT_RADIUS',2000,1400,point(812,430),40,200,NULL),
  ('QQ01LOADTESTMAPPIN0000000002','QZ01LOADTESTMAPPIN0000000000','MAP_PIN','Where was photo 2 taken?',2,50,
   'https://example.invalid/temple-1600x1600.png',false,'POINT_RADIUS',1600,1600,point(0,0),0,300,NULL),
  ('QQ01LOADTESTMAPPIN0000000003','QZ01LOADTESTMAPPIN0000000000','MAP_PIN','Which room is this?',3,100,
   'https://example.invalid/temple-2000x1400.png',false,'POLYGON',2000,1400,NULL,NULL,NULL,
   ARRAY[point(600,300),point(1400,300),point(1400,1100),point(1200,1100),
         point(1200,500),point(800,500),point(800,1100),point(600,1100)]),
  ('QQ01LOADTESTMAPPIN0000000004','QZ01LOADTESTMAPPIN0000000000','MAP_PIN','Which hall is this?',4,80,
   'https://example.invalid/temple-3000x2000.png',false,'POLYGON',3000,2000,NULL,NULL,NULL,
   (SELECT array_agg(point(round(1500 + r * cos(a)), round(1000 + r * sin(a))) ORDER BY i)
    FROM (SELECT i, 2 * pi() * i / 99 AS a, CASE WHEN i % 2 = 0 THEN 900 ELSE 450 END AS r
          FROM generate_series(0, 98) i) s)),
  ('QQ01LOADTESTMAPPIN0000000005','QZ01LOADTESTMAPPIN0000000000','MAP_PIN','Where was photo 5 taken?',5,5,
   'https://example.invalid/temple-1000x700.png',false,'POINT_RADIUS',1000,700,point(1000,700),8,10,NULL);

INSERT INTO quiz_questions (id, quiz_id, question_type, question_text, question_order, points, allow_multiple_selection, betting_enabled)
VALUES ('QQ01LOADTESTMAPPIN0000000006','QZ01LOADTESTMAPPIN0000000000','PREDEFINED','Who built the first temple?',6,10,false,false);

INSERT INTO quiz_predefined_answers (id, question_id, answer_text, is_correct, answer_order)
VALUES ('QA01LOADTESTMAPPIN0000000061','QQ01LOADTESTMAPPIN0000000006','Solomon',true,1),
       ('QA01LOADTESTMAPPIN0000000062','QQ01LOADTESTMAPPIN0000000006','David',false,2),
       ('QA01LOADTESTMAPPIN0000000063','QQ01LOADTESTMAPPIN0000000006','Saul',false,3);
SQL
    $PSQL -Atc "SELECT 'questions=' || count(*) || ' map_pin=' || count(*) FILTER (WHERE question_type = 'MAP_PIN')
        || ' polygon_vertices=' || string_agg(cardinality(map_polygon)::text, ',')
        FROM quiz_questions WHERE quiz_id = '$MP_QUIZ'"
}

# QC1..QC6: short two-question quizzes for the quiz count achievements,
# each with its own challenge and an OPEN session for every user
create_qc_quizzes() {
    echo "=== creating quiz count quizzes QC1..QC6 ==="
    psql_q -v project_id="'$PROJECT_ID'" -v admin="'$ADMIN_USER'" <<'SQL'
INSERT INTO challenges (id, project_id, challenge_type, name, description, button_text,
    notification_text, published_at, visible_at, started_at)
SELECT 'CL01LOADTESTQC00000000000' || lpad(n::text, 3, '0'), :project_id, 'QUIZ',
    'Load Test Count Quiz ' || n, 'Quiz count test.', 'Open quiz', '', NOW(), NOW(), NOW()
FROM generate_series(1, 6) n;

INSERT INTO quizzes (id, project_id, challenge_id, name, description, timeout_seconds,
    randomize_questions, reveal_correct_answers, allow_retakes, completion_points)
SELECT 'QZ01LOADTESTQC00000000000' || lpad(n::text, 3, '0'), :project_id,
    'CL01LOADTESTQC00000000000' || lpad(n::text, 3, '0'),
    'Load Test Count Quiz ' || n, 'Two questions.', 1800, false, false, false, 5
FROM generate_series(1, 6) n;

INSERT INTO quiz_questions (id, quiz_id, question_type, question_text, question_order, points, allow_multiple_selection, betting_enabled)
SELECT 'QQ01LOADTESTQC00000000000' || lpad(n::text, 2, '0') || q,
    'QZ01LOADTESTQC00000000000' || lpad(n::text, 3, '0'), 'PREDEFINED',
    'Count quiz ' || n || ' question ' || q, q, 10, false, false
FROM generate_series(1, 6) n, generate_series(1, 2) q;

INSERT INTO quiz_predefined_answers (id, question_id, answer_text, is_correct, answer_order)
SELECT 'QA01LOADTESTQC0000000000' || lpad(n::text, 2, '0') || q || a,
    'QQ01LOADTESTQC00000000000' || lpad(n::text, 2, '0') || q,
    'Answer ' || a, a = 1, a
FROM generate_series(1, 6) n, generate_series(1, 2) q, generate_series(1, 3) a;

INSERT INTO quiz_sessions (id, quiz_id, name, state, created_by)
SELECT 'QN01LOADTESTQC00000000000' || lpad(n::text, 3, '0'),
    'QZ01LOADTESTQC00000000000' || lpad(n::text, 3, '0'), 'Count Quiz ' || n || ' Session', 'OPEN', :admin
FROM generate_series(1, 6) n;

INSERT INTO quiz_session_access (id, session_id, user_id, granted_by, source_type)
SELECT 'QX01LOADTESTQC' || n || upper(lpad(to_hex(row_number() OVER (PARTITION BY n ORDER BY u.id))::text, 13, '0')),
    'QN01LOADTESTQC00000000000' || lpad(n::text, 3, '0'), u.id, :admin, 'ALL'
FROM users u, generate_series(1, 6) n;
SQL
    $PSQL -Atc "SELECT 'qc quizzes=' || count(*) FROM quizzes WHERE id LIKE 'QZ01LOADTESTQC%'"
}

create_mappin_session() {
    psql_q -v admin="'$ADMIN_USER'" <<'SQL'
INSERT INTO quiz_sessions (id, quiz_id, name, state, created_by)
VALUES ('QN01LOADTESTMAPPIN0000000000','QZ01LOADTESTMAPPIN0000000000','Load Test Temple Session','OPEN', :admin);

INSERT INTO quiz_session_access (id, session_id, user_id, granted_by, source_type)
SELECT 'QX01LOADTESTMPX' || upper(lpad(to_hex(row_number() OVER (ORDER BY u.id))::text, 13, '0')),
    'QN01LOADTESTMAPPIN0000000000', u.id, :admin, 'ALL'
FROM users u;
SQL
    $PSQL -Atc "SELECT 'mappin session access grants=' || count(*) FROM quiz_session_access WHERE session_id='$MP_SESSION'"
}

# create_count_achievement <n> <name> <required> <points> <awardable_from SQL> <quiz ids...>
create_count_achievement() {
    local n=$1 name=$2 required=$3 points=$4 from=$5
    shift 5
    local id="AC01LOADTESTQC000000000000$n" list="" i=0 q
    for q in "$@"; do
        list="$list${list:+,}('$id','$q',$i)"
        i=$((i + 1))
    done
    psql_q <<SQL
INSERT INTO achievements (id, achievement_type, project_id, name, points, hidden, description_pending,
    description_completed, image_pending, image_completed, notification_text, awardable_from)
VALUES ('$id', 'QUIZ_COUNT', '$PROJECT_ID', 'LT QC $name', $points, false, 'Complete $required quizzes',
    'Completed $required quizzes', '', '', 'You did it', $from);
INSERT INTO quiz_count_achievements (achievement_id, required_count) VALUES ('$id', $required);
INSERT INTO quiz_count_achievement_quizzes (achievement_id, quiz_id, sort_order) VALUES $list;
SQL
}

QC() { echo "QZ01LOADTESTQC00000000000$(printf %03d "$1")"; }

create_achievements() {
    case "$1" in
    none) ;;
    temple)
        echo "=== quiz count achievement: temple 1 of 1 ==="
        create_count_achievement 01 "temple 1 of 1" 1 20 NULL "$MP_QUIZ"
        ;;
    marathon)
        # 02 3 of QC1..5; 03 5 of QC1..5; 04 2 of QC4..6 (overlaps 02/03);
        # 05 never awardable during the run (awardable_from next year)
        echo "=== quiz count achievements: marathon set ==="
        create_count_achievement 02 "3 of 5" 3 50 NULL "$(QC 1)" "$(QC 2)" "$(QC 3)" "$(QC 4)" "$(QC 5)"
        create_count_achievement 03 "5 of 5" 5 100 NULL "$(QC 1)" "$(QC 2)" "$(QC 3)" "$(QC 4)" "$(QC 5)"
        create_count_achievement 04 "2 of 3" 2 30 NULL "$(QC 4)" "$(QC 5)" "$(QC 6)"
        create_count_achievement 05 "future" 1 999 "now() + interval '1 year'" "$(QC 1)" "$(QC 2)" "$(QC 3)"
        ;;
    *)
        echo "unknown achievements set: $1 (none, temple, marathon)" >&2
        exit 1
        ;;
    esac
}

cmd_reset() {
    local points=${1:-10} achievements=${2:-none}
    remove_previous_run
    create_mappin_quiz "$points"
    create_mappin_session
    create_qc_quizzes
    create_achievements "$achievements"
    psql_q -c "ANALYZE quiz_session_access" -c "ANALYZE quiz_submissions" -c "ANALYZE quiz_responses"
}

cmd_reset_multi() {
    local buckets=${1:-} webhook_url=${2:-} points=${3:-10}
    remove_previous_run
    "$BENCH_DIR/betting_box.sh" reset-multi ${buckets:+"$buckets"} ${webhook_url:+"$webhook_url"} "$points"
    create_mappin_quiz "$points"
    psql_q -c "ANALYZE quiz_session_access" -c "ANALYZE quiz_submissions" -c "ANALYZE quiz_responses"
}

# Invariants after a run, independent of the API. The per-pin scoring oracle
# runs off-box on the exported pins (cmd/loadtest/mappincheck oracle).
cmd_check() {
    psql_q -c 'ANALYZE quiz_submissions' -c 'ANALYZE quiz_responses' -c 'ANALYZE score_journal'
    $PSQL -qAt <<SQL
WITH lt_quizzes AS ($QUIZZES_SQL),
subs AS (SELECT * FROM quiz_submissions WHERE quiz_id IN (SELECT id FROM lt_quizzes)),
resp AS (SELECT r.*, s.quiz_id, s.user_id FROM quiz_responses r JOIN subs s ON s.id = r.submission_id),
dup_sub AS (SELECT session_id, user_id FROM subs GROUP BY 1, 2 HAVING count(*) > 1),
dup_resp AS (SELECT submission_id, question_id FROM resp GROUP BY 1, 2 HAVING count(*) > 1),
-- score = sum of the responses' points (MAP_PIN partial points + PREDEFINED)
score_stale AS (
    SELECT s.id FROM subs s LEFT JOIN (SELECT submission_id, sum(COALESCE(points_earned, 0)) AS pts FROM resp GROUP BY 1) r
        ON r.submission_id = s.id
    WHERE s.completed_at IS NOT NULL AND NOT s.auto_submitted AND s.score IS DISTINCT FROM COALESCE(r.pts, 0)),
auto_scored AS (SELECT id FROM subs WHERE auto_submitted AND (score IS NOT NULL OR points_awarded IS NOT NULL)),
quiz_rows AS (SELECT user_id, source_id, count(*) AS n, sum(points) AS pts FROM score_journal
              WHERE source_type = 'QUIZ' AND source_id IN (SELECT id FROM lt_quizzes) GROUP BY 1, 2),
finalized AS (SELECT user_id, quiz_id, count(*) AS n, sum(points_awarded) AS pts FROM subs
              WHERE completed_at IS NOT NULL AND NOT auto_submitted GROUP BY 1, 2),
lb AS (SELECT u.id FROM users u
       JOIN user_projects up ON up.user_id = u.id AND up.project_id = '$PROJECT_ID'
       LEFT JOIN leaderboard_project_persons l ON l.user_id = u.id AND l.project_id = '$PROJECT_ID'
       LEFT JOIN (SELECT user_id, sum(points) AS pts FROM score_journal WHERE project_id = '$PROJECT_ID' GROUP BY 1) j
           ON j.user_id = u.id
       WHERE COALESCE(l.score, 0) <> COALESCE(j.pts, 0))
SELECT 'responses=' || (SELECT count(*) FROM resp)
    || ' pins=' || (SELECT count(*) FROM resp WHERE map_position IS NOT NULL)
    || ' map_pin_without_pin=' || (SELECT count(*) FROM resp r JOIN quiz_questions q ON q.id = r.question_id
                                   WHERE q.question_type = 'MAP_PIN' AND r.map_position IS NULL)
    || ' pin_out_of_bounds=' || (SELECT count(*) FROM resp r JOIN quiz_questions q ON q.id = r.question_id
                                 WHERE r.map_position IS NOT NULL AND (r.map_position[0] NOT BETWEEN 0 AND q.map_width
                                       OR r.map_position[1] NOT BETWEEN 0 AND q.map_height))
    || ' map_pin_is_correct_set=' || (SELECT count(*) FROM resp r JOIN quiz_questions q ON q.id = r.question_id
                                      WHERE q.question_type = 'MAP_PIN' AND r.is_correct IS NOT NULL)
    || ' duplicate_submissions=' || (SELECT count(*) FROM dup_sub)
    || ' duplicate_responses=' || (SELECT count(*) FROM dup_resp)
    || ' score_stale=' || (SELECT count(*) FROM score_stale)
    || ' quiz_journal_mismatch=' || (SELECT count(*) FROM finalized f FULL JOIN quiz_rows q
                                       ON q.user_id = f.user_id AND q.source_id = f.quiz_id
                                     WHERE COALESCE(q.n, 0) <> (CASE WHEN COALESCE(f.pts, 0) > 0 THEN 1 ELSE 0 END)
                                        OR COALESCE(q.pts, 0) <> COALESCE(f.pts, 0))
    || ' leaderboard_mismatch=' || (SELECT count(*) FROM lb)
    || ' auto_submitted_scored=' || (SELECT count(*) FROM auto_scored)
    || ' in_progress=' || (SELECT count(*) FROM subs WHERE completed_at IS NULL)
    || ' | info: finalized=' || (SELECT count(*) FROM subs WHERE completed_at IS NOT NULL AND NOT auto_submitted)
    || ' auto_submitted=' || (SELECT count(*) FROM subs WHERE auto_submitted);
SQL
    # Quiz count achievements: holders must be exactly the users who qualify
    # (notes/quiz-count-achievements.md: finalized, not auto-submitted, each
    # listed quiz once, threshold capped at the list, awardable_from passed),
    # each with exactly one ACHIEVEMENT journal row of the achievement's points
    $PSQL -qAt <<'SQL'
WITH ach AS (
    SELECT a.id, a.name, a.points, a.awardable_from,
           LEAST(qca.required_count, (SELECT count(*) FROM quiz_count_achievement_quizzes q WHERE q.achievement_id = a.id)) AS needed
    FROM achievements a JOIN quiz_count_achievements qca ON qca.achievement_id = a.id
    WHERE a.name LIKE 'LT QC %'),
passed AS (
    SELECT ach.id AS achievement_id, s.user_id, count(DISTINCT s.quiz_id) AS n
    FROM ach JOIN quiz_count_achievement_quizzes q ON q.achievement_id = ach.id
    JOIN quiz_submissions s ON s.quiz_id = q.quiz_id AND s.completed_at IS NOT NULL AND NOT s.auto_submitted
    GROUP BY 1, 2),
expected AS (
    SELECT p.achievement_id, p.user_id FROM passed p JOIN ach ON ach.id = p.achievement_id
    WHERE ach.needed > 0 AND p.n >= ach.needed AND (ach.awardable_from IS NULL OR ach.awardable_from <= now())),
actual AS (SELECT ua.achievement_id, ua.user_id FROM user_achievements ua WHERE ua.achievement_id IN (SELECT id FROM ach)),
journal AS (
    SELECT source_id AS achievement_id, user_id, count(*) AS n, sum(points) AS pts FROM score_journal
    WHERE source_type = 'ACHIEVEMENT' AND source_id IN (SELECT id FROM ach) GROUP BY 1, 2)
SELECT 'quiz_count: ' || COALESCE(string_agg(line, ' | ' ORDER BY line), 'no LT QC achievements') FROM (
    SELECT ach.name || ' needed=' || ach.needed
        || ' holders=' || (SELECT count(*) FROM actual a WHERE a.achievement_id = ach.id)
        || ' qualifiers=' || (SELECT count(*) FROM expected e WHERE e.achievement_id = ach.id)
        || ' missing=' || (SELECT count(*) FROM expected e WHERE e.achievement_id = ach.id
                           AND NOT EXISTS (SELECT 1 FROM actual a WHERE a.achievement_id = e.achievement_id AND a.user_id = e.user_id))
        || ' wrongly_awarded=' || (SELECT count(*) FROM actual a WHERE a.achievement_id = ach.id
                           AND NOT EXISTS (SELECT 1 FROM expected e WHERE e.achievement_id = a.achievement_id AND e.user_id = a.user_id))
        || ' journal_mismatch=' || (SELECT count(*) FROM actual a FULL JOIN journal j USING (achievement_id, user_id)
                           WHERE COALESCE(a.achievement_id, j.achievement_id) = ach.id
                             AND (a.user_id IS NULL OR j.n IS DISTINCT FROM 1 OR j.pts IS DISTINCT FROM ach.points)) AS line
    FROM ach) t;
SQL
    $PSQL -qAt -c "SELECT 'deadlocks_total=' || deadlocks || ' leaderboard_queue=' || (SELECT count(*) FROM leaderboard_apply_queue) FROM pg_stat_database WHERE datname = current_database()"
}

case "${1:-}" in
reset) shift; cmd_reset "$@" ;;
reset-multi) shift; cmd_reset_multi "$@" ;;
check) shift; cmd_check "$@" ;;
*)
    sed -n '2,21p' "$0" | sed 's/^# \{0,1\}//'
    exit 1
    ;;
esac
