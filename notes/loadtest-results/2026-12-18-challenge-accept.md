# Login + accept-a-challenge spike at 10k (2026-12-18)

10,000 users log in (every one through the Auth0 exchange, `GET /token`) and
accept the same one of 8 open quiz challenges, using the standard
front-loaded stampede (cumulative 1k@1s, 5k@2s, 8k@4s, 10k@10s). Report with
charts: https://claude.ai/artifact/Wn9Z81CZzzw5hgHQfEhdNR

## Setup

- **Boxes:** three Hetzner 16 vCPU / 61 GB, Debian 13, Helsinki. The server
  is a prod copy (`ansible/loadtest.yml`, `wayfarer@blue`, Postgres 17 on
  loopback, TLS on the box). Two k6 generators run one shard each. These are
  bigger than prod (Ryzen 5 3600, 6C/12T). Prod env, `GOMEMLIMIT=12GiB`.
- **Commit:** `2a219d3e` (main) plus the new scripts below.
- **Data:** `betting_box.sh seed` (13,162 users, 484k journal rows), then
  `bench/challenge_box.sh reset`. It creates 8 quiz challenges, each with 2
  questions and a pre-made OPEN session for all users, and enrolls every user
  in all 8, so the run's `enrollInChallenge` is an idempotent re-enroll.
- **Journeys** (`k6/challenge-accept-rampspike.js`, every user logs in first):
  - QR link (`?enroll=true`): GetMe, CurrentProject, ChallengePage,
    EnrollInChallenge, ChallengePage refetch, StartQuizSession.
  - Full: GetMe, CurrentProject, ProfilePage, 1–3 s, ActiveChallengesPage,
    2–5 s, ChallengePage, StartQuizSession.
  - The app starts the quiz when the page shows an OPEN session and no
    submission (`QuizChallenge.vue` needsToStartQuiz), so k6 does too. The
    app does not enroll from the list, so the full path doesn't.
- **Runner:** `scripts/loadtest-challenge.sh {config,smoke,run,check}`.

## Results

Both runs: 0 failed requests, 0 dropped arrivals, and every correctness
counter at 0. Each run ended with exactly one quiz submission per user on the
target quiz and none on the other 7, and 0 deadlocks.

### Mix: 80% QR, 20% full (`chal-mix-20261218T124044Z`, 9,874 arrivals)

| Request | count | p50 | p95 | p99 | max |
|---|---|---|---|---|---|
| AuthCallback (login) | 9,874 | 3.8 ms | 70 ms | 106 ms | 164 ms |
| GetMe | 9,874 | 47 ms | 252 ms | 406 ms | 503 ms |
| CurrentProject | 9,874 | 258 ms | 891 ms | 1.20 s | 1.76 s |
| ProfilePage | 2,001 | 31 ms | 140 ms | 193 ms | 257 ms |
| ActiveChallengesPage | 2,001 | 21 ms | 659 ms | 927 ms | 1.15 s |
| ChallengePage (incl. refetch) | 17,747 | 103 ms | 418 ms | 568 ms | 1.02 s |
| EnrollInChallenge | 7,873 | 49 ms | 312 ms | 460 ms | 822 ms |
| StartQuizSession | 9,874 | 16 ms | 70 ms | 138 ms | 295 ms |

- End to end, QR path: login → quiz started p50 0.90 s, p95 1.95 s, max 2.84 s.
- Full path: login → quiz started p50 6.2 s, p95 7.9 s. This includes 3–8 s of think time.
- Peaks: the server box was 95% busy (server 905%, Postgres 715% of 1600%),
  RSS 3.7 GB, and k6 reached 1,265% of 1600% on each generator.

### 100% full path (`chal-full-20261218T124431Z`, 10,029 arrivals)

| Request | count | p50 | p95 | p99 | max |
|---|---|---|---|---|---|
| AuthCallback (login) | 10,029 | 3.0 ms | 41 ms | 66 ms | 117 ms |
| GetMe | 10,029 | 11 ms | 69 ms | 95 ms | 123 ms |
| CurrentProject | 10,029 | 28 ms | 121 ms | 233 ms | 312 ms |
| ProfilePage | 10,029 | 15 ms | 60 ms | 84 ms | 121 ms |
| ActiveChallengesPage | 10,029 | 42 ms | 225 ms | 286 ms | 424 ms |
| ChallengePage | 10,029 | 18 ms | 67 ms | 85 ms | 239 ms |
| StartQuizSession | 10,029 | 12 ms | 15 ms | 19 ms | 96 ms |

- End to end: login → quiz started p50 5.7 s, p95 7.5 s, including think time.
- Peaks: the server box was 91% busy (server 835%, Postgres 799%), RSS 4.7 GB.

### Half scale: 5k users, same curve at half the rate

| | Mix 5k (`chal-mix-5k-20261218T125156Z`) | Full 5k (`chal-full-5k-20261218T125330Z`) |
|---|---|---|
| Users / failed requests | 5,006 / 0 | 5,004 / 0 |
| AuthCallback p95 | 4.3 ms | 2.8 ms |
| GetMe p95 | 11 ms | 7.4 ms |
| CurrentProject p50 / p95 / p99 | 15 / 35 / 231 ms | 14 / 19 / 209 ms |
| ProfilePage p95 | 20 ms | 13 ms |
| ActiveChallengesPage p95 | 23 ms | 30 ms |
| ChallengePage p95 | 21 ms | 23 ms |
| EnrollInChallenge p95 | 17 ms | — |
| StartQuizSession p95 | 22 ms | 14 ms |
| Login → quiz started (QR) p50 / p95 | 71 / 142 ms | — |
| Server box busy peak | 61% | 47% |

At half the rate the box stays out of saturation, and every request is near
its idle cost. Going from 5k to 10k takes the QR path's login → quiz started
p95 from 0.14 s to 1.95 s: the 10k latencies are queueing on a saturated box.
CurrentProject's 200–300 ms tail (p99) comes from second 0 alone. The first
requests wait for one cold build of the full player leaderboard (about 300 ms).
k6's CurrentProject asked for `leaderboard(entityType: PERSONS, first: 1)
{ totalCount }`, which the app doesn't send, so this is a k6 artifact.
`k6/queries/bootstrap.js` now sends the app's `leaderboards { id }`.

## Observations

- **Login is cheap.** The Auth0 exchange stays under 120 ms max at the
  4k/s peak.
- **CurrentProject pays for `activeChallengesCount`.** On an idle server,
  with a cold per-user cache, it costs about 15 ms per user. It builds the
  whole active-challenges list (`getFilteredChallenges`) in about six
  dataloader rounds that wait on each other, translations and the
  enrollment sort included, only to count it. Every user of a login stampede
  misses the per-user cache.
- **The QR path is harder on the server than the full path.** The work per
  user is about the same: on an idle server it's ~45 ms for QR vs ~57 ms for
  the full path. The QR path sends all 7 requests on arrival, so the mix
  puts 44k requests into the first 4 s. The full path's think time keeps that
  to 35k. CurrentProject is the slowest request in the mix
  (p95 0.89 s, compared with 0.12 s in the full run). Its cost is queueing on
  a saturated box (95% busy), not SQL.
- **ActiveChallengesPage is the heaviest page in SQL.** In the full run,
  `GetQuizSubmissionsByUserIDs` was the top statement: 5,220 calls,
  6.6 ms mean, 34.6 s in total. The list resolves each quiz's submissions for
  the 8 quiz challenges.
- **k6 was not the limit.** It peaked at about 80% of each generator, with
  0 dropped arrivals. Arrival counts differ from 10,000 by about 1% because k6
  rounds each shard's rates.
