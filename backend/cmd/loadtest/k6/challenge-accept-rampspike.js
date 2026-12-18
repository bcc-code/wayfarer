import { SharedArray } from 'k6/data';
import { sleep, check } from 'k6';
import exec from 'k6/execution';
import { Counter, Trend } from 'k6/metrics';

import { parseResponse } from './lib/graphql.js';
import { authDance, getMe, currentProject, getFirebaseToken } from './queries/bootstrap.js';
import { challengePage, enrollInChallenge } from './queries/challenge.js';
import { activeChallengesPage } from './queries/challenges.js';
import { profilePage } from './queries/profile-page.js';
import { startQuizSession } from './queries/quiz.js';

// Login + accept-a-challenge stampede at camp scale: the front-loaded curve of
// the other rampspikes (cumulative 1k@1s, 5k@2s, 8k@4s, 10k@10s). The project
// has 8 open QuizChallenges with pre-made OPEN sessions
// (bench/challenge_box.sh reset), and every player accepts the same one.
// Everyone is pre-enrolled in all 8, so EnrollInChallenge is a re-enroll.
//
// Every player logs in: the Auth0 exchange (GET /token) for a Wayfarer JWT
// (LOGIN_FRACTION, default 1). Then, by FULL_FRACTION (default 0.2):
//
//   QR   /challenges/<id>?enroll=true: GetMe + CurrentProject + ChallengePage,
//        EnrollInChallenge, ChallengePage refetch
//   full home (GetMe + CurrentProject + ProfilePage), tap Challenges
//        (ActiveChallengesPage: the 8 challenges), tap the target
//        (ChallengePage). The app only enrolls on ?enroll=true, so this path
//        does not call EnrollInChallenge; opening the page starts the quiz.
//
// As in the app (QuizChallenge.vue needsToStartQuiz), a challenge page that
// shows an OPEN session and no active submission starts the quiz:
// StartQuizSession. On the QR path that happens after the enroll refetch
// (the page shows a loading state while enrolling). Nobody answers questions.
// "Accepted" = quiz started on both paths; QR also counts login_to_enrolled.
//
// Every request carries the VU tag path=qr|full, so latencies split by path.
// Counted failures (thresholds 0): login_failed, list_wrong (not 8 LT
// challenges), enroll_failed, not_enrolled (userEnrolledAt null on the
// refetch), start_failed.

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
    return [{ baseUrl: parsed.baseUrl }];
})[0];
const baseUrl = __ENV.BASE_URL || meta.baseUrl;

function num(name, fallback) {
    const v = __ENV[name];
    return v === undefined || v === '' ? fallback : parseFloat(v);
}
const challengeId = __ENV.CHALLENGE_ID || 'CL01LOADTESTCHAL000000000001';
const LT_PREFIX = 'CL01LOADTESTCHAL';
const LT_COUNT = 8;
const scale = num('RAMP_SCALE', 1);
const thinkScale = num('THINK_SCALE', 1);
const shards = Math.max(1, parseInt(__ENV.SHARDS || '1'));
const shard = parseInt(__ENV.SHARD || '0');
const fullFraction = num('FULL_FRACTION', 0.2);
const loginFraction = num('LOGIN_FRACTION', 1);

const loginFailed = new Counter('login_failed');
const listWrong = new Counter('list_wrong');
const enrollFailed = new Counter('enroll_failed');
const notEnrolled = new Counter('not_enrolled');
const startFailed = new Counter('start_failed');
const accepted = new Counter('accepted');
const quizStarted = new Counter('quiz_started');
const slotOverrun = new Counter('token_overrun');
// Login (first request) to enrolled and to quiz started, per path
const loginToEnrolled = new Trend('login_to_enrolled', true);
const loginToStarted = new Trend('login_to_quiz_started', true);

function phase(rate, timeUnit, duration, startTime, vus, tokenBase) {
    return {
        executor: 'constant-arrival-rate',
        rate: Math.max(1, Math.round((rate * scale) / shards)),
        timeUnit,
        duration,
        startTime,
        preAllocatedVUs: Math.max(10, Math.round((vus * scale) / shards)),
        maxVUs: Math.max(10, Math.round((vus * scale) / shards)),
        gracefulStop: '180s',
        env: { TOKEN_BASE: String(Math.round(tokenBase * scale)) },
        exec: 'journey',
        tags: { kind: 'play' },
    };
}

export const options = {
    scenarios: {
        burst1_1k_s1: phase(1000, '1s', '1s', '0s', 1200, 0),
        burst2_4k_s2: phase(4000, '1s', '1s', '1s', 4400, 1300),
        burst3_3k_s3s4: phase(3000, '2s', '2s', '2s', 3300, 6100),
        burst4_2k_s5s10: phase(2000, '6s', '6s', '4s', 2200, 9700),
    },
    setupTimeout: '10m',
    summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max', 'count'],
    thresholds: {
        'http_req_failed{kind:play}': ['rate<0.01'],
        graphql_errors: ['rate<0.01'],
        login_failed: ['count<1'],
        list_wrong: ['count<1'],
        enroll_failed: ['count<1'],
        not_enrolled: ['count<1'],
        start_failed: ['count<1'],
        token_overrun: ['count<1'],
        'http_req_duration{name:AuthCallback}': ['p(95)<2000'],
        'http_req_duration{name:ChallengePage}': ['p(95)<2000'],
        'http_req_duration{name:EnrollInChallenge}': ['p(95)<1000'],
        'http_req_duration{name:StartQuizSession}': ['p(95)<1000'],
    },
};

function think(lo, hi) {
    const s = (lo + Math.random() * (hi - lo)) * thinkScale;
    if (s > 0) sleep(s);
}

// The app starts the quiz when the page shows an OPEN session and no active
// submission (QuizChallenge.vue needsToStartQuiz)
function needsToStart(page) {
    const quiz = page && page.challenge && page.challenge.quiz;
    if (!quiz) return null;
    const session = quiz.userActiveSession;
    if (quiz.userActiveSubmission && quiz.userActiveSubmission.id) return null;
    return session && session.id && session.state === 'OPEN' ? session.id : null;
}

export function journey() {
    const tokenBase = parseInt(__ENV.TOKEN_BASE) || 0;
    const idx = tokenBase + exec.scenario.iterationInTest * shards + shard;
    if (idx >= tokens.length) {
        slotOverrun.add(1);
        console.error(`token slice overrun: ${idx} >= ${tokens.length}`);
        return;
    }
    const full = Math.random() < fullFraction;
    const path = full ? 'full' : 'qr';
    exec.vu.metrics.tags.path = path;
    const t0 = Date.now();

    // Login: Auth0 callback -> Wayfarer JWT
    let token = tokens[idx].token;
    if (Math.random() < loginFraction) {
        const auth0 = auth0TokenFor(idx, tokens[idx].userId);
        const minted = auth0 ? authDance(baseUrl, auth0) : null;
        if (!minted) {
            loginFailed.add(1);
            if (!auth0) console.error(`no Auth0 token for slot ${idx}`);
            return;
        }
        token = minted;
    }

    // Cold app load: the bootstrap queries and the landing page
    getMe(baseUrl, token);
    currentProject(baseUrl, token);
    let page = null;
    if (full) {
        profilePage(baseUrl, token);
        getFirebaseToken(baseUrl, token);
        think(1, 3);
        const list = parseResponse(activeChallengesPage(baseUrl, token));
        const items = (list && list.myCurrentProject && list.myCurrentProject.activeChallenges) || [];
        const lt = items.filter((c) => c.id.startsWith(LT_PREFIX));
        if (lt.length !== LT_COUNT || !lt.some((c) => c.id === challengeId)) {
            listWrong.add(1);
        }
        think(2, 5);
        page = parseResponse(challengePage(baseUrl, token, challengeId));
    } else {
        page = parseResponse(challengePage(baseUrl, token, challengeId));
        getFirebaseToken(baseUrl, token);
    }

    // Full path: a page with an OPEN session starts the quiz on load; the QR
    // path shows the loading state until enrolled, then the refetch decides
    let started = false;
    const start = (p) => {
        const sessionId = needsToStart(p);
        if (!sessionId || started) return;
        const sub = startQuizSession(baseUrl, token, sessionId);
        if (!sub || !sub.id) {
            startFailed.add(1);
            return;
        }
        started = true;
        quizStarted.add(1);
        loginToStarted.add(Date.now() - t0, { path });
    };
    if (full) {
        start(page);
        if (started) accepted.add(1);
        return;
    }

    const enrolled = enrollInChallenge(baseUrl, token, challengeId);
    if (!enrolled) {
        enrollFailed.add(1);
        return;
    }
    const refetch = parseResponse(challengePage(baseUrl, token, challengeId));
    const ok = check(refetch, {
        'refetch: userEnrolledAt set': (d) => !!(d && d.challenge && d.challenge.userEnrolledAt),
    });
    if (!ok) {
        notEnrolled.add(1);
        return;
    }
    loginToEnrolled.add(Date.now() - t0, { path });
    start(refetch);
    if (started) accepted.add(1);
}

export function setup() {
    const start = __ENV.START_EPOCH_MS ? parseInt(__ENV.START_EPOCH_MS) : Date.now();
    if (start < Date.now()) {
        console.warn(`START_EPOCH_MS is ${Math.round((Date.now() - start) / 1000)}s in the past: raise LOADTEST_START_DELAY`);
    }
    const s = (start - Date.now()) / 1000;
    if (s > 0) sleep(s);
    console.log(
        `challenge-accept rampspike (scale ${scale}, shard ${shard + 1}/${shards}): FULL_FRACTION ${fullFraction}, ` +
        `LOGIN_FRACTION ${loginFraction}; target ${challengeId} at ${baseUrl}`
    );
    return {};
}
