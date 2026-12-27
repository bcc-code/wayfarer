# Maintenance Cron Jobs

What to schedule, and where. All need `Authorization: Bearer <API key>`.

| Endpoint | What it does |
|---|---|
| `POST /api/maintenance/sync-user-data` | Refreshes existing users' data from Members. No `?limit=` = whole table. |
| `POST /api/maintenance/import-new-members` | Creates users for newly-eligible members (e.g. just turned 12). |
| `POST /api/maintenance/cleanup-auth-sessions` | Deletes auth sessions expired or revoked more than 30 days ago. |

Quiz session transitions (scheduled open/lock/finish) are not a cron job: the
backend runs them itself every 10 s. `POST /api/scheduler/quiz-session-transitions`
runs them once on demand. See `quiz-session-scheduling.md`.

## Where they are scheduled

On the prod box, via `ansible/roles/jobs` (systemd timers, schedules in
`wayfarer_jobs` in `ansible/group_vars/all.yml`, all Europe/Oslo):

| Job | Schedule | Calls |
|---|---|---|
| `export-translations` | hourly at :00 | `POST /api/translations/export/all` (`X-Export-Key: $TRANSLATIONS_EXPORT_KEY`) |
| `sync-ssf` | daily 05:00 | `POST /ssf/sync/hidden-treasures-podcast` (`X-Sync-Key: $SSF_SYNC_KEY`) |
| `sync-members` | Tue 02:00 (Monday night) | `sync-user-data`, then `import-new-members` (Bearer key from the `cron:` entry in `EXTERNAL_API_KEYS`) |
| `cleanup-auth-sessions` | Sun 03:00 | `cleanup-auth-sessions` (same Bearer key) |

`export-translations` and `sync-members` report each run to Gatus
(`interactcron_translations` / `interactcron_members`; per-job tokens in
vault as `vault_gatus_tokens`, keyed by job name).

All keys are read from `/opt/wayfarer/wayfarer.env` at run time. Logs:
`journalctl -u wayfarer-job-<name>`. These replaced the Google Cloud
Scheduler jobs; the trigger endpoints only accept POST (a GET is a 404).
