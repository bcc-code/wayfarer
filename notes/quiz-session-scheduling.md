# Quiz Session Scheduling

A quiz session moves `DRAFT → OPEN → LOCKED → FINISHED`. An admin can also
reopen a session (`LOCKED → OPEN`). Each step happens either when an admin
presses the button or when the session's scheduled time passes.

## Scheduled times

`open_at`, `lock_at` and `finish_at` on `quiz_sessions`, all optional. They can
only be edited while the session is a `DRAFT` (`updateQuizSession`).

Access can be granted in `DRAFT` too, so a scheduled session never has to be
opened by hand first. Opening it early makes it available right away to everyone
with access: `open_at` is only used while the session is a `DRAFT`.

The scheduler (`internal/handlers/quiz_scheduler.go`,
`RunScheduledTransitions`) moves every session whose time has passed, in this
order:

| Step | Picks sessions where | Query |
|---|---|---|
| open | `DRAFT` and `open_at <= now()` | `OpenDueSessions` |
| lock | `OPEN` and `lock_at <= now()` | `LockDueSessions` |
| finish | `LOCKED` and `finish_at <= now()` | `GetSessionsPendingFinish`, then `UpdateQuizSessionState` per session |

One run can move a session through several steps if several of its times have
passed. Finishing settles bets (`SettleFinishedSession`) before clients are
pinged and the `quiz_session_finished` webhook is sent, like an admin finish.

Every transition is a conditional update (`WHERE state = <from>`), so when an
admin and the scheduler, or two schedulers, race, only one of them acts on the
session.

Every ping makes all of a project's connected clients refetch, so a step never
pings per session:

- Open and lock move all due sessions in one statement each.
- Finish settles up to 8 sessions at a time (`finishConcurrency`). Each sends its
  webhook as soon as it is settled.
- After each step, every project with sessions that moved is pinged once. For
  finish that is after the last session is settled, so when many finish together
  clients see the results a few seconds after the first one is paid out.
- A session that fails or panics while it finishes is logged and does not stop
  the others.

## How the scheduler runs

Every backend process runs it every 10 s (`QuizSchedulerLoop` in
`quiz_scheduler_loop.go`, started in `cmd/server/main.go`), so a session moves
within about 10 s of its time. Each query only reads sessions waiting for that
step (partial indexes `idx_quiz_sessions_pending_*`), so an idle run is three
cheap queries.

Several processes at once (blue/green deploys, local backends sharing a
database) never make a transition twice, because of the conditional update
above. Its side effects (Firestore ping, webhook, settlement) come from the
process that made it: a local backend whose Firestore points at the emulator
sends that session's pings to the emulator, not to real clients.

- A run has its own 2-minute time limit, checked before each session it
  finishes. Sessions it did not get to are picked up by the next run. The limit
  does not cut off a session it has started to finish: its settlement, ping and
  webhook still run, because no later run picks up a `FINISHED` session.
- A run is not cancelled on shutdown. On SIGTERM the loop is stopped first, so
  no new run starts, and the one in progress keeps going until systemd kills the
  process (`TimeoutStopSec=30`). If that cuts off a finish's settlement, the
  session is `FINISHED` with bets unpaid; pressing Finish again on it settles
  them (`refinishQuizSession`).
- A run that panics is logged and the loop carries on: it runs outside gin's
  Recovery, so a panic would otherwise take down the whole process.
- A run logs only when it moved a session or hit an error, next to the
  per-session lines (`quiz_scheduler: opened session …`) and one
  `quiz_scheduler: pinged project` line per ping.
- `POST /api/scheduler/quiz-session-transitions` (API key) runs it once on
  demand and returns `{opened, locked, finished, errors}`. Tests use it.

## Manual transitions stamp the time

A manual open, lock or finish sets the matching `*_at` to `now()` when it was
empty. A time that was already set is kept, even if it is in the future.

## Push notifications

Users with access to a session (`quiz_session_access`) get a push, in their own
language, with the challenge name as title and a link to the challenge:

- **When it opens** (`DRAFT → OPEN`), by hand or by the scheduler:
  `Resolver.NotifyQuizSessionOpened`.
- **When they are granted access while it is `OPEN`**
  (`bulk.Service.GrantQuizSessionAccess`). Only users who did not have access
  yet. A grant on any other state sends nothing.

Not sent when a session is reopened, or to users who enroll in the challenge
themselves. The text is `quiz_session.opened` in `backend/i18n/*.json`. The type is
`challenge_available`. A user granted access just as the session opens can be
sent two; the shared tag makes the device show one.

Recipients are read right after the transition, before the background send
starts, so someone who gets access later is not included. Just before sending, the
session is checked again: nothing goes out if it is no longer open or its
`lock_at` has passed. Up to 4 sessions are sent at a time per process.

Sends are fire-and-forget: a process that stops during one loses the rest.

Like the other side effects, the scheduler's push is sent by the process that
opened the session. A backend without VAPID keys that shares the database can
therefore open a session without anyone being pushed.

## Reopen clears times that have passed

`reopenQuizSession` (`ReopenQuizSession` query) clears `lock_at` and
`finish_at` when they are `<= now()`. Otherwise the scheduler would lock the
reopened session again on its next run, and finish it if `finish_at` had passed
too, and the admin could not fix the times because the session is no longer a
`DRAFT`.

Times still in the future are kept: a session locked early by hand and then
reopened still locks at its scheduled time. A reopened session without a future
`lock_at` stays open until an admin locks it.
