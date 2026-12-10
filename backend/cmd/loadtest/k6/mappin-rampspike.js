import { SharedArray } from 'k6/data';
import { sleep, check } from 'k6';
import exec from 'k6/execution';
import { Counter, Trend } from 'k6/metrics';

import { parseResponse } from './lib/graphql.js';
import { coldLoad } from './queries/bootstrap.js';
import { maybeAuthDance } from './lib/realism.js';
import { enrollInChallenge } from './queries/challenge.js';
import { finalizeQuiz } from './queries/quiz.js';
import {
    mappinPage, startMappinSession, submitPin, submitRaw, submitPinTwice, updatePin,
    submitPredefined, quizResults, expectedScore, quizQuestions,
} from './queries/mappin.js';
import { profilePage } from './queries/profile-page.js';
import { lockAndFinish } from './queries/session-admin.js';

// MAP_PIN ("find the position in the temple") at camp scale: the front-loaded
// QR stampede of the betting rampspike (cumulative 1k@1s, 5k@2s, 8k@4s,
// 10k@10s) on one OPEN session (bench/mappin_box.sh reset): 5 MAP_PIN
// questions (both modes, scoring edges) and 1 PREDEFINED.
//
// Per MAP_PIN question a player:
//   - drops a pin: near the answer, in the falloff ring, anywhere, or on a
//     deliberate edge (exact radii, polygon vertex/edge, map corners, the
//     exact .5 rounding case)
//   - moves it with updateQuizAnswer (UPDATE_FRACTION, sometimes twice)
//   - double taps (same pin, or two different pins: the first one wins)
//   - sends an invalid pin first (outside the map, a text answer), which must
//     be rejected
// SLOW_FRACTION of players are still answering at LOCK (auto-submitted), and
// ABANDON_FRACTION never finalize.
//
// The session timeline (from START_EPOCH_MS, the same on every shard):
// LOCK_AT_S the admin locks, FINISH_AT_S the admin finishes. Every connected
// player refetches the page on each (a Firestore ping), PING_JITTER_MS apart.
//
// Correctness, all counted (thresholds 0):
//   reveal_leak       correctPosition/correctArea before FINISHED, or
//                     pointsEarned/distance while OPEN, to a player
//   reveal_missing    after FINISHED: no correctPosition/correctArea, or
//                     after LOCKED: no pointsEarned on a finalized response
//   points_mismatch   pointsEarned after LOCK != the oracle for the final pin
//   pin_mismatch      the stored pin != the last accepted pin
//   invalid_accepted  an invalid answer was accepted
//   valid_rejected    a valid pin was rejected
//   double_tap_split  the two taps returned different responses or pins
//
// Screen: one manager VU polls quizResults every SCREEN_INTERVAL_S.
// PROFILE_FRACTION of players open the profile page (achievement progress)
// after finalizing.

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
const challengeId = __ENV.CHALLENGE_ID || 'CL01LOADTESTMAPPIN0000000000';
const quizId = __ENV.QUIZ_ID || 'QZ01LOADTESTMAPPIN0000000000';
const sessionId = __ENV.SESSION_ID || 'QN01LOADTESTMAPPIN0000000000';
const scale = num('RAMP_SCALE', 1);
const thinkScale = num('THINK_SCALE', 1);
const shards = Math.max(1, parseInt(__ENV.SHARDS || '1'));
const shard = parseInt(__ENV.SHARD || '0');
const lockAt = num('LOCK_AT_S', 150);
const finishAt = num('FINISH_AT_S', 180);
const pingJitterMs = num('PING_JITTER_MS', 1000);
const updateFraction = num('UPDATE_FRACTION', 0.4);
const doubleTapFraction = num('DOUBLE_TAP_FRACTION', 0.03);
const doubleTapDiffFraction = num('DOUBLE_TAP_DIFF_FRACTION', 0.02);
const invalidFraction = num('INVALID_FRACTION', 0.02);
const slowFraction = num('SLOW_FRACTION', 0.04);
const abandonFraction = num('ABANDON_FRACTION', 0.01);
const profileFraction = num('PROFILE_FRACTION', 0.5);
const screenInterval = num('SCREEN_INTERVAL_S', 5);
const refetchOn = (__ENV.REFETCH || '1') !== '0';
const correctRate = num('CORRECT_RATE', 0.6);
// A page is checked against the session state it reports itself
// (userActiveSession.state; its cache is dropped on every transition and
// states only move forward). A request overlapping a scheduled transition
// (+ STATE_MARGIN_S for the admin request and shard clock skew) is skipped:
// its state and reveal reads may straddle the commit.
const stateMargin = num('STATE_MARGIN_S', 3) * 1000;
// Managers always see the answers; the fixture's only one is the admin user
const MANAGER_IDS = ['US00000000000000000000000001'];

const quizCompletions = new Counter('quiz_completions');
const quizFailures = new Counter('quiz_failures');
const pinsSubmitted = new Counter('pins_submitted');
const pinsUpdated = new Counter('pins_updated');
const edgePins = new Counter('edge_pins');
const revealLeak = new Counter('reveal_leak');
const revealMissing = new Counter('reveal_missing');
const pointsMismatch = new Counter('points_mismatch');
const pinMismatch = new Counter('pin_mismatch');
const pointsChecked = new Counter('points_checked');
const invalidAccepted = new Counter('invalid_accepted');
const invalidRejected = new Counter('invalid_rejected');
const validRejected = new Counter('valid_rejected');
const doubleTapSplit = new Counter('double_tap_split');
const lateRejected = new Counter('late_rejected');
const autoSubmitExpected = new Counter('auto_submit_expected');
const refetchErrors = new Counter('refetch_errors');
const lockToVisible = new Trend('lock_to_points_visible', true);

function phase(rate, timeUnit, duration, startTime, vus, tokenBase) {
    return {
        executor: 'constant-arrival-rate',
        rate: Math.max(1, Math.round((rate * scale) / shards)),
        timeUnit,
        duration,
        startTime,
        preAllocatedVUs: Math.max(10, Math.round((vus * scale) / shards)),
        maxVUs: Math.max(10, Math.round((vus * scale) / shards)),
        gracefulStop: `${Math.ceil(finishAt + 120)}s`,
        env: { TOKEN_BASE: String(Math.round(tokenBase * scale)) },
        exec: 'journey',
        tags: { kind: 'play' },
    };
}

const scenarios = {
    burst1_1k_s1: phase(1000, '1s', '1s', '0s', 1200, 0),
    burst2_4k_s2: phase(4000, '1s', '1s', '1s', 4400, 1300),
    burst3_3k_s3s4: phase(3000, '2s', '2s', '2s', 3300, 6100),
    burst4_2k_s5s10: phase(2000, '6s', '6s', '4s', 2200, 9700),
};
if (shard === 0) {
    scenarios.admin = {
        executor: 'per-vu-iterations', vus: 1, iterations: 1,
        maxDuration: `${Math.ceil(finishAt + 300)}s`, exec: 'admin', tags: { kind: 'admin' },
    };
    if (screenInterval > 0) {
        scenarios.screen = {
            executor: 'per-vu-iterations', vus: 1, iterations: 1,
            maxDuration: `${Math.ceil(finishAt + 300)}s`, exec: 'screen', tags: { kind: 'screen' },
        };
    }
}

export const options = {
    scenarios,
    setupTimeout: '10m',
    thresholds: {
        'http_req_failed{kind:play}': ['rate<0.01'],
        graphql_errors: ['rate<0.01'],
        quiz_failures: ['count<20'],
        reveal_leak: ['count<1'],
        reveal_missing: ['count<1'],
        points_mismatch: ['count<1'],
        pin_mismatch: ['count<1'],
        invalid_accepted: ['count<1'],
        valid_rejected: ['count<1'],
        double_tap_split: ['count<1'],
        refetch_errors: ['count<1'],
        state_stale: ['count<1'],
        'http_req_duration{name:ChallengePage}': ['p(95)<1000'],
        'http_req_duration{name:StartQuizSession}': ['p(95)<1000'],
        'http_req_duration{name:SubmitPin}': ['p(95)<500'],
        'http_req_duration{name:UpdatePin}': ['p(95)<500'],
        'http_req_duration{name:FinalizeQuiz}': ['p(95)<1000'],
        'http_req_duration{name:ChallengePageAfterLock}': ['p(95)<2000'],
        'http_req_duration{name:ChallengePageAfterFinish}': ['p(95)<2000'],
    },
};

function sleepUntil(epochMs) {
    const s = (epochMs - Date.now()) / 1000;
    if (s > 0) sleep(s);
}

function randInt(lo, hi) {
    return lo + Math.floor(Math.random() * (hi - lo + 1));
}
function clamp(v, lo, hi) {
    return Math.max(lo, Math.min(hi, v));
}

function configOf(q) {
    const cfg = {
        scoringMode: q.scoringMode,
        points: q.points,
        w: q.mapWidth,
        h: q.mapHeight,
        full: q.fullPointsRadius,
        zero: q.zeroPointsRadius,
    };
    return cfg;
}

// Correct geometry per question, from the manager view in setup()
function edgeCases(cfg, geo) {
    const { w, h } = cfg;
    const pts = [{ x: 0, y: 0 }, { x: w, y: h }, { x: 0, y: h }, { x: w, y: 0 }];
    if (cfg.scoringMode === 'POINT_RADIUS') {
        const t = geo.target;
        const inward = (dx, dy) => ({
            x: clamp(t.x + (t.x + dx <= w ? dx : -dx), 0, w),
            y: clamp(t.y + (t.y + dy <= h ? dy : -dy), 0, h),
        });
        pts.push({ x: t.x, y: t.y });
        for (const r of [cfg.full, cfg.full + 1, cfg.zero - 1, cfg.zero, Math.floor((cfg.full + cfg.zero) / 2)]) {
            pts.push(inward(r, 0), inward(0, r));
        }
        // Pythagorean offsets: exact integer distances off the axes
        for (const k of [1, 5, 10, 20, 40]) {
            pts.push(inward(3 * k, 4 * k), inward(4 * k, 3 * k));
        }
    } else {
        const poly = geo.polygon;
        for (let i = 0; i < poly.length; i += Math.max(1, Math.floor(poly.length / 12))) {
            const a = poly[i];
            const b = poly[(i + 1) % poly.length];
            pts.push({ x: a.x, y: a.y });
            if ((a.x + b.x) % 2 === 0 && (a.y + b.y) % 2 === 0) {
                pts.push({ x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 });
            }
            pts.push({ x: clamp(a.x + 1, 0, w), y: a.y }, { x: clamp(a.x - 1, 0, w), y: a.y });
            pts.push({ x: a.x, y: clamp(a.y + 1, 0, h) }, { x: a.x, y: clamp(a.y - 1, 0, h) });
        }
    }
    return pts;
}

function pickPin(cfg, geo) {
    const { w, h } = cfg;
    const roll = Math.random();
    if (roll < 0.15) {
        edgePins.add(1);
        const list = geo.edges;
        return list[Math.floor(Math.random() * list.length)];
    }
    if (roll < 0.3) {
        return { x: randInt(0, w), y: randInt(0, h) };
    }
    if (cfg.scoringMode === 'POINT_RADIUS') {
        const t = geo.target;
        const r = Math.random() < correctRate ? Math.random() * cfg.full : cfg.full + Math.random() * (cfg.zero - cfg.full) * 1.2;
        const a = Math.random() * 2 * Math.PI;
        return { x: clamp(Math.round(t.x + r * Math.cos(a)), 0, w), y: clamp(Math.round(t.y + r * Math.sin(a)), 0, h) };
    }
    // POLYGON: around the area's bounding box
    const xs = geo.polygon.map((p) => p.x);
    const ys = geo.polygon.map((p) => p.y);
    return {
        x: clamp(randInt(Math.min(...xs) - 50, Math.max(...xs) + 50), 0, w),
        y: clamp(randInt(Math.min(...ys) - 50, Math.max(...ys) + 50), 0, h),
    };
}

const stateStale = new Counter('state_stale');

// The scheduled state at epoch ms t
function scheduledAt(t, lockMs, finishMs) {
    return t < lockMs ? 'OPEN' : t < finishMs ? 'LOCKED' : 'FINISHED';
}

// The state to check a page against: what it reports, or null when the
// request overlapped a transition window
function stateDuring(pageData, startMs, endMs, lockMs, finishMs) {
    for (const t of [lockMs, finishMs]) {
        if (startMs <= t + stateMargin && endMs >= t - 500) {
            return null;
        }
    }
    const quiz = pageData && pageData.challenge && pageData.challenge.quiz;
    const reported = quiz && quiz.userActiveSession ? quiz.userActiveSession.state : null;
    const scheduled = scheduledAt(startMs, lockMs, finishMs);
    if (reported !== scheduled) {
        // e.g. still OPEN well after the lock: a stale session state
        stateStale.add(1, { reported: String(reported), scheduled });
        console.error(`page reports session ${reported}, scheduled ${scheduled}`);
        return null;
    }
    return reported;
}

function samePin(a, b) {
    return a && b && a.x === b.x && a.y === b.y;
}

// Visibility checks on a page; state is what the server should be in
// ('OPEN', 'LOCKED', 'FINISHED'). Returns the finalized submission or null.
function checkPage(data, state, finalPins, geoById, tag) {
    const quiz = data && data.challenge && data.challenge.quiz;
    if (!quiz || state === null) {
        return quiz ? (quiz.userSubmissions || []).find((s) => s.completedAt) || null : null;
    }
    const subs = quiz.userSubmissions || [];
    for (const sub of subs) {
        for (const q of sub.orderedQuestions || []) {
            if (q.__typename !== 'MapPinQuestion') continue;
            const revealed = q.correctPosition !== null || q.correctArea !== null;
            if (revealed && state !== 'FINISHED') {
                revealLeak.add(1, { field: 'geometry', at: tag });
            }
            if (state === 'FINISHED' && !revealed) {
                revealMissing.add(1, { field: 'geometry', at: tag });
            }
            if (revealed && state === 'FINISHED') {
                const geo = geoById[q.id];
                const ok = q.scoringMode === 'POLYGON'
                    ? q.correctArea && q.correctArea.length === geo.polygon.length
                    : samePin(q.correctPosition, geo.target);
                if (!ok) revealMissing.add(1, { field: 'geometry_wrong', at: tag });
            }
        }
        for (const r of sub.responses || []) {
            if (r.__typename !== 'MapPinResponse') continue;
            const hasPoints = r.pointsEarned !== null || r.distance !== null;
            if (state === 'OPEN' && hasPoints) {
                revealLeak.add(1, { field: 'points', at: tag });
            }
            if (state !== 'OPEN' && sub.completedAt && r.pointsEarned === null) {
                revealMissing.add(1, { field: 'points', at: tag });
            }
            const final = finalPins[r.question.id];
            if (final && !samePin(r.submittedPosition, final)) {
                pinMismatch.add(1);
                console.error(`pin mismatch on ${r.question.id}: stored ${JSON.stringify(r.submittedPosition)} expected ${JSON.stringify(final)}`);
            }
            if (state !== 'OPEN' && r.pointsEarned !== null && final) {
                const geo = geoById[r.question.id];
                const exp = expectedScore(geo.cfg, r.submittedPosition);
                pointsChecked.add(1);
                if (exp.points !== r.pointsEarned) {
                    pointsMismatch.add(1);
                    console.error(`points mismatch on ${r.question.id} pin ${JSON.stringify(r.submittedPosition)}: got ${r.pointsEarned} expected ${exp.points} (d=${exp.distance})`);
                }
            }
        }
    }
    return subs.find((s) => s.completedAt) || null;
}

function answerPin(token, submissionId, q, geo, finalPins, thinkSeconds, manager, lockMs) {
    const cfg = geo.cfg;
    const t = Math.round(thinkSeconds);
    if (Math.random() < invalidFraction) {
        const bad = [
            { mapPosition: { x: cfg.w + 1, y: 0 } },
            { mapPosition: { x: -1, y: randInt(0, cfg.h) } },
            { mapPosition: { x: randInt(0, cfg.w), y: cfg.h + 1 } },
            { textResponse: 'here' },
            { mapPosition: { x: 1, y: 1 }, textResponse: 'here' },
        ][randInt(0, 4)];
        const res = submitRaw(baseUrl, token, submissionId, { questionId: q.id, timeSpentSeconds: t, ...bad }, 'SubmitPinInvalid');
        if (res.status === 'accepted') {
            invalidAccepted.add(1);
            console.error(`invalid answer accepted on ${q.id}: ${JSON.stringify(bad)}`);
            if (bad.mapPosition) finalPins[q.id] = bad.mapPosition;
            return res.data;
        } else if (res.status === 'rejected') {
            invalidRejected.add(1);
        }
    }

    const roll = Math.random();
    const pin = pickPin(cfg, geo);
    let res;
    if (roll < doubleTapFraction + doubleTapDiffFraction) {
        const pins = roll < doubleTapFraction ? [pin, pin] : [pin, pickPin(cfg, geo)];
        const results = submitPinTwice(baseUrl, token, submissionId, q.id, pins, t, 'SubmitPinDoubleTap');
        const ok = results.filter((r) => r.status === 'accepted' && r.data);
        if (ok.length !== 2) {
            for (const r of results) {
                if (r.status === 'rejected') validRejected.add(1);
            }
            if (ok.length === 0) return null;
        } else if (ok[0].data.id !== ok[1].data.id || !samePin(ok[0].data.submittedPosition, ok[1].data.submittedPosition)) {
            doubleTapSplit.add(1);
            console.error(`double tap split on ${q.id}: ${JSON.stringify(ok.map((r) => r.data))}`);
        }
        res = ok[0];
        // The stored pin is what the server says it kept (first tap wins)
        finalPins[q.id] = res.data.submittedPosition;
    } else {
        res = submitPin(baseUrl, token, submissionId, q.id, pin, t);
        if (res.status !== 'accepted' || !res.data) {
            if (res.status === 'rejected') {
                validRejected.add(1);
                console.error(`valid pin rejected on ${q.id} ${JSON.stringify(pin)}: ${res.message}`);
            }
            return null;
        }
        if (!samePin(res.data.submittedPosition, pin)) {
            pinMismatch.add(1);
        }
        finalPins[q.id] = pin;
    }
    pinsSubmitted.add(1);
    if (!manager && (res.data.pointsEarned !== null || res.data.distance !== null)) {
        revealLeak.add(1, { field: 'points', at: 'submit' });
    }

    if (Math.random() < updateFraction) {
        const moves = Math.random() < 0.25 ? 2 : 1;
        for (let m = 0; m < moves; m++) {
            sleep((1 + Math.random() * 4) * thinkScale);
            if (Date.now() >= lockMs - 1000) {
                break; // the app stops taking answers at LOCK
            }
            const moved = pickPin(cfg, geo);
            const up = updatePin(baseUrl, token, res.data.id, moved);
            if (up.status === 'accepted' && up.data) {
                pinsUpdated.add(1);
                finalPins[q.id] = moved;
                if (!samePin(up.data.submittedPosition, moved)) pinMismatch.add(1);
                if (!manager && (up.data.pointsEarned !== null || up.data.distance !== null)) {
                    revealLeak.add(1, { field: 'points', at: 'update' });
                }
            } else if (up.status === 'rejected' && /LOCKED|FINISHED/.test(up.message)) {
                lateRejected.add(1); // raced the LOCK: the right answer
            } else if (up.status === 'rejected') {
                validRejected.add(1);
                console.error(`valid pin update rejected on ${q.id}: ${up.message}`);
            }
        }
    }
    return res.data;
}

export function journey(data) {
    const tokenBase = parseInt(__ENV.TOKEN_BASE) || 0;
    const iteration = exec.scenario.iterationInTest;
    const idx = tokenBase + iteration * shards + shard;
    if (idx >= tokens.length) {
        quizFailures.add(1);
        console.error(`token slice overrun: ${idx} >= ${tokens.length}`);
        return;
    }
    const t0 = data.t0;
    const lockMs = t0 + lockAt * 1000;
    const finishMs = t0 + finishAt * 1000;
    let token = maybeAuthDance(baseUrl, tokens[idx].token, auth0TokenFor(idx, tokens[idx].userId));
    const manager = MANAGER_IDS.includes(tokens[idx].userId);
    // Loads the page and runs the checks for the state the request saw
    const timedPage = (name, finalPins, tag, extraParams) => {
        const started = Date.now();
        const res = mappinPage(baseUrl, token, challengeId, name, extraParams);
        const pageData = parseResponse(res);
        const state = manager ? null : stateDuring(pageData, started, Date.now(), lockMs, finishMs);
        return { data: pageData, sub: checkPage(pageData, state, finalPins, data.geo, tag) };
    };

    let cold = null;
    coldLoad(baseUrl, token, () => {
        const started = Date.now();
        cold = mappinPage(baseUrl, token, challengeId);
        const coldData = parseResponse(cold);
        checkPage(coldData, manager ? null : stateDuring(coldData, started, Date.now(), lockMs, finishMs), {}, data.geo, 'cold');
        return cold;
    });
    enrollInChallenge(baseUrl, token, challengeId);
    const page = parseResponse(mappinPage(baseUrl, token, challengeId));
    const quiz = page && page.challenge && page.challenge.quiz;
    if (!quiz || !quiz.userActiveSession) {
        quizFailures.add(1);
        console.error(`no active session on ${challengeId}`);
        return;
    }
    const submission = startMappinSession(baseUrl, token, quiz.userActiveSession.id);
    if (!submission || !submission.orderedQuestions || submission.orderedQuestions.length === 0) {
        quizFailures.add(1);
        console.error('failed to start the quiz session');
        return;
    }

    const slow = Math.random() < slowFraction;
    const abandon = !slow && Math.random() < abandonFraction;
    const finalPins = {};
    for (const q of submission.orderedQuestions) {
        if (Date.now() >= lockMs - 1000) {
            break; // the session locks: the app stops taking answers
        }
        const thinkSeconds = (5 + Math.random() * 10) * thinkScale * (slow ? 6 : 1);
        sleep(thinkSeconds);
        if (Date.now() >= lockMs - 1000) {
            break;
        }
        if (q.__typename === 'MapPinQuestion') {
            const geo = data.geo[q.id];
            for (const f of ['correctPosition', 'correctArea']) {
                if (!manager && q[f] !== null && q[f] !== undefined) revealLeak.add(1, { field: 'geometry', at: 'start' });
            }
            answerPin(token, submission.id, q, geo, finalPins, thinkSeconds, manager, lockMs);
        } else if (q.__typename === 'PredefinedQuestion') {
            const answers = q.predefinedAnswers;
            const pick = Math.random() < correctRate ? answers.find((a) => a.answerOrder === 1) : answers[randInt(0, answers.length - 1)];
            const res = submitPredefined(baseUrl, token, submission.id, q.id, pick.id, Math.round(thinkSeconds));
            if (!manager && res.status === 'accepted' && res.data && res.data.isCorrect !== null) {
                revealLeak.add(1, { field: 'isCorrect', at: 'submit' });
            }
        }
    }

    let finalized = null;
    if (slow || abandon || Date.now() >= lockMs - 1000) {
        autoSubmitExpected.add(1);
    } else {
        finalized = finalizeQuiz(baseUrl, token, submission.id);
        if (!finalized) {
            quizFailures.add(1);
            return;
        }
        quizCompletions.add(1);
        check(finalized, { 'quiz completed': (f) => Boolean(f.completedAt) });
        timedPage('ChallengePageAfterFinalize', finalPins, 'finalize');
        if (Math.random() < profileFraction) {
            profilePage(baseUrl, token);
        }
    }
    if (abandon || !refetchOn) {
        return;
    }

    // Firestore pings on LOCK and FINISH: the app refetches the page
    // A player still asleep past FINISH skips the LOCK ping, as the app
    // would only see the latest state
    if (Date.now() < finishMs) {
        sleepUntil(lockMs + stateMargin + 500 + Math.random() * pingJitterMs);
        const locked = timedPage('ChallengePageAfterLock', finalPins, 'lock', {
            tags: { name: 'ChallengePageAfterLock', kind: 'refetch' }, timeout: '60s',
        });
        if (!locked.data) {
            refetchErrors.add(1);
        } else if (locked.sub) {
            lockToVisible.add(Date.now() - lockMs);
        }
    }
    sleepUntil(finishMs + stateMargin + 500 + Math.random() * pingJitterMs);
    const finished = timedPage('ChallengePageAfterFinish', finalPins, 'finish', {
        tags: { name: 'ChallengePageAfterFinish', kind: 'refetch' }, timeout: '60s',
    });
    if (!finished.data) {
        refetchErrors.add(1);
    }
}

export function admin(data) {
    sleepUntil(data.t0 + lockAt * 1000);
    const locked = lockAndFinish(baseUrl, adminToken, sessionId, 'lock');
    console.log(`LOCK ${locked.ok ? 'ok' : 'FAILED'} in ${locked.ms}ms`);
    sleepUntil(data.t0 + finishAt * 1000);
    const finished = lockAndFinish(baseUrl, adminToken, sessionId, 'finish');
    console.log(`FINISH ${finished.ok ? 'ok' : 'FAILED'} in ${finished.ms}ms`);
}

export function screen(data) {
    const end = data.t0 + (finishAt + 30) * 1000;
    while (Date.now() < end) {
        const started = Date.now();
        quizResults(baseUrl, adminToken, quizId);
        const left = screenInterval * 1000 - (Date.now() - started);
        if (left > 0) sleep(left / 1000);
    }
}

// The correct geometry, read as a manager (the admin token), so the oracle and
// the reveal checks know the answers without hard-coding the fixture
export function setup() {
    if (!adminToken) {
        throw new Error('config.json has no adminToken: tokengen -admin-user US00000000000000000000000001');
    }
    const questions = quizQuestions(baseUrl, adminToken, quizId);
    if (!questions) {
        throw new Error(`cannot read ${quizId} as the admin: run bench/mappin_box.sh reset first`);
    }
    const geo = {};
    for (const q of questions) {
        if (q.__typename !== 'MapPinQuestion') continue;
        const cfg = configOf(q);
        if (q.scoringMode === 'POLYGON') {
            cfg.polygon = q.correctArea;
        } else {
            cfg.target = q.correctPosition;
        }
        if (!cfg.polygon && !cfg.target) {
            throw new Error(`no geometry for ${q.id} as a manager`);
        }
        const g = { cfg, target: cfg.target || null, polygon: cfg.polygon || null };
        g.edges = edgeCases(cfg, g);
        geo[q.id] = g;
    }
    const start = __ENV.START_EPOCH_MS ? parseInt(__ENV.START_EPOCH_MS) : Date.now();
    if (start < Date.now()) {
        console.warn(`START_EPOCH_MS is ${Math.round((Date.now() - start) / 1000)}s in the past: raise LOADTEST_START_DELAY`);
    }
    // Every shard starts its arrivals at the same moment
    sleepUntil(start);
    console.log(
        `MAP_PIN rampspike (scale ${scale}, shard ${shard + 1}/${shards}): ${Object.keys(geo).length} map questions; ` +
        `LOCK at +${lockAt}s, FINISH at +${finishAt}s; target ${baseUrl}`
    );
    return { t0: start, geo };
}
