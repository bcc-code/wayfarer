#!/bin/bash
# MAP_PIN ("find the position in the temple") and quiz count achievement load
# tests on the throwaway LT boxes set up by loadtest-lt.sh (hosts, provision,
# env, deploy, seed). Fixture: cmd/loadtest/bench/mappin_box.sh.
#
# Usage (from backend/):
#   loadtest-mappin.sh config                 mint user/Auth0/admin tokens (single-session runs)
#   loadtest-mappin.sh run <label> [k6 args]  k6/mappin-rampspike.js, 10k stampede on one session
#   loadtest-mappin.sh qc-run <label> [k6 args]   k6/quizcount-marathon.js
#   loadtest-mappin.sh multi-reset            the church fixture (needed once before multi-config)
#   loadtest-mappin.sh multi-config           mint church admin + player tokens (multi runs)
#   loadtest-mappin.sh multi-run <label> [k6 args]   k6/mappin-multisession.js, ~1000 churches
#   loadtest-mappin.sh check                  the fixture invariants (mappin_box.sh check)
#
# Env: ACHIEVEMENTS=none|temple|marathon (quiz count achievements the reset
# creates; default none for run, marathon for qc-run), MULTI_BUCKETS,
# LOADTEST_START_DELAY (seconds every shard waits after init, default 90).
# Every run ends with mappin_box.sh check and cmd/loadtest/mappincheck (the
# scoring oracle on the exported pins, the reveal check).
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
BACKEND_DIR=$(dirname "$SCRIPT_DIR")
LOADTEST_DIR=$BACKEND_DIR/cmd/loadtest
RESULTS_DIR=$LOADTEST_DIR/results
REMOTE=/opt/wayfarer
LT_ADMIN_USER=US00000000000000000000000001
PROJECT_ID=PR00000000000000000000000001

# shellcheck disable=SC1091
. "$RESULTS_DIR/lt-hosts.env"
LT_SERVER=root@$LT_SERVER_IP
LT_CLIENTS=""
for ip in $LT_CLIENT_IPS; do LT_CLIENTS="$LT_CLIENTS root@$ip"; done
LT_CLIENTS=${LT_CLIENTS# }
LT_DOMAIN=${LT_SERVER_IP//./-}.sslip.io
LT_SSH_KEY=$RESULTS_DIR/lt_ed25519
SSH_OPTS=(-o BatchMode=yes -o ControlMaster=auto -o "ControlPath=/tmp/loadtest-ssh-%C" -o ControlPersist=120
    -o IdentityAgent=none -o IdentitiesOnly=yes -i "$LT_SSH_KEY")
rssh() { ssh "${SSH_OPTS[@]}" "$LT_SERVER" "$@"; }
rscp() { scp -q "${SSH_OPTS[@]}" "$@"; }

# Same client behaviour as loadtest-lt.sh: 3% Auth0 dance, no Firebase
K6_DEFAULTS=(--env REALISM=1 --env SKIP_FIREBASE_TOKEN=1 --env FIREBASE_REFRESH_FRACTION=0)

sync_bench() {
    rssh "mkdir -p $REMOTE/loadtest"
    rscp "$LOADTEST_DIR/bench/mappin_box.sh" "$LOADTEST_DIR/bench/betting_box.sh" "$LT_SERVER:$REMOTE/loadtest/"
}

MP_QUIZ=QZ01LOADTESTMAPPIN0000000000
LT_QUIZZES="(SELECT id FROM quizzes WHERE id LIKE 'QZ01LOADTESTMAPPIN%' OR id LIKE 'QZ01LOADTESTQC%')"
EXPORT_SQL="pins|SELECT r.id AS response_id, s.user_id, s.session_id, r.question_id, r.map_position[0] AS x, r.map_position[1] AS y, r.points_earned, r.answered_at, s.completed_at, s.auto_submitted, q.map_scoring_mode, q.points, q.map_width, q.map_height, q.map_target[0] AS tx, q.map_target[1] AS ty, q.map_full_points_radius, q.map_zero_points_radius, q.map_polygon::text AS polygon FROM quiz_responses r JOIN quiz_submissions s ON s.id = r.submission_id JOIN quiz_questions q ON q.id = r.question_id WHERE q.question_type = 'MAP_PIN' ORDER BY r.answered_at
submissions|SELECT id, quiz_id, session_id, user_id, started_at, completed_at, score, max_score, points_awarded, auto_submitted FROM quiz_submissions WHERE quiz_id IN $LT_QUIZZES ORDER BY started_at
quiz_journal|SELECT id, user_id, source_id, points, created_at FROM score_journal WHERE source_type = 'QUIZ' AND source_id IN $LT_QUIZZES ORDER BY created_at
awards|SELECT ua.user_id, ua.achievement_id, a.name, ua.achieved_at FROM user_achievements ua JOIN achievements a ON a.id = ua.achievement_id WHERE a.name LIKE 'LT QC %' ORDER BY ua.achieved_at
sessions|SELECT id, quiz_id, state, created_at, open_at, lock_at, finish_at FROM quiz_sessions WHERE quiz_id IN $LT_QUIZZES ORDER BY created_at"
SAMPLE_SQL="SELECT (SELECT count(*) FROM quiz_submissions WHERE quiz_id IN $LT_QUIZZES) || ' submissions, ' || (SELECT count(*) FROM quiz_submissions WHERE quiz_id IN $LT_QUIZZES AND completed_at IS NOT NULL) || ' completed, ' || (SELECT count(*) FROM user_achievements ua JOIN achievements a ON a.id = ua.achievement_id WHERE a.name LIKE 'LT QC %') || ' LT awards, leaderboard queue ' || (SELECT count(*) FROM leaderboard_apply_queue) || ', lock waits ' || (SELECT count(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock') || ', active ' || (SELECT count(*) FROM pg_stat_activity WHERE state = 'active') || ', deadlocks ' || (SELECT deadlocks FROM pg_stat_database WHERE datname = current_database())"

remote() {
    local script=$1 prep=$2 tokengen=$3
    shift 3
    sync_bench
    LOADTEST_SSH=$LT_SERVER \
    LOADTEST_SSH_KEY=$LT_SSH_KEY \
    LOADTEST_GENERATOR="$LT_CLIENTS" \
    LOADTEST_HTTPSTATS_FILE=$REMOTE/httpstats.jsonl \
    LOADTEST_EXPORT_SQL="$EXPORT_SQL" \
    LOADTEST_WAIT_SQL="SELECT count(*) FROM leaderboard_apply_queue" \
    LOADTEST_BASE_URL=https://$LT_DOMAIN \
    LOADTEST_REMOTE_DIR=$REMOTE \
    LOADTEST_SERVICE=active \
    LOADTEST_WARMUP=${LOADTEST_WARMUP:-40} \
    LOADTEST_PSQL="sudo -u postgres psql -d interact" \
    LOADTEST_PREP_CMD="$prep" \
    LOADTEST_K6_SCRIPT=$script \
    LOADTEST_TOKENGEN_ARGS="$tokengen" \
    LOADTEST_START_DELAY=${LOADTEST_START_DELAY:-90} \
    LOADTEST_SAMPLE_SQL="$SAMPLE_SQL" \
        "$SCRIPT_DIR/loadtest-remote.sh" "$@"
}

SINGLE_TOKENGEN="-auth0-count ${LOADTEST_TOKENS:-13000} -admin-user $LT_ADMIN_USER"
MULTI_TOKENGEN="-limit 1 -auth0-count ${LOADTEST_TOKENS:-13000} -church-prefix CH01LOADTESTCHURCH -admin-user $LT_ADMIN_USER"

checks() {
    echo ""
    echo "=== fixture checks (mismatch/missing/wrongly counts must be 0) ==="
    rssh "$REMOTE/loadtest/mappin_box.sh check"
    local run_dir
    run_dir=$(ls -dt "$RESULTS_DIR"/"$1"-*/ 2>/dev/null | head -1)
    if [ -n "$run_dir" ] && [ -f "$run_dir/server/pins.csv" ]; then
        echo "=== scoring oracle on $run_dir/server/pins.csv ==="
        (cd "$BACKEND_DIR" && go run ./cmd/loadtest/mappincheck oracle "$run_dir/server/pins.csv") || true
    fi
    if [ -n "$run_dir" ] && [ -f "$run_dir/server/sessions.csv" ]; then
        echo "=== reveal check (observations vs. lock_at/finish_at) ==="
        (cd "$BACKEND_DIR" && go run ./cmd/loadtest/mappincheck reveal "$run_dir") || true
    fi
}

cmd=${1:-}
shift || true
case "$cmd" in
config)
    sync_bench
    remote k6/mappin-rampspike.js "" "$SINGLE_TOKENGEN" config
    ;;
multi-reset)
    remote k6/mappin-multisession.js \
        "$REMOTE/loadtest/mappin_box.sh reset-multi ${MULTI_BUCKETS:-885:1-9,90:10-49,20:50-99,5:100-500} https://$LT_DOMAIN/plugins/ladder-to-heaven/quiz-finalized" \
        "$MULTI_TOKENGEN" prep
    ;;
multi-config)
    sync_bench
    remote k6/mappin-multisession.js "" "$MULTI_TOKENGEN" config
    ;;
run)
    label=${1:?usage: loadtest-mappin.sh run <label> [k6 args...]}
    shift
    rc=0
    remote k6/mappin-rampspike.js "$REMOTE/loadtest/mappin_box.sh reset 10 ${ACHIEVEMENTS:-none}" "$SINGLE_TOKENGEN" \
        run "$label" "${K6_DEFAULTS[@]}" "$@" || rc=$?
    checks "$label"
    exit $rc
    ;;
qc-run)
    label=${1:?usage: loadtest-mappin.sh qc-run <label> [k6 args...]}
    shift
    rc=0
    remote k6/quizcount-marathon.js "$REMOTE/loadtest/mappin_box.sh reset 10 ${ACHIEVEMENTS:-marathon}" "$SINGLE_TOKENGEN" \
        run "$label" "${K6_DEFAULTS[@]}" "$@" || rc=$?
    checks "$label"
    exit $rc
    ;;
multi-run)
    label=${1:?usage: loadtest-mappin.sh multi-run <label> [k6 args...]}
    shift
    rc=0
    remote k6/mappin-multisession.js \
        "$REMOTE/loadtest/mappin_box.sh reset-multi ${MULTI_BUCKETS:-885:1-9,90:10-49,20:50-99,5:100-500} https://$LT_DOMAIN/plugins/ladder-to-heaven/quiz-finalized" \
        "$MULTI_TOKENGEN" run "$label" "${K6_DEFAULTS[@]}" "$@" || rc=$?
    checks "$label"
    exit $rc
    ;;
check)
    sync_bench
    checks "${1:-none}"
    ;;
*)
    sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'
    exit 1
    ;;
esac
