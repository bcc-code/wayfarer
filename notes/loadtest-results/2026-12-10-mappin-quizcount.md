# MAP_PIN and quiz count achievements under load (2026-12-10)

Load and correctness test of the MAP_PIN question ("find the position in the
temple", `notes/quiz-map-pin-question.md`) and quiz count achievements
("complete X of the selected quizzes", `notes/quiz-count-achievements.md`) on
three throwaway Hetzner boxes. Backend only; the app has no MAP_PIN UI yet.

## Setup

- **Commit:** `1913b7cd312f4c70fd84a722ef86d5b973295e8f` (main). The server
  binary was built from it unchanged; the run manifests say "dirty" only
  because the new load-test scripts below were untracked.
- **Boxes:** three CPX32 (4 shared vCPU, 7.7 GB, Debian 13, Helsinki):
  the server (prod Ansible roles via `ansible/loadtest.yml`,
  `wayfarer@{blue,green}`, Postgres 17 on loopback, TLS on the box for
  `<server-ip-with-dashes>.sslip.io`) and two k6 generators, one shard each.
  These are much smaller than the CCX33 pair in `notes/loadtest-offbox.md`
  (8 dedicated vCPU, 32 GB) and prod (Ryzen 5 3600, 6C/12T).
- **Deviation from prod env:** `GOMEMLIMIT=4GiB` instead of `12GiB` (the box
  has 7.7 GB; 12GiB would never make the GC work before the OOM killer).
- **Data:** `betting_box.sh seed` (gendata: 13,162 users, 484k journal rows).
- **Permission:** seed, deploy and migrations were run on these three hosts
  only, with the user's go-ahead for these boxes.

## Summary

**MAP_PIN and quiz count achievements are correct under load.** Across
~160k stored pins in four runs (10k on one session, 10k with a quiz count
award on every finalize, 1,000 concurrent church sessions, 3k through a
deploy) every pin was scored exactly as the notes say (independent oracle,
including ~2,000 exact .5 rounding cases), no answer or score was shown to a
player before their session allowed it (the load runs give each player one
session; finding 3 is the two-session case), and no answer was lost,
duplicated or stored out of bounds. Every quiz count achievement was held by exactly the players
who qualified, with one journal row each, through parallel and double-tapped
finalizes, a backfill and a list change under load, a quiz delete and
`awardableFrom` changes. Leaderboards matched the journal after every run.

What needs attention is around that logic, not in it (numbered as under "Findings"; see the severity column):

| # | Finding | Kind | Severity |
|---|---|---|---|
| 1 | `/debug/pprof/*` and `/metrics/cache` are reachable from the internet | security (not these features) | high |
| 2 | `updateQuizAnswer` works on a finalized submission while the session is OPEN (API or a stale tab only), and nothing updates its score: per-answer points and results drift from the leaderboard | correctness | low |
| 3 | A player with access to two sessions of a quiz sees the answers once the newer one is FINISHED, while still able to answer in the older OPEN one | correctness | medium |
| 4 | The reveal checks and `MapPinResponse.question` are ~20 uncached DB reads per page load: the largest avoidable cost when everyone refetches at once | performance | medium |
| 5 | Under overload, pages come back partial (loader deadline), and `userActiveSession` turns its own error into "no session" | robustness | medium |
| 6 | A blue/green deploy loses :80 (HTTPS redirect, HTTP-01) whenever the outgoing color holds it | ops (not these features) | medium |
| 7 | The profile page's rank rebuilds the full 13k leaderboard up to once a second while scores land | performance (not these features) | low–medium |
| 8 | Achievements accept negative points (every type) | product question | — |
| 9 | Two drain workers deadlocked once during the deploy overlap (retried, no data lost); a stop under load hit the shutdown deadline once; "slow request" is logged unsampled (212k lines in an hour) | ops | low |
| 10 | `notes/quiz-map-pin-question.md` describes a probe loop that no longer works | docs | low |

None of this was fixed in this round; the details and repros are under
"Findings". Absolute latencies come from boxes much smaller than prod and are
not a verdict (see Calibration); the with/without comparisons and the CPU
profiles are.

## Calibration: these boxes against the 13 Oct CCX33 pair

The existing 10k betting rampspike (`loadtest-lt.sh run`), unchanged, run
`calib-betting-10k-20261210T113008Z`:

| | CPX32 (this run) | CCX33 (13 Oct) |
|---|---|---|
| Arrivals delivered | 9,901 / 10,000 | ~10,000 (two generators) |
| Stampede first page p95 (ChallengePage/GetMe/CurrentProject) | 2.7–3.6 s | 1.0–1.4 s |
| FinalizeQuiz p95 | 474 ms | — |
| Settlement (`finishQuizSession`, 47k bets) | 9.0 s | 11.2–12.8 s |
| Settlement check | 47,040 settled, 0 journal mismatches | all settled |
| Peak CPU | server box 100 %, both generators 100 % (k6 400 %) | generators ~800 % |

So on these boxes the 10 s stampede saturates the server box and both
generators: stampede latencies are 2.5–3x the CCX33 ones and partly k6's own
queueing. Everything below compares runs on these boxes with each other
(with/without a feature); absolute stampede latencies are not a verdict for
prod.

## MAP_PIN at 10k on one session (`k6/mappin-rampspike.js`)

The betting rampspike's QR stampede (cumulative 1k@1s, 5k@2s, 8k@4s,
10k@10s) on one OPEN session of a quiz with 5 MAP_PIN questions and 1
PREDEFINED (`bench/mappin_box.sh reset`):

| Q | Mode | Map | Answer | Points | Why |
|---|---|---|---|---|---|
| 1 | POINT_RADIUS | 2000x1400 | (812,430), full 40, zero 200 | 100 | the notes' example |
| 2 | POINT_RADIUS | 1600x1600 | (0,0) corner, full 0, zero 300 | 50 | target on the edge, plain linear falloff |
| 3 | POLYGON | 2000x1400 | 8-vertex concave U | 100 | concave, edges and vertices |
| 4 | POLYGON | 3000x2000 | 99-vertex star | 80 | near the 100-vertex limit |
| 5 | POINT_RADIUS | 1000x700 | (1000,700) corner, full 8, zero 10 | 5 | distance 9 scores exactly 2.5 |

Each player drops a pin per question (15 % on a deliberate edge: exact
radii, Pythagorean offsets, polygon vertices and edge midpoints, ±1 px off a
vertex, the four map corners), moves it with `updateQuizAnswer` 40 % of the
time (sometimes twice), double taps 5 % (same pin, or two different pins),
and first sends an invalid answer 2 % of the time (outside the map, a text
answer, pin + text). 4 % are slow and get auto-submitted at LOCK; 1 % never
finalize. The admin locks at +150 s and finishes at +180 s; every connected
player refetches the page after each (the Firestore ping), within 1 s. One
manager VU polls `quizResults` every 5 s (the results screen). Half the
players open the profile page after finalizing.

**The page query is an assumption.** The app has no MAP_PIN UI yet. k6 uses
the challenge page (`frontend challenge.gql`) plus the MapPinQuestion and
MapPinResponse fields a map UI needs, including every gated field
(`correctPosition`, `correctArea`, `pointsEarned`, `distance`), so every
page load runs the reveal checks: `k6/queries/mappin.js`.

### Correctness (run `mappin-10k-none-20261210T113333Z`)

All zero:

- **Scoring oracle** (`cmd/loadtest/mappincheck oracle`, written from the notes, not
  from `mappin.go`; rounds half away from zero like `math.Round`; polygon by
  exact integer winding): 47,908 stored pins, **0 mismatches**, including
  895 exact .5 cases.
- **In-flight oracle** (k6, JS implementation): 94,288 `pointsEarned`
  values read back after LOCK, 0 mismatches; stored pin = last accepted pin
  everywhere.
- **Reveal:** 0 leaks of geometry before FINISHED or of points/distance
  while OPEN, on submit, update, the page and the refetches; 0 missing after
  LOCK/FINISH; the session state the page reports was never stale.
- **Validation:** 975 invalid answers, all rejected; 0 valid pins rejected
  (13 pin moves sent after LOCK were refused with "quiz session is LOCKED",
  which is correct).
- **Double taps** (4,796): both taps always got the same response and pin.
- **DB invariants** (`mappin_box.sh check`): no duplicate submissions or
  responses, no MAP_PIN response without a pin or out of bounds,
  `is_correct` always NULL, submission score = sum of response points,
  one QUIZ journal row per finalized submission with its points,
  leaderboards = journal for all 13,162 players, 516 auto-submitted
  submissions with no score and no journal row, 0 deadlocks.

### Load

9,851 of the 10,000 planned arrivals (both generators at 100 %), 186,759
requests, 0 failed.

| Phase | Operation | p50 | p95 |
|---|---|---|---|
| Stampede | ChallengePage | 1.8 s | 4.5 s |
| | StartQuizSession | 3.0 s | 3.8 s |
| Answering | SubmitPin | 11 ms | 1.6 s |
| | UpdatePin | 10 ms | 3.2 s |
| | FinalizeQuiz | 1.5 s | 2.8 s |
| LOCK storm (~9.5k refetches in 1 s) | ChallengePageAfterLock | 9.8 s | 12.4 s |
| FINISH storm (~9.7k refetches in 1 s) | ChallengePageAfterFinish | 10.6 s | 11.5 s |
| Screen | QuizResults (all pins) | 0.4 s | 7.1 s |

Server process peak 333 % of 4 vCPU, Postgres 257 %, RSS 4.2 GB (at the
4 GiB GOMEMLIMIT), box 100 %.

Where the time goes (CPU profiles of the server in the three windows,
`results/profiles/mappin-10k-none/`, and `pg_stat_statements`):

- **The reveal checks are uncached per-field DB reads.** In the LOCK/FINISH
  storms `canRevealQuizAnswers` is 11–14 % of server CPU: every
  `correctPosition`/`correctArea` (2 per MAP_PIN question) and every
  `QuizPredefinedAnswer.isCorrect` (plus a `GetQuizQuestionByID`) runs its
  own `GetUserAccessibleSessions`. Over the run that was 306k
  `GetUserAccessibleSessions` and 307k `GetQuizQuestionByID` calls: 40 % of
  all statements. The unmerged 27 Nov experiment (`exp2`) is not a fix:
  see finding 4.
- **`MapPinResponse.question` is an N+1:** a direct `GetQuizQuestionByID`
  per response (8–9 % of server CPU in the storms). `PredefinedResponse` and
  the other response types do the same; the page asks for
  `responses { question { id } }` like `challenge.gql`.
- The stampede itself is TLS handshakes, GraphQL execution and the
  submission/enrollment inserts (`CreateQuizSubmission` 22 ms and
  `EnrollUserInChallenge` 16 ms mean exec time at the peak: waiting on a
  saturated box, not expensive statements).
- **The profile page rebuilds the full leaderboard.** `leaderboard(entityType:
  PERSONS) { me { rank } }` needs the whole ranked board; the leaderboard
  apply worker drops every cached ranking at most once per second while
  scores land, so `GetFullProjectPersonLeaderboard` (13k players, consent
  filter) ran 90 times at 548 ms mean (49 s of DB time in ~3 min, and 290 ms
  per call even on an idle box).

### With the quiz listed in a quiz count achievement (`mappin-10k-temple-20261210T114029Z`)

Same run with one "1 of 1" quiz count achievement listing the MAP_PIN quiz
(`ACHIEVEMENTS=temple`), so every finalize takes the quiz count path
(advisory lock, threshold query, award insert, ACHIEVEMENT journal row).

- **Awards:** 9,512 holders = 9,512 qualifying players; 0 missing, 0 wrongly
  awarded, every holder exactly one ACHIEVEMENT journal row with the
  achievement's points; leaderboards = journal; 0 deadlocks.
- MAP_PIN correctness as above: 48,716 pins, 0 oracle mismatches (928 exact
  .5 cases), 0 reveal leaks, 0 valid pins rejected.

Cost of the award path per finalize (`pg_stat_statements`, same box and
load):

| Statement | Calls | Mean |
|---|---|---|
| `LockUserQuizCountAwards` (advisory lock) | 9,512 | 0.10 ms |
| `GetQuizCountAchievementsMetForUser` | 9,512 | 1.51 ms |
| `AwardUserAchievementIdempotent` (+ journal trigger) | 9,512 | 14.3 ms |
| `CreateScoreJournalEntry` (the QUIZ row) | 9,512 | 21.7 ms (10.1 ms without the achievement) |

`GetQuizCountAchievementIDsByQuizID` ran once (cached afterwards). FinalizeQuiz
went from p50 1.5 s / p95 2.8 s to p50 2.3 s / p95 3.6 s at the stampede
peak, with ~160 more arrivals delivered (10,015 vs 9,851). The extra cost is
the second journal row per finalize and the contention on the journal and
leaderboard queue inserts, not the quiz count logic itself.

## Quiz count achievements at 10k (`k6/quizcount-marathon.js`, `qc-marathon-10k-20261210T114715Z`)

Six two-question quizzes QC1..QC6 (one OPEN session each) and four
achievements set up before the run: "3 of 5" and "5 of 5" over QC1..5, "2 of
3" over QC4..6 (overlapping the others), and one over QC1..3 with
`awardableFrom` next year. 10,000 players arrive over 60 s and each
finalizes 1–6 quizzes in random order (33,306 finalizes). Of them:

- 804 finalize their last two quizzes at once (`http.batch`), right at a
  threshold, for the per-user advisory lock
- 1,606 double tap finalize (the same submission twice at once)
- 333 start QC6 and never finalize it
- after a finalize, half open the profile page and compare every fixture
  achievement's `completedItemCount`/`totalItems`/`achievedAt` with what
  they did (86,884 checks)

While they play, the admin creates "backfill 2 of 4" over QC1..4 at +90 s,
adds QC5 to its list at +150 s, and after the players are done runs
`recalculateQuizCountAchievements` on it.

| Achievement | Needed | Holders | Qualifiers | Missing | Wrongly awarded | Journal mismatch |
|---|---|---|---|---|---|---|
| 3 of 5 | 3 | 5,466 | 5,466 | 0 | 0 | 0 |
| 5 of 5 | 5 | 1,312 | 1,312 | 0 | 0 | 0 |
| 2 of 3 | 2 | 5,521 | 5,521 | 0 | 0 | 0 |
| future | 1 | 0 | 0 | 0 | 0 | 0 |
| backfill 2 of 4 (+QC5) | 2 | 7,817 | 7,817 | 0 | 0 | 0 |

- 0 progress or award mismatches in the 86,884 in-app checks.
- No double award from double taps or parallel finalizes; a double-tapped
  finalize never succeeded twice.
- **Backfill under load:** `createQuizCountAchievement` took **9.4 s** while
  ~10k players were finalizing and awarded 5,179 at once;
  `updateQuizCountAchievement` (list change) 0.45 s. The recalculation after
  the run awarded **0**: the documented create-while-finalizing race missed
  nobody this time (it can; see the notes' known limitations). 9.4 s is far
  from the 5 min write timeout but long for an admin click.
- Leaderboards = journal for every player, 0 deadlocks, 0 failed requests.
- FinalizeQuiz p50 1.0 s / p95 2.2 s, ProfilePage p50 1.4 s / p95 3.7 s
  (the full leaderboard rebuild, see above), server box 100 %.

Auto-submit happens on FINISH, not LOCK (`closeSessionAndSettleBets`), so
the 333 QC6 submissions stayed in progress after the admin locked QC6; they
were not counted. Auto-submitted submissions not counting is shown by the
temple run (501 auto-submitted, none awarded) and the edge checks.

## Functional edge and abuse checks

A one-off script (not kept) against the fixture right after a reset, single
requests (no load):
41 of 43 checks pass; the two failing ones are findings 2 and 3. Behaviour
recorded without a verdict is labelled KNOWN-GAP, QUESTION or NOT-TESTED and
not counted.

MAP_PIN answers, all as the notes describe:

- Rejected with a `FieldValidationError` naming the field: a pin at
  `mapWidth + 1`, `-1`, `mapHeight + 1`, `x = 2^31`; no answer at all
  ("mapPosition: is required for MAP_PIN questions"); `textResponse`,
  `jsonResponse` or pin + text on MAP_PIN; `mapPosition` on a PREDEFINED
  question. `x = 1.5` fails GraphQL `Int` validation.
- A pin exactly on the target is accepted; `pointsEarned`/`distance` are null
  on submit and update while OPEN.
- QUESTION: a second `submitQuizAnswer` on the same question returns the
  stored pin unchanged (the first one wins; moving a pin is
  `updateQuizAnswer`). `betting-quiz-rampspike.js` assumes "the second
  replaces the first", so the intended behaviour is worth confirming.
- Another user can't update the pin ("unauthorized"); an update outside the
  map or with a text answer is rejected; submit after finalize is rejected.
- FAIL: **update after finalize is accepted** while the session is OPEN
  (finding 2).
- `quiz.questions` hides the geometry from a player while their session is
  OPEN, and from a user with no accessible session.
- KNOWN-GAP: `finalizeQuiz` returns the `score` while OPEN. **The probe
  loop the notes build on it no longer works:**
  `resetQuizSessionSubmission` only deletes an in-progress submission
  (`DeleteInProgressSubmissionByUserAndSession`), so after a finalize
  `startQuizSession` returns the completed submission and the player can't
  try again. The score of one finalize still tells a player roughly how good
  their pins were before the session locks. `notes/quiz-map-pin-question.md`
  ("Visibility") describes the old behaviour and should be updated.
- Session admin mutations as a plain user are refused:
  `grantQuizSessionAccess`, `revokeQuizSessionAccess` (no `@requireRole`,
  checked in the resolvers) and `lockQuizSession`.

Quiz count achievements:

- `createQuizCountAchievement` rejects `requiredCount` 0 or above the list,
  a duplicate quiz, an empty list, an unknown quiz and a quiz from another
  project; a plain user can't call it.
- "2 of 2": progress 1/2, then awarded at 2/2 with exactly one journal row.
- Deleting a listed quiz caps the threshold at the list and the delete's
  recalculation awards a player who now qualifies.
- `awardableFrom` in the future: not awarded on create; moved to the past by
  `updateQuizCountAchievement`: backfilled.
- A submission auto-submitted at FINISH doesn't count, also not on
  `recalculateQuizCountAchievements`.
- NOT-TESTED: retakes counting once. A session quiz can't be retaken
  (`startQuizSession` returns the completed submission even with
  `allowRetakes`).
- `points: -5` is accepted (finding 8).

## 1000 churches, one session each (`k6/mappin-multisession.js`, `mappin-multi-1k-20261210T121043Z`)

`betting-multisession.js`'s gamenight with the MAP_PIN quiz
(`mappin_box.sh reset-multi`): 1,000 load-test churches (885 with 1–9
players, 90 with 10–49, 20 with 50–99, 5 with 100–500; 10,070 players), each
with a church admin who creates, opens, grants (church) and bulk-enrolls a
session around T0 (70 % within σ 30 s, the rest ±2 min), and locks it at
T0 + 10 min (± the same spread) and finishes 30 s later. Players answer the 5
pins (30 % move one) and the PREDEFINED question and finalize. Every session
change pings the project doc and every connected player refetches the page,
coalesced like today's frontend (`useFirestoreRefresh`: one in flight, ≥ 2 s
apart, 0–500 ms jitter). Shortened from the 45 min gamenight to 10 min
sessions; otherwise as `notes/loadtest-offbox.md`.

Correctness:

- 1,000 sessions created, opened, granted, locked and finished; 10,070 of
  10,070 players finalized; 50,350 pins, **0 oracle mismatches**; no
  duplicates; journal and leaderboards consistent; 0 deadlocks.
- **No reveal leak** against the DB's own `lock_at`/`finish_at`
  (`cmd/loadtest/mappincheck reveal`): 65,779 page loads carried geometry and
  81,559 carried points, none before their session's FINISH/LOCK. Sessions
  finishing at different times did not reveal anything to players whose
  session was still OPEN.
- **Partial pages under overload:** 2,484 of 825,267 refetches (0.3 %) came
  back HTTP 200 with errors "failed to load session/submission: context
  deadline exceeded" (the 10 s `DATALOADER_BATCH_TIMEOUT`); their gated
  fields are null (finding 5).
- **Unresolved, hidden-too-long direction (not a leak):** among the pages
  *without* errors, 8 had `userActiveSession` null although they carried
  points or geometry, and 11 reported the session LOCKED/FINISHED but still
  hid points (10) or geometry (1), 3–22 s after the DB transition.
  `userActiveSession` swallows its loader error, which explains a null
  session on an otherwise clean page. The 11 fit either fields of one long
  request resolving on both sides of the commit (refetch p95 was 23 s) or a
  stale cached session row; this run doesn't tell which.

Load (both generators and the server box at 100 % in the open and
lock/finish waves; the middle of the session was quiet, 21 % server CPU):

| Operation | p50 | p95 |
|---|---|---|
| ChallengePageRefetch (825k) | 2.5 s | 23.2 s |
| CreateQuizSession / OpenQuizSession / GrantQuizSessionAccessAsync | 6.4 / 4.3 / 3.6 s | 10.8 / 7.9 / 5.7 s |
| Session visible to its players after the grant | 18 s | 28 s |
| SubmitPin | 3.7 s | 7.8 s |
| FinalizeQuiz | 10 ms | 6.1 s |
| LockQuizSession | 13.2 s | 21.2 s |
| FinishQuizSession | 28.5 s | 43.1 s |

CPU profile of the lock/finish wave: GC 17.6 % (heap at the 4 GiB
GOMEMLIMIT), reveal checks ~12 %, `MapPinResponse.question` 8 %. The cost is
the project-wide ping: each of ~4,000 session changes makes every connected
player refetch the whole page, and the MAP_PIN page carries ~20 uncached
reveal and question reads per load. On this box that pushes the church
admins' lock and finish clicks to 13–28 s (median).

## Blue/green deploy under load (`mappin-3k-deploy-20261210T123538Z`)

3k players (`RAMP_SCALE=0.3`) on the single-session MAP_PIN run with the
temple achievement, and `loadtest-lt.sh deploy` started 20 s into the
answering phase: green healthy after 2 s, blue drained and stopped.

- 57,204 requests, **0 failed, 0 GraphQL errors**; every correctness check
  held (14,620 pins, 0 oracle mismatches; 2,850 awards = 2,850 qualifiers).
- Green could not bind :80 (finding 6), and the two instances' leaderboard
  drain workers deadlocked once (finding 9).

## Findings

### 1. `/debug/pprof` and `/metrics/cache` are public (high)

`cmd/server/main.go` mounts `/debug/pprof/*` and `/metrics/cache` on the main
router with no guard. On this box (prod Ansible roles, `ENVIRONMENT=production`,
TLS on the app, no proxy) from the internet:

```
curl -s -o /dev/null -w '%{http_code}' https://<server>/debug/pprof/cmdline   # 200
curl -s -o /dev/null -w '%{http_code}' https://<server>/metrics/cache          # 200
curl -s -o /dev/null -w '%{http_code}' https://<server>/metrics/http           # 404 (loopback-only)
```

Anyone can pull goroutine dumps and heap profiles and start CPU profiles and
traces (`/debug/pprof/profile?seconds=…`, `/trace`) on the production
process. `/metrics/http` already has the loopback guard these need (or they
belong on `ADMIN_ADDR`). Prod runs the same binary and layout; prod itself
was not probed.

### 2. Answers of a finalized submission can still change (low)

`createQuizResponseLocked` rejects a completed submission;
`updateQuizResponseLocked` only checks that the session is OPEN (on purpose
for bets: `closeSessionAndSettleBets` waits for "completed ones included").
Nothing recomputes the submission afterwards. Repro on the fixture:
finalize with Q1's pin at (2000,1400) (0 points): score 60, points_awarded
70, one QUIZ journal row of 70; then `updateQuizAnswer` moves the pin onto
the target: accepted, the response now has 100 points, the responses sum to
160, but the submission still says 60/70 and the journal (leaderboard) 70.
Same for PREDEFINED answers. The per-response points (the results screen,
`quizResults` averages and full-points counts, the player's own page) and
the leaderboard then disagree.

Not reachable from the app: after finalize `QuizChallenge.vue` shows
`QuizReviewMode` with every question `readonly`. It takes a direct API call
or a stale second tab/device still showing the question as editable. The
leaderboard can't gain from it (score and QUIZ journal row are fixed at
finalize); bet settlement at FINISH does use the changed answer, but
correctness is still hidden while OPEN. Rejecting completed submissions in
`updateQuizResponseLocked`, as `createQuizResponseLocked` already does,
closes it, if no bet flow relies on changing a bet after finalize. The load
runs never updated after finalizing, so their `score_stale = 0` doesn't
cover this.

### 3. Two sessions: answers revealed while the player can still answer (medium)

`canRevealQuizAnswers` reveals when the player's *most recently created*
accessible session is FINISHED. A player with access to an older OPEN
session and a newer FINISHED one (e.g. granted to a team session and an
"all" session, or a re-run) gets `correctPosition`/`correctArea` (and
PREDEFINED `isCorrect`) and can still submit a full-points pin in the OPEN
session. Repro on the fixture: session S1 OPEN with
access for everyone; admin creates S2, opens it, grants one player, locks
and finishes it; that player's `quiz.questions` now has the geometry and
`submitQuizAnswer` on S1 with the target accepts. The app itself would show
S2 (`userActiveSession` picks the newest too), so this needs a stale tab or a
direct API call. Revealing only when every accessible session (or the one
the submission belongs to) is FINISHED closes it.

### 4. Uncached reveal checks and response questions (medium)

Per page load: each `correctPosition`/`correctArea` (2 per MAP_PIN question)
and each `QuizPredefinedAnswer.isCorrect` runs `GetUserAccessibleSessions`
(plus `GetQuizQuestionByID` for `isCorrect`), and each response's `question`
runs `GetQuizQuestionByID` directly. 10k run: 306k + 307k of these calls, 40 %
of all statements; CPU profiles of the LOCK/FINISH storms and the multi
waves: reveal checks 11–14 %, `MapPinResponse.question` 8 %. This is the
cost that grows with the project-wide ping: each session change makes every
connected player reload the page.

The unmerged 27 Nov experiment (`exp2` in `results/experiments/`) made it
worse. The dataloaders are created once and shared by every request, so one
batch holds keys from up to 100 players, and `exp2` ran one
`GetUserAccessibleSessions` per key in a row. In a storm that outlasts the
10 s batch timeout and fails the whole batch (fail-closed: answers hidden,
not leaked). Its run against the same day's baseline: "failed to load user
sessions: context deadline exceeded" 0 → 96,674, GraphQL errors 617 → 3,602,
refetch errors 3,833 → 13,572, quiz failures 0 → 207.

The fix is one statement per batch (`GetUsersAccessibleSessionsForQuiz`,
per quiz, every state, uncached), the question → quiz mapping through a
cached loader, and `*Response.question` through the cached quiz questions.
Measured on the same boxes: see "Loader fix" below.

### 5. Partial pages under overload (medium)

When a loader batch exceeds `DATALOADER_BATCH_TIMEOUT` (10 s) the page still
returns 200 with errors and nulls ("failed to load session/submission:
context deadline exceeded"); 0.3 % of refetches in the 1,000-church run,
when the box was saturated. Separately, `Quiz.userActiveSession` drops its
own error (`if err != nil || session == nil { return nil, nil }`), so a
failed lookup looks like "no session" on an otherwise clean page and the
quiz disappears for that load. Returning the error would let the frontend
keep its last good state.

### 6. A deploy loses :80 (medium)

The ACME HTTP-01/redirect listener (`TLS_AUTO_HTTP_ADDR=:80`) uses plain
`ListenAndServe`, not SO_REUSEPORT. During a blue/green overlap the new color
gets `listen tcp :80: bind: address already in use` (logged, ignored); once
the old color stops, nothing listens on :80 (`curl http://<server>/health`:
connection refused) until a later restart or deploy finds the port free.
Seen on both deploys of this round (each time the outgoing color held :80).
TLS-ALPN-01 on 443 should still renew certificates; the HTTP→HTTPS redirect
is what goes.

### 7. Full leaderboard rebuilds for the profile rank (low–medium)

`leaderboard(entityType: PERSONS) { me { rank } }` on the profile page reads
the whole cached board; `LeaderboardApplyWorker` drops all cached rankings
at most once a second while scores land, and the rebuild
(`GetFullProjectPersonLeaderboard`, 13k players with the consent filter per
user) takes 205 ms on an idle box, 0.55 s mean in the 10k run and 0.91 s
(max 3.9 s) in the marathon: about one Postgres core for the whole run.
Shows up as ProfilePage p50 0.3 s idle and 1.4–1.9 s under load.

### 8. Negative achievement points (product question)

`createQuizCountAchievement` with `points: -5` succeeds; so does
`createSimpleAchievement`. If penalties aren't intended, all achievement
inputs need a `points >= 0` check.

### 9. Smaller operational notes (low)

- During the deploy overlap the two instances' `drain_leaderboard_apply_queue`
  workers deadlocked once (`leaderboard apply: drain failed: deadlock
  detected`); the worker retried, the queue drained and leaderboards matched.
- One `systemctl stop` under load hit the 5 s shutdown deadline ("Server
  forced to shutdown"), cutting off whatever was in flight.
- Every request over 2 s logs a "slow request" warning, unsampled: 212k lines
  in an hour on this box, i.e. the most logging when the box is busiest.
- Quiz count backfill under load: `createQuizCountAchievement` took 9.4 s
  (5,179 awarded); live finalizes of the same players waited up to 4.5 s on
  the batch insert. Far from the 5 min write timeout.
- Auto-submit happens on FINISH, not LOCK, and an auto-submitted submission
  gets no score at all, even with every pin placed. Intended, as far as the
  notes go; worth confirming for MAP_PIN, where players may forget to press
  finish.

### 10. Notes out of date (low)

`notes/quiz-map-pin-question.md` ("Visibility", "Known gap") says
`resetQuizSessionSubmission` lets a player delete their submission and probe
the answer by repeated finalize/reset. `DeleteInProgressSubmissionByUserAndSession`
only deletes in-progress submissions now, so after a finalize the player
can't start over. `finalizeQuiz` still returns the score while OPEN.

## Not covered

- Prod-sized hardware (see Calibration), and prod itself.
- Firestore, push, mail and outgoing webhooks (not configured on the LT
  server); the plugin's `quiz_session_finished` receiver was exercised in the
  multi run.
- The M2M `createQuizSubmission` path (awards quiz count achievements too).
- A MAP_PIN frontend: the page query is assumed (see above).
- Retaking a session quiz (not possible); a long soak (runs were ≤ 25 min);
  Postgres restart and `kill -9` of the server under load.

## Tooling

- New: `backend/cmd/loadtest/bench/mappin_box.sh` (fixture, checks),
  `backend/cmd/loadtest/k6/mappin-rampspike.js`, `mappin-multisession.js`,
  `quizcount-marathon.js`, `k6/queries/mappin.js`, `profile-page.js`,
  `session-admin.js`, `backend/scripts/loadtest-mappin.sh` (runner),
  `backend/cmd/loadtest/mappincheck` (scoring oracle and reveal check).
- **Shared k6 queries fixed** (load-test drift since `fb362018` renamed
  `imageObject` to `image`): `k6/queries/bootstrap.js` (`GetMe` selected
  `image` as a scalar and failed validation on every call, so every earlier
  run since that commit skipped it), `challenges.js`, `profile.js`,
  `standings-unit.js`.

Rerun (from `backend/`, after `loadtest-lt.sh hosts/provision/env/deploy/seed`):

```
./scripts/loadtest-mappin.sh config
ACHIEVEMENTS=none   ./scripts/loadtest-mappin.sh run mappin-10k
ACHIEVEMENTS=temple ./scripts/loadtest-mappin.sh run mappin-10k-temple
./scripts/loadtest-mappin.sh qc-run qc-marathon-10k
./scripts/loadtest-mappin.sh multi-reset && ./scripts/loadtest-mappin.sh multi-config
LOADTEST_START_DELAY=150 ./scripts/loadtest-mappin.sh multi-run mappin-multi-1k \
    --env REFETCH_MODE=coalesce --env SESSION_DURATION=600 --env STRAGGLER_WINDOW=120 --env PRECONNECT_WINDOW=120
```

## Loader fix (branch `perf/quiz-reveal-loaders`)

Finding 4 fixed as one statement per batch, not `exp2`'s one per key:

- `GetUsersAccessibleSessionsForQuiz`: every session (any state, DRAFT
  included) of the batch's users for a quiz, newest first. A new
  `UserAccessibleSessionsLoader` groups the keys by quiz and runs it once per
  quiz. Not cached across requests, so a state change or new grant counts at
  once; `canRevealQuizAnswers` keeps its rule (newest session FINISHED).
- `QuizIDByQuestionLoader` (cached; a question never changes quiz) replaces
  the `GetQuizQuestionByID` that `canRevealQuestionAnswers` ran only for the
  quiz ID.
- All six `*Response.question` resolvers go question → quiz → the cached
  `QuizQuestionsByQuizLoader`, with the direct query as a fallback.

Unit tests for both batch functions and e2e tests
(`e2e/quiz_reveal_batching_test.go`: two players in one batch with FINISHED
and OPEN sessions, a newer DRAFT session, no session, response questions with
translations) pass, along with the existing visibility and MAP_PIN e2e tests;
planting a key mix-up or dropping DRAFT sessions in the loader makes them
fail. Rerun on the same boxes with the same settings as the baselines:

**10k on one session** (`loaders-10k-none-20261210T142932Z` against
`mappin-10k-none-20261210T113333Z`):

| | Before | After |
|---|---|---|
| `GetUserAccessibleSessions` calls | 306,140 | 0 (10,447 batched `GetUsersAccessibleSessionsForQuiz`) |
| `GetQuizQuestionByID` calls | 306,767 | 24,270 (all from `updateQuizAnswer`) |
| All statements | 1.54M (1,052 s) | 0.97M (959 s) |
| Reveal checks, LOCK / FINISH storm CPU | 13.8 % / 11.3 % | 2.8 % / 2.7 % |
| `MapPinResponse.question` CPU | 9.0 % / 7.4 % | 1.5 % / 1.7 % |
| Refetch after LOCK / FINISH, p95 | 12.4 s / 11.5 s | 3.5 s / 5.4 s |
| Errors, reveal leaks, oracle mismatches | 0 | 0 |

**1,000 churches** (`loaders-multi-1k-20261210T143744Z` against
`mappin-multi-1k-20261210T121043Z`):

| | Before | After |
|---|---|---|
| `GetUserAccessibleSessions` / `GetQuizQuestionByID` calls | 2.37M / 2.13M | 0 (95k batched) / 15k |
| All statements | 5.92M (1,151 s) | 1.54M (963 s) |
| Requests served | 976k | 1.28M (+31 %) |
| Postgres CPU | 694 s | 484 s |
| Server + Postgres CPU per request | 2.38 ms | 1.68 ms (−29 %) |
| Refetch p95 / errors | 23.2 s / 2,484 | 11.4 s / 59 |
| Loader deadline errors ("context deadline exceeded") | 19,556 | 100 |
| Reveal leaks (DB timestamps), oracle mismatches | 0 | 0 |
| Failed requests | 0 | 94: 47 LockQuizSession, 32 FinalizeQuiz, 8 BulkEnroll, 7 OpenQuizSession at the 60 s k6 timeout |
| LockQuizSession / FinishQuizSession p95 | 21 s / 43 s | 57 s / 56 s |

The box was saturated in both runs. The clients refetch as soon as the
previous refetch is done (at least 2 s apart), so a faster page means more
refetches: the server answered 31 % more requests with 29 % less CPU each and
30 % less Postgres CPU, and the church admins' writes queued behind them.
The cost per page is the measure that carries over to bigger hardware; on
these boxes the 1,000-church gamenight saturates either way, because every
session change makes every connected client reload. 130 pages (83 more than
2 s after the transition) still hid answers their reported state allowed,
fail-closed, as in the first run.
