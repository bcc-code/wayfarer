# Agent instructions

Project rules are in `CLAUDE.md`, `backend/CLAUDE.md` and `frontend/CLAUDE.md`.
This file holds workflows for agents.

## Load testing on throwaway Hetzner boxes

Details, history and results: `notes/loadtest-offbox.md` and
`notes/loadtest-results/`. Read them before a new round.

### Boxes

- One **server**: a prod copy built by `ansible/loadtest.yml`. It runs
  `wayfarer@{blue,green}`, Postgres 17 on loopback, and TLS on the box for
  `<ip-with-dashes>.sslip.io`.
- Two **k6 generators**, one shard each. A single generator saturates
  before 10k arrivals.
- The user creates the boxes and gives you their IPs. The first IP is the server
  unless they say otherwise. They are throwaway, so never commit their IPs.
- Seeding, deploying and migrating on these boxes needs the user's go-ahead
  for **these** boxes. Never point the scripts at anything else.

### Setup (once per set of boxes, from `backend/`)

1. Wait for SSH. Remove stale host keys (`ssh-keygen -R <ip>`). Then install
   `cmd/loadtest/results/lt_ed25519.pub` into root's `authorized_keys` on all
   boxes, using the user's agent key. This runs outside the sandbox.
2. `./scripts/loadtest-lt.sh hosts <server-ip> <gen1-ip> <gen2-ip>`
3. `./scripts/loadtest-lt.sh provision` (Ansible, takes a few minutes)
4. `./scripts/loadtest-lt.sh env`
5. `./scripts/loadtest-lt.sh deploy`. The **first deploy fails by design**:
   the first boot runs the migrations, then exits because the DB is empty.
6. `./scripts/loadtest-lt.sh seed`: 13,162 gendata users and about 484k journal
   rows. It runs as one psql session, so it uses one core and takes about 10
   minutes, most of it draining the leaderboard queue.
7. `./scripts/loadtest-lt.sh deploy` again. It should be healthy now.
8. Mint tokens with the runner of the test you will run (`<runner> config`).

If the box has less than 12 GB RAM, lower `GOMEMLIMIT` in
`/opt/wayfarer/wayfarer.env` to about 50% of RAM and note the deviation.

### Runners (from `backend/`)

| Test | Runner | k6 script |
|---|---|---|
| Betting quiz | `scripts/loadtest-lt.sh` | `k6/betting-quiz-rampspike.js` |
| MAP_PIN / quiz count | `scripts/loadtest-mappin.sh` | `k6/mappin-rampspike.js` |
| Login + accept challenge | `scripts/loadtest-challenge.sh` | `k6/challenge-accept-rampspike.js` |

- Always run **smoke first** (`RAMP_SCALE=0.02`, about 200 users), then the full
  run (`run <label> [--env KEY=VALUE ...]`).
- Each run resets its fixture on the box (`cmd/loadtest/bench/*_box.sh`),
  restarts the server and waits 40s for warmup.
- Both shards then wait for a shared start time (`LOADTEST_START_DELAY` after
  prep; 90s in the older runners, 20s in `loadtest-challenge.sh`). k6 needs
  about 3s to initialise 5.5k VUs on a 16-vCPU generator, so 20s is
  plenty there. A box that looks idle during that wait is expected. Keep the 40s
  warmup: Auth0 logins 401 until the server's 30s JWKS retry.
- The standard load curve is the front-loaded 10s stampede: cumulative 1k@1s,
  5k@2s, 8k@4s and 10k@10s, as constant-arrival-rate phases.
- Results go to `cmd/loadtest/results/<label>-<UTC>/` (gitignored), and
  `analyzerun` summarises them. The summary prints per-request
  p50/p95/p99/max, TLS, CPU peaks and the fixture checks.
- Redirect runner output to a log file **without** `| tail`, so progress can
  be read while the run is going.

### Gotchas

- **Local DNS:** the Mac's resolver can answer `0.0.0.0` for `*.sslip.io`, and
  then local health checks fail even though the server is fine. Check from a
  generator. The runners pass `LOADTEST_RESOLVE=<domain>:443:<ip>`, which
  `loadtest-remote.sh` hands to curl as `--resolve`.
- **SSH rate limit:** the prod firewall allows 6 connections per 30s. The runners
  multiplex SSH. In loops, give `ssh` `</dev/null`.
- **Process visibility:** the sandbox hides other processes, so check runs on
  the boxes (`pgrep -a k6`, `pidstat`) rather than locally.
- **Token expiry:** tokens expire after 7 days. Re-run `config` if auth suddenly fails.

### Reporting

Write a dated note in `notes/loadtest-results/`. Include the setup (box specs,
commit, deviations), arrivals delivered vs planned, failures, the fixture
checks, and the latency of every request name (p50/p95/p99/max).
Add CPU peaks for the server, Postgres and the generators: generators near
100% mean k6 latencies are inflated. Leave the boxes running until the user
confirms.
