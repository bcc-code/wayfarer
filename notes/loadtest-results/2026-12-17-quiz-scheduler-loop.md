# Quiz scheduler background loop under load (2026-12-16/17)

Load test of the loop that opens, locks and finishes scheduled quiz sessions
in every backend process every 10 s (`notes/quiz-session-scheduling.md`): what
it costs when idle, whether it changes an admin-driven gamenight, and whether
it keeps up when 1,000 sessions are due at once.

## Verdict

**Safe to run, but it does not keep up with a large burst while players are
connected.**

- Idle, it costs nothing measurable, and an admin-driven gamenight is
  unchanged.
- On its own it is fast: 1,000 sessions open in 0.5 s, lock in 0.5 s, and
  finish with 47,799 bets paid in 22–25 s.
- With ~10,000 connected players it falls behind and stays behind. 39 minutes
  after their finish time, 212 of 1,000 sessions were finished. The rest
  finished within 30 s of the test disconnecting the players.
- Money is always right: in every run each bet had exactly one stake and one
  payout, and no session changed state twice, including with blue and green
  racing.
- 12 sessions lost their `quiz_session_finished` webhook for good. Fixed after
  this test in `3dfc846a`.

**For the merge:** a modest number of scheduled sessions is fine: 50 sessions
with ~900 connected players were all done within 12 s of their times. A
church-wide gamenight should not rely on scheduled times until finding 1 is
fixed; admin clicks got through the same load. Handling sessions one at a time
with a ping each is older than this branch: it comes from the
`quiz-session-transitions` endpoint, which had no scheduled caller in the
parent's notes. The branch makes it run for real, with a 2-minute limit per
run.

The durations are probably worse here than in prod (see "How far this
applies to prod"). The mechanism is not specific to these boxes.

## Findings

| # | Finding | Severity |
|---|---|---|
| 1 | Every transition pings every client in the project, and the resulting refetches starve the loop that is sending the pings. A burst can stall until players leave | high for large bursts |
| 2 | A finish cut off by the 2-minute limit after settlement skips the webhook, the ping and the cache invalidation, and nothing retries it. Fixed in `3dfc846a` | high |
| 3 | Steps are strictly ordered within a run, so a stalled open or lock step also stops every finish | medium |
| 4 | After the limit, the run logs one ERROR per remaining session: 8,009 lines in 20 minutes | low |
| 5 | The leaderboard drain workers of blue and green deadlock (5 times in run C; retried, leaderboards correct). Known: finding 9 of 2026-12-10, not this branch | low |

## Setup

- **Commit:** `da1578bc` on `fix/quiz-scheduler-background-loop`; the control
  is the branch's base, `c0e234f4`. Only load-test scripts were modified.
  Runs B, C and P used the branch plus one log line per second with
  connection pool stats (C and P also a localhost profiler); D's build had both.
- **Boxes:** three CPX32 (4 shared vCPU, 7.7 GB, Debian 13), one server and
  two k6 generators.
- **Data:** 13,162 users, 484k journal rows, 1,000 churches with one session
  each, 10,070 players.
- **Deviations from prod:** `GOMEMLIMIT=4GiB` (the box has 7.7 GB), `LOG_LEVEL=info`
  for the scheduler lines, an 8 GB swap file on 17 December, and no Firestore.
  The webhook receiver answers 404 in this fixture; "sent" means attempted.
- **Pings:** k6 clients refetch the challenge page as the app does (one
  request in flight, at least 2 s apart, 0–500 ms jitter). In the scheduled
  runs each ping is a real one: the server's `quiz_scheduler: … session` log
  lines are streamed to the generators (`cmd/loadtest/pinghub`). The server
  writes one Firestore document per project and does not merge pings. Firestore
  advises about one sustained write per second to a document, so prod may drop
  or delay pings in the fast steps. In the stall they are seconds apart and
  would arrive.

## Idle cost

10 minutes, one process, no due sessions (1,000 finished and 1,000 drafts due
the next day in the table):

| | Parent | Branch |
|---|---|---|
| Server CPU, % of one vCPU | 0.33 | 0.37 |
| Postgres CPU, % of one vCPU | 0.27 | 0.21 |

| Query | Calls | Mean |
|---|---|---|
| `GetSessionsPendingOpen` | 60 | 0.022 ms |
| `GetSessionsPendingLock` | 60 | 0.005 ms |
| `GetSessionsPendingFinish` | 60 | 0.003 ms |

1.8 ms of database time in 10 minutes. The partial indexes are used.

## Gamenight driven by admin clicks

1,000 sessions, one run each:

| | Parent | Branch |
|---|---|---|
| Requests / failed | 960,186 / 0 | 969,715 / 0 |
| Server CPU / Postgres CPU | 1,685 s / 553 s | 1,684 s / 553 s |
| Server CPU per request | 2.33 ms | 2.31 ms |
| StartQuizSession p95 | 6.5 s | 6.7 s |
| SubmitQuizAnswerBet p95 | 8.8 s | 9.7 s |
| FinalizeQuiz p95 | 7.2 s | 7.4 s |
| ChallengePage p95 | 4.7 s | 5.0 s |
| Refetch p95 | 26.9 s | 22.6 s |
| Open / Lock / Finish p95 | 11.3 / 26.6 / 60.9 s | 14.9 / 25.9 / 61.6 s |

Same CPU, all bets settled once in both. The latency differences go both ways
and come from a saturated box with one run each. The earlier rounds on this
box type (2026-12-10) are MAP_PIN quizzes, so the parent commit is the
control.

## Scheduled burst

1,000 sessions with identical open, lock and finish times and no admin
clicks. Lag is measured from the scheduled time to the change in the database
(a trigger on the load-test database records every transition). Up to 10 s of
it is the wait for the next tick.

p50 / p95 / max in seconds:

| Run | Refetches | Processes | Open | Lock | Finish | Bets settled |
|---|---|---|---|---|---|---|
| A (16 Dec) | off | 1 | 9.8 / 10.0 / 10.0 | 9.7 / 9.9 / 9.9 | 17.8 / 28.5 / 31.2 | 17.8 / 28.5 / 31.6 |
| A (17 Dec) | off | 1 | 7.4 / 7.6 / 7.6 | 7.4 / 7.6 / 7.6 | 16.2 / 28.3 / 31.5 | 16.2 / 28.3 / 31.9 |
| C | off | blue + green | 8.5 / 8.8 / 8.8 | 8.3 / 8.5 / 8.6 | 13.2 / 19.6 / 21.2 | 13.2 / 19.6 / 21.4 |
| **B** | **on** | 1 | 9.1 / 13.0 / 13.1 | 9.0 / 832 / 881 | **2,374 / 2,390 / 2,391** | 2,374 / 2,390 / 2,391 |
| P (B, cut short) | on | 1 | 9.7 / 298 / 644 | 305 / 306 / 306 | 285 / 301 / 302 | 285 / 301 / 302 |

**The finish times of B and all late times of P are cut off by the test, not
by the server.** k6 disconnects everyone after 40 minutes (5 in P), and the
backlog then clears in about 30 s.

Sessions done while the players were still connected, B:

| After the scheduled time | 20 s | 1 min | 5 min | 10 min | 39 min |
|---|---|---|---|---|---|
| Locked | 841 | 851 | 864 | 891 | 1,000 |
| Finished | 0 | 0 | 0 | 0 | 212 |

### The 2-minute limit

- Run A uses 22–25 s of the 120 s, nearly all of it finishing, which is
  serial at ~23 ms per session.
- In B, 10 runs in a row hit the limit in the 20 minutes the log covers
  (earlier lines had rotated out). Nine of them finished 9–30 sessions each;
  the players left during the tenth. In P, 7 of 8 runs hit it.
- No session was left with unpaid bets: settlement ignores the limit.
- What comes after settlement does not. In B, 12 finished sessions never sent
  their webhook. Ten match a logged `failed to get quiz: context deadline
  exceeded` right after settlement; the other two finished before the log
  starts and are probably the same.

A run that hits the limit looks like this, after one error per session:

```
quiz_scheduler: background run  opened=0 locked=0 finished=10 errors=971
```

The run and session lines are INFO, so `LOG_LEVEL=warn` hides them. The
load-test environment sets that by default. Prod's value is not in the repo in
plain text, so check it there.

### Players

| | A (17 Dec) | B | P |
|---|---|---|---|
| StartQuizSession p95 | 0.7 s | 0.9 s | 9.6 s |
| SubmitQuizAnswerBet p95 | 0.3 s | 0.1 s | 13.7 s |
| FinalizeQuiz p95 | 0.4 s | 0.1 s | 14.9 s |
| Page refetch p50 / p95 | – | 21.1 / 31.8 s | 6.8 / 21.7 s |
| Refetches that failed | – | 61,139 of 1.1M (5.6 %) | 8,776 of 859k (1.0 %) |
| Players who finished the quiz | all | all | 9,788 of 10,070 |

Most failures are HTTP 200 with `context deadline exceeded` in the
GraphQL errors, so HTTP error rates do not show them. B and P are the same
test. In B the open step finished before the refetches built up; in P it did
not, so some sessions opened up to 11 minutes late: 275 players gave up
waiting and 7 more started but did not finish.

A pilot on 16 December without swap ran out of memory during the lock step and
the server was killed (30,243 failed refetches). After the restart the loop
picked up the remaining sessions, and every bet was still paid once.

### Blue and green together

Both processes ticked 0.33 s apart, so they worked on the same list. Blue
opened 804 sessions and green 196; locks split 888/112, finishes 506/494. No
session changed state twice, 47,799 bets had one stake and one payout each,
and every webhook was sent once. Two processes finish faster (13 s instead of
25 s). Refetches were off because two servers under that load do not fit in
7.7 GB.

## Why it stalls

1. The loop handles one session at a time and pings the project after each.
2. Each ping makes every connected client refetch the challenge page. With
   10,000 clients one round takes this server ~20 s.
3. The refetches take all the CPU: the box is 97–98 % busy, the server has
   ~245,000 goroutines, and the generators are only 10–17 % busy.
4. Getting a database connection takes ~4 s at the median (server-wide; the
   loop uses the same pool), although the pool never reached its 230 limit in the
   samples and Postgres is nearly idle. The wait is for CPU, not for the
   database: the loop's own queries take under 1 ms.
5. So the loop moves one session every few seconds, and each one starts the
   next round.

Admin clicks ping just as often, but run in parallel and have no common time
limit, so the same gamenight gets through.

## How far this applies to prod

In a 30 s CPU profile during the stall, about 56 % of the server's CPU was garbage
collection, pushed up by the 4 GiB memory limit. Prod has more cores and a
12 GiB limit, so it should stall later and recover sooner. How many sessions
and players it takes there was not measured. What carries over is that each
session costs one ping to everyone.

With few sessions due at once there are few pings, so the stall has nothing to
feed it. Few sessions with 10,000 players connected was not tested.

## Proposed fix

Points 1–3 are not on this branch; point 4 is, since `3dfc846a`. All four were
tried once as a scratch build, in the same burst as B:

| | B (branch) | D (proposal) |
|---|---|---|
| Open max lag | 13.1 s | 9.1 s |
| Lock max lag | 881 s | 9.1 s |
| Finish max lag | 2,391 s (cut off) | 13.8 s |
| Longest run | over the 120 s limit | 5.2 s |
| Webhooks sent | 988 | 1,000 |
| Page refetches | 1,098,065 | 30,210 |
| Refetches that failed | 61,139 | 0 |
| Page refetch p50 / p95 | 21.1 / 31.8 s | 13.9 / 16.1 s |

1. Open and lock all due sessions with one `UPDATE … WHERE state = <from> …
   RETURNING` each (`FOR UPDATE SKIP LOCKED`, meant to let blue and green split
   the work; not tested with both).
2. Clear caches and ping once per project and step, not once per session.
3. Finish up to 8 sessions in parallel.
4. Once a session is `FINISHED`, stop applying the 2-minute limit to it, so its
   webhook is always sent.

Points 1–4 were tested together, so the gain can't be credited to one of them.

The trade-off: the finish ping waits until every session of the run is settled
(5 s here). Everyone still refetches at once after each ping, which is the
~14 s above.

Two more changes are worth making and were not tested: let the loop pick up
`FINISHED` sessions that still have unpaid bets (a process killed
mid-settlement leaves them today), and stop the run at the limit instead of
logging an error for every remaining session.

## Also seen

- The challenge page reads `translationStatus` for every answer with an
  uncached query each (over 4M calls per gamenight, 12 % of the CPU in the profile).
  The app and k6 both request it; unchanged by this branch.

## Run data

In `backend/cmd/loadtest/results/` (gitignored): `idle-base-*`, `idle-loop-*`,
`gamenight-base-*`, `gamenight-loop-*`, `sched-pilot-*`, `sched-smoke4-*` (the
50 sessions), `burst-a-norefetch-*`,
`burst-a2-norefetch-*`, `burst-b2-onecolor-*`, `burst-c-twocolors-*`,
`burst-p-profile-*`, `burst-d-fix-*`, and the tested proposal as
`quiz-scheduler-fix-candidate.patch`. How to rerun: "Scheduled sessions" in
`notes/loadtest-offbox.md`.
