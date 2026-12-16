# Quiz Session Scheduling

A quiz session moves `DRAFT → OPEN → LOCKED → FINISHED`. An admin can also
reopen a session (`LOCKED → OPEN`). Each step happens either when an admin
presses the button or when the session's scheduled time passes.

## Scheduled times

`open_at`, `lock_at` and `finish_at` on `quiz_sessions`, all optional. They can
only be edited while the session is a `DRAFT` (`updateQuizSession`).

The scheduler (`internal/handlers/quiz_scheduler.go`,
`RunScheduledTransitions`) moves every session whose time has passed, in this
order:

| Step | Picks sessions where | Query |
|---|---|---|
| open | `DRAFT` and `open_at <= now()` | `GetSessionsPendingOpen` |
| lock | `OPEN` and `lock_at <= now()` | `GetSessionsPendingLock` |
| finish | `LOCKED` and `finish_at <= now()` | `GetSessionsPendingFinish` |

One run can move a session through several steps if several of its times have
passed. Finishing settles bets (`SettleFinishedSession`) before clients are
pinged and the `quiz_session_finished` webhook is sent, like an admin finish.

Every transition is a conditional update (`UpdateQuizSessionState`, `WHERE
state = <from>`), so when an admin and the scheduler, or two schedulers, race,
only one of them acts on the session.

## Manual transitions stamp the time

A manual open, lock or finish sets the matching `*_at` to `now()` when it was
empty. A time that was already set is kept, even if it is in the future.

## Reopen clears times that have passed

`reopenQuizSession` (`ReopenQuizSession` query) clears `lock_at` and
`finish_at` when they are `<= now()`. Otherwise the scheduler would lock the
reopened session again on its next run, and finish it if `finish_at` had passed
too, and the admin could not fix the times because the session is no longer a
`DRAFT`.

Times still in the future are kept: a session locked early by hand and then
reopened still locks at its scheduled time. A reopened session without a future
`lock_at` stays open until an admin locks it.
