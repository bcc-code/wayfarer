import { SharedArray } from 'k6/data';
import http from 'k6/http';
import { sleep, check } from 'k6';
import exec from 'k6/execution';
import { Counter, Trend } from 'k6/metrics';

import { graphqlRequest, checkGraphQLResponse, parseResponse } from './lib/graphql.js';
import { coldLoad } from './queries/bootstrap.js';
import { maybeAuthDance } from './lib/realism.js';
import { challengePage, enrollInChallenge } from './queries/challenge.js';
import { finalizeQuiz } from './queries/quiz.js';
import { startMappinSession, submitPredefined } from './queries/mappin.js';
import { profilePage } from './queries/profile-page.js';
import { lockAndFinish } from './queries/session-admin.js';

// Quiz count achievements ("complete X of the selected quizzes") under load,
// on the bench/mappin_box.sh "marathon" fixture: six two-question quizzes
// QC1..QC6 (each its own challenge and OPEN session) and four achievements:
//   02 "3 of 5" QC1..5     03 "5 of 5" QC1..5     04 "2 of 3" QC4..6
//   05 "future" QC1..3, awardable next year (must never award)
//
// USERS players arrive over ARRIVAL_S and each completes a random number of
// the quizzes in random order (1..6, skewed so thresholds are crossed). Some:
//   PARALLEL_FRACTION  finalize their last two quizzes at once (http.batch):
//                      the per-user advisory lock must still award once
//   DOUBLE_FRACTION    double tap finalize (same submission twice at once)
//   UNFINISHED_FRACTION start QC6 and never finalize it; the admin locks QC6
//                      at the end, auto-submitting them, which must not count
// After each finalize PROFILE_FRACTION open the profile page and compare the
// count achievements' progress and award with what they did (progress_mismatch).
//
// Admin (shard 0), while players finalize:
//   BACKFILL_AT_S  createQuizCountAchievement "LT QC backfill 2 of 4" (QC1..4):
//                  the backfill awards everyone already qualified
//   UPDATE_AT_S    updateQuizCountAchievement: add QC5 to its list (backfill again)
//   at the end     lock QC6, then recalculateQuizCountAchievements on the
//                  backfill achievement: what it awards is what the
//                  documented create/edit-while-finalizing race missed

const tokens = new SharedArray('tokens', function () {
    return JSON.parse(open('../config.json')).tokens;
});
const auth0Tokens = new SharedArray('auth0Tokens', function () {
    const parsed = JSON.parse(open('../config.json')).auth0Tokens;
    return parsed && parsed.length > 0 ? parsed : [null];
});
function auth0TokenFor(idx, userId) {
    const entry = idx < auth0Tokens.length ? auth0Tokens[idx] : null;
    return entry && entry.userId === userId ? entry.token : null;
}
const meta = new SharedArray('meta', function () {
    const parsed = JSON.parse(open('../config.json'));
    return [{ baseUrl: parsed.baseUrl, adminToken: parsed.adminToken ? parsed.adminToken.token : null }];
})[0];
const baseUrl = __ENV.BASE_URL || meta.baseUrl;
const adminToken = meta.adminToken;

function num(name, fallback) {
    const v = __ENV[name];
    return v === undefined || v === '' ? fallback : parseFloat(v);
}
const users = num('USERS', 10000);
const arrival = num('ARRIVAL_S', 60);
const thinkScale = num('THINK_SCALE', 1);
const shards = Math.max(1, parseInt(__ENV.SHARDS || '1'));
const shard = parseInt(__ENV.SHARD || '0');
const parallelFraction = num('PARALLEL_FRACTION', 0.1);
const doubleFraction = num('DOUBLE_FRACTION', 0.05);
const unfinishedFraction = num('UNFINISHED_FRACTION', 0.08);
const profileFraction = num('PROFILE_FRACTION', 0.5);
const backfillAt = num('BACKFILL_AT_S', 90);
const updateAt = num('UPDATE_AT_S', 150);
const endAt = num('END_AT_S', 420);
const projectId = 'PR00000000000000000000000001';

const QC = [1, 2, 3, 4, 5, 6].map((n) => ({
    n,
    quiz: `QZ01LOADTESTQC00000000000${String(n).padStart(3, '0')}`,
    challenge: `CL01LOADTESTQC00000000000${String(n).padStart(3, '0')}`,
    session: `QN01LOADTESTQC00000000000${String(n).padStart(3, '0')}`,
}));
// The fixture's achievements: id -> { list (QC numbers), needed, awardable }
const FIXTURE = {
    AC01LOADTESTQC00000000000002: { list: [1, 2, 3, 4, 5], needed: 3, awardable: true },
    AC01LOADTESTQC00000000000003: { list: [1, 2, 3, 4, 5], needed: 5, awardable: true },
    AC01LOADTESTQC00000000000004: { list: [4, 5, 6], needed: 2, awardable: true },
    AC01LOADTESTQC00000000000005: { list: [1, 2, 3], needed: 1, awardable: false },
};

const completions = new Counter('quiz_completions');
const quizFailures = new Counter('quiz_failures');
const parallelFinalizes = new Counter('parallel_finalizes');
const doubleFinalizes = new Counter('double_finalizes');
const doubleFinalizeBothOk = new Counter('double_finalize_both_ok');
const progressChecked = new Counter('progress_checked');
const progressMismatch = new Counter('progress_mismatch');
const awardMismatch = new Counter('award_mismatch');
const unfinished = new Counter('unfinished_started');
const adminFailures = new Counter('admin_failures');
const backfillMs = new Trend('backfill_duration', true);
const backfillAwarded = new Counter('backfill_awarded');
const recalcMissed = new Counter('recalc_awarded_missed');

const perShardUsers = Math.ceil(users / shards);
const scenarios = {
    players: {
        executor: 'constant-arrival-rate',
        rate: Math.max(1, Math.round(perShardUsers / arrival)),
        timeUnit: '1s',
        duration: `${arrival}s`,
        preAllocatedVUs: perShardUsers,
        maxVUs: perShardUsers,
        gracefulStop: `${Math.ceil(endAt)}s`,
        exec: 'player',
        tags: { kind: 'play' },
    },
};
if (shard === 0) {
    scenarios.admin = {
        executor: 'per-vu-iterations', vus: 1, iterations: 1,
        maxDuration: `${Math.ceil(endAt + 600)}s`, exec: 'admin', tags: { kind: 'admin' },
    };
}

export const options = {
    scenarios,
    setupTimeout: '10m',
    thresholds: {
        'http_req_failed{kind:play}': ['rate<0.01'],
        quiz_failures: ['count<20'],
        progress_mismatch: ['count<1'],
        award_mismatch: ['count<1'],
        double_finalize_both_ok: ['count<1'],
        admin_failures: ['count<1'],
        'http_req_duration{name:FinalizeQuiz}': ['p(95)<1000'],
        'http_req_duration{name:ProfilePage}': ['p(95)<1000'],
    },
};

function sleepUntil(epochMs) {
    const s = (epochMs - Date.now()) / 1000;
    if (s > 0) sleep(s);
}

function shuffle(a) {
    for (let i = a.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        [a[i], a[j]] = [a[j], a[i]];
    }
    return a;
}

// How many quizzes a player completes: skewed so every threshold is crossed
function planSize() {
    const r = Math.random();
    if (r < 0.15) return 1;
    if (r < 0.35) return 2;
    if (r < 0.55) return 3;
    if (r < 0.7) return 4;
    if (r < 0.9) return 5;
    return 6;
}

// Starts a QC quiz and answers both questions; returns the submission id
function playQuiz(token, qc) {
    challengePage(baseUrl, token, qc.challenge);
    enrollInChallenge(baseUrl, token, qc.challenge);
    const sub = startMappinSession(baseUrl, token, qc.session);
    if (!sub || !sub.orderedQuestions) {
        return null;
    }
    for (const q of sub.orderedQuestions) {
        sleep((2 + Math.random() * 4) * thinkScale);
        const answers = q.predefinedAnswers || [];
        const pick = answers[Math.floor(Math.random() * answers.length)];
        const res = submitPredefined(baseUrl, token, sub.id, q.id, pick.id, 3);
        if (res.status !== 'accepted') {
            return null;
        }
    }
    return sub.id;
}

const FINALIZE = `mutation FinalizeQuiz($submissionId: ID!) {
  finalizeQuiz(submissionId: $submissionId) { id completedAt score pointsAwarded }
}`;

function finalizeBatch(token, submissionIds, name) {
    const reqs = submissionIds.map((id) => ({
        method: 'POST',
        url: `${baseUrl}/graphql`,
        body: JSON.stringify({ query: FINALIZE, variables: { submissionId: id } }),
        params: { headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` }, tags: { name } },
    }));
    return http.batch(reqs).map((r) => {
        try {
            const body = JSON.parse(r.body);
            return r.status === 200 && body.data && body.data.finalizeQuiz && !body.errors;
        } catch {
            return false;
        }
    });
}

// Profile progress vs. what this player finalized (done: set of QC numbers)
function checkProgress(token, done) {
    const data = profilePage(baseUrl, token);
    const list = data && data.myCurrentProject && data.myCurrentProject.achievements;
    if (!list) {
        return;
    }
    for (const a of list) {
        const fx = FIXTURE[a.id];
        if (!fx) continue;
        const count = fx.list.filter((n) => done.has(n)).length;
        const expectAward = fx.awardable && count >= fx.needed;
        progressChecked.add(1);
        if (a.__typename !== 'QuizCountAchievement' || a.totalItems !== fx.needed
            || a.completedItemCount !== Math.min(count, fx.needed)) {
            progressMismatch.add(1);
            console.error(`progress ${a.id}: got ${a.completedItemCount}/${a.totalItems} expected ${Math.min(count, fx.needed)}/${fx.needed} (done ${[...done]})`);
        }
        if (Boolean(a.achievedAt) !== expectAward) {
            awardMismatch.add(1);
            console.error(`award ${a.id}: achievedAt=${a.achievedAt} expected ${expectAward} (done ${[...done]})`);
        }
    }
}

export function player() {
    const idx = exec.scenario.iterationInTest * shards + shard;
    if (idx >= tokens.length || idx >= users) {
        return;
    }
    const token = maybeAuthDance(baseUrl, tokens[idx].token, auth0TokenFor(idx, tokens[idx].userId));
    coldLoad(baseUrl, token, () => profilePage(baseUrl, token, 'ProfilePageCold'));

    const plan = shuffle(QC.slice()).slice(0, planSize());
    const done = new Set();
    const parallel = plan.length >= 2 && Math.random() < parallelFraction;
    const serial = parallel ? plan.slice(0, plan.length - 2) : plan;

    for (const qc of serial) {
        const subId = playQuiz(token, qc);
        if (!subId) {
            quizFailures.add(1);
            return;
        }
        if (Math.random() < doubleFraction) {
            doubleFinalizes.add(1);
            const oks = finalizeBatch(token, [subId, subId], 'FinalizeQuizDouble');
            if (oks.every(Boolean)) {
                doubleFinalizeBothOk.add(1);
            }
            if (!oks.some(Boolean)) {
                quizFailures.add(1);
                return;
            }
        } else if (!finalizeQuiz(baseUrl, token, subId)) {
            quizFailures.add(1);
            return;
        }
        done.add(qc.n);
        completions.add(1);
        if (Math.random() < profileFraction) {
            checkProgress(token, done);
        }
    }
    if (parallel) {
        const pair = plan.slice(plan.length - 2);
        const ids = pair.map((qc) => playQuiz(token, qc));
        if (ids.some((id) => !id)) {
            quizFailures.add(1);
            return;
        }
        parallelFinalizes.add(1);
        const oks = finalizeBatch(token, ids, 'FinalizeQuizParallel');
        oks.forEach((ok, i) => {
            if (ok) {
                done.add(pair[i].n);
                completions.add(1);
            } else {
                quizFailures.add(1);
            }
        });
        checkProgress(token, done);
    }
    if (!done.has(6) && Math.random() < unfinishedFraction) {
        if (playQuiz(token, QC[5])) {
            unfinished.add(1);
        }
    }
    if (Math.random() < profileFraction) {
        checkProgress(token, done);
    }
}

const CREATE = `mutation CreateQuizCountAchievement($input: CreateQuizCountAchievementInput!) {
  createQuizCountAchievement(input: $input) { id totalItems awardedUserCount }
}`;
const UPDATE = `mutation UpdateQuizCountAchievement($id: ID!, $input: UpdateQuizCountAchievementInput!) {
  updateQuizCountAchievement(id: $id, input: $input) { id totalItems awardedUserCount }
}`;
const RECALC = `mutation Recalc($projectId: ID!, $achievementId: ID!) {
  recalculateQuizCountAchievements(projectId: $projectId, achievementId: $achievementId) { awarded }
}`;

function adminCall(query, variables, name, field) {
    const started = Date.now();
    const res = graphqlRequest(baseUrl, query, variables, adminToken, name, { tags: { name, kind: 'admin' }, timeout: '10m' });
    const ms = Date.now() - started;
    const ok = checkGraphQLResponse(res, name);
    const data = parseResponse(res);
    if (!ok || !data) {
        adminFailures.add(1);
        console.error(`${name} failed after ${ms}ms: ${res.status} ${String(res.body).slice(0, 300)}`);
        return { ms, value: null };
    }
    return { ms, value: data[field] };
}

export function admin(data) {
    sleepUntil(data.t0 + backfillAt * 1000);
    const created = adminCall(CREATE, {
        input: {
            name: 'LT QC backfill 2 of 4', descriptionPending: 'Complete 2', descriptionCompleted: 'Done',
            notificationText: 'Backfill', imagePending: '', imageCompleted: '', projectId, points: 15,
            hidden: false, quizIds: QC.slice(0, 4).map((q) => q.quiz), requiredCount: 2,
        },
    }, 'CreateQuizCountAchievement', 'createQuizCountAchievement');
    if (!created.value) return;
    backfillMs.add(created.ms, { op: 'create' });
    backfillAwarded.add(created.value.awardedUserCount, { op: 'create' });
    console.log(`backfill create: ${created.ms}ms, ${created.value.awardedUserCount} holders`);

    sleepUntil(data.t0 + updateAt * 1000);
    const updated = adminCall(UPDATE, {
        id: created.value.id,
        input: { quizIds: QC.slice(0, 5).map((q) => q.quiz), requiredCount: 2 },
    }, 'UpdateQuizCountAchievement', 'updateQuizCountAchievement');
    if (updated.value) {
        backfillMs.add(updated.ms, { op: 'update' });
        console.log(`backfill update: ${updated.ms}ms, ${updated.value.awardedUserCount} holders`);
    }

    sleepUntil(data.t0 + endAt * 1000);
    const locked = lockAndFinish(baseUrl, adminToken, QC[5].session, 'lock');
    if (!locked.ok) adminFailures.add(1);
    console.log(`QC6 locked (auto-submit) in ${locked.ms}ms`);
    const recalc = adminCall(RECALC, { projectId, achievementId: created.value.id },
        'RecalculateQuizCountAchievements', 'recalculateQuizCountAchievements');
    if (recalc.value) {
        recalcMissed.add(recalc.value.awarded);
        console.log(`recalculate after the run: ${recalc.ms}ms, awarded ${recalc.value.awarded} the live path missed`);
    }
}

export function setup() {
    if (!adminToken) {
        throw new Error('config.json has no adminToken');
    }
    const start = __ENV.START_EPOCH_MS ? parseInt(__ENV.START_EPOCH_MS) : Date.now();
    sleepUntil(start);
    console.log(`Quiz count marathon: ${users} users over ${arrival}s (shard ${shard + 1}/${shards}); backfill at +${backfillAt}s, update at +${updateAt}s, end at +${endAt}s`);
    return { t0: start };
}
