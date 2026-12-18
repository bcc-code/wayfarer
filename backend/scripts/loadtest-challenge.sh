#!/bin/bash
# Login + accept-a-challenge stampede (k6/challenge-accept-rampspike.js) on
# the throwaway LT boxes set up by loadtest-lt.sh (hosts, provision, env,
# deploy, seed). Fixture: cmd/loadtest/bench/challenge_box.sh (8 quiz
# challenges with pre-made OPEN sessions, everyone accepts the first).
#
# Usage (from backend/):
#   loadtest-challenge.sh config                 mint user + Auth0 tokens, fetch config.json
#   loadtest-challenge.sh smoke                  ~200 users (RAMP_SCALE=0.02)
#   loadtest-challenge.sh run <label> [k6 args]  the full 10k stampede
#   loadtest-challenge.sh check                  the fixture invariants
#
# k6 knobs: FULL_FRACTION (default 0.2, the rest come in by QR),
# LOGIN_FRACTION (default 1: every player does the Auth0 exchange),
# THINK_SCALE, RAMP_SCALE. See notes/loadtest-offbox.md.
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
BACKEND_DIR=$(dirname "$SCRIPT_DIR")
LOADTEST_DIR=$BACKEND_DIR/cmd/loadtest
RESULTS_DIR=$LOADTEST_DIR/results
REMOTE=/opt/wayfarer
LT_ADMIN_USER=US00000000000000000000000001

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

# Firebase off like the other LT runs; the Auth0 exchange is the script's own
# LOGIN_FRACTION, so REALISM's 3% dance stays off
K6_DEFAULTS=(--env SKIP_FIREBASE_TOKEN=1 --env FIREBASE_REFRESH_FRACTION=0)

sync_bench() {
    rssh "mkdir -p $REMOTE/loadtest"
    rscp "$LOADTEST_DIR/bench/challenge_box.sh" "$LT_SERVER:$REMOTE/loadtest/"
}

EXPORT_SQL="submissions|SELECT id, quiz_id, session_id, user_id, started_at FROM quiz_submissions WHERE quiz_id LIKE 'QZ01LOADTESTCHAL%' ORDER BY started_at"
SAMPLE_SQL="SELECT (SELECT count(*) FROM quiz_submissions WHERE quiz_id LIKE 'QZ01LOADTESTCHAL%') || ' submissions, lock waits ' || (SELECT count(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock') || ', active ' || (SELECT count(*) FROM pg_stat_activity WHERE state = 'active') || ', deadlocks ' || (SELECT deadlocks FROM pg_stat_database WHERE datname = current_database())"

remote() {
    sync_bench
    LOADTEST_SSH=$LT_SERVER \
    LOADTEST_SSH_KEY=$LT_SSH_KEY \
    LOADTEST_GENERATOR="$LT_CLIENTS" \
    LOADTEST_HTTPSTATS_FILE=$REMOTE/httpstats.jsonl \
    LOADTEST_EXPORT_SQL="$EXPORT_SQL" \
    LOADTEST_BASE_URL=https://$LT_DOMAIN \
    LOADTEST_RESOLVE=$LT_DOMAIN:443:$LT_SERVER_IP \
    LOADTEST_REMOTE_DIR=$REMOTE \
    LOADTEST_SERVICE=active \
    LOADTEST_WARMUP=${LOADTEST_WARMUP:-40} \
    LOADTEST_PSQL="sudo -u postgres psql -d interact" \
    LOADTEST_PREP_CMD="$REMOTE/loadtest/challenge_box.sh reset" \
    LOADTEST_K6_SCRIPT=k6/challenge-accept-rampspike.js \
    LOADTEST_TOKENGEN_ARGS="-auth0-count ${LOADTEST_TOKENS:-13000} -admin-user $LT_ADMIN_USER" \
    LOADTEST_START_DELAY=${LOADTEST_START_DELAY:-20} \
    LOADTEST_SAMPLE_SQL="$SAMPLE_SQL" \
        "$SCRIPT_DIR/loadtest-remote.sh" "$@"
}

checks() {
    echo ""
    echo "=== fixture checks ==="
    rssh "$REMOTE/loadtest/challenge_box.sh check"
}

cmd=${1:-}
shift || true
case "$cmd" in
config)
    remote config
    ;;
smoke)
    rc=0
    remote run smoke-challenge "${K6_DEFAULTS[@]}" --env RAMP_SCALE=0.02 "$@" || rc=$?
    checks
    exit $rc
    ;;
run)
    label=${1:?usage: loadtest-challenge.sh run <label> [k6 args...]}
    shift
    rc=0
    remote run "$label" "${K6_DEFAULTS[@]}" "$@" || rc=$?
    checks
    exit $rc
    ;;
check)
    sync_bench
    checks
    ;;
*)
    sed -n '2,15p' "$0" | sed 's/^# \{0,1\}//'
    exit 1
    ;;
esac
