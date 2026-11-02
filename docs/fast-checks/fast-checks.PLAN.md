# fast-checks: one fast check call for wowsim agents

**Status:** landed (P1, P2, P3 on master). Idle-machine timings skipped by the user's call; the table
below holds the numbers measured with the AC server up. Follow-up: parallel `tools/simval` and
`sim/optimizer` tests, planned as its own effort. Branch `fast-checks`, worktree
`G:\DevStuff\GitHub\wowsimwotlk-checks`.

## Notes from P1 and P2

- `tools/check/README.md` is the routing's source of truth; it routes more than the P2 table below
  (`ui/**/*.json` and `ui/` scripts to `go-test` too; `docs/` scripts by extension).
- Loaded machine: no-op check 12 s, `--fresh` full 198 s (int-check's median was 504 s), one-spec
  edit ~3 min 15 s: any spec edit reruns `tools/simval` (~190 s) and `sim/optimizer` (~116 s), whose
  160 and 227 tests run serially (no `t.Parallel`). That bounds the one-spec target; a follow-up, not
  this plan's scope.
- [ac] files (streamed to `/ac`), DBCs and the live DB are outside the module, so a cached test doesn't
  see them change; `--fresh` covers it. Option: unpack [ac] inside the module (e.g. `/wotlk/.ac`,
  symlinked from `/ac`) so go hashes it.
- Two checks started within ~1 s can both take a slot; a `kill -9` leaves the container holding one.

## Timings

Wall seconds, AC server up. Before: agents' runs and int-check logs from Oct 19–26.

| Task | Before | After |
|---|---|---|
| Full Go suite, `-count=1` | ~230 (int-check's test step) | 191–198 |
| Full Go suite, unchanged tree | not cached (goldens never cached) | 5 |
| `./sim/rogue`, `-count=1` | — | 26 |
| tsc | 98–137 | 10 |
| eslint | ~37 per file | 1–5 total |
| check, no-op rerun | — | 12 |
| check, one-spec edit | — | ~195 (simval and optimizer rerun) |
| Integration check, all fresh | int-check: ~366 idle, 504 median | 198 |
| UI build, clean | `make dist`: 237 median | 87–90 (`dock.sh dist`) |
| UI build, unchanged | — | 6 |
| Dev server ready after a UI edit | ~237 build + ~183 start | 82–87 (`dock.sh dev-up`) |

## Context

Agents lose most of their shell time to checks. Over Oct 19–26 (105 transcripts, 8,271 shell calls), 15.2 of
18.6 blocked hours (82%) went to checks or to waiting on them:

| Sink | Share of check time | Cause |
|---|---|---|
| Poll loops on backgrounded tests / int-check | 22.5% | runs outlive the 10 min tool limit; agents `sleep` + `tail` |
| eslint | 12.1% | one type-aware process per file, ~19 s startup, twice per file (old and new): 16 files = 635 s |
| UI path: `make dist` (median 237 s), dev-server waits, uitest | ~29% | builds over the bind mount, curl wait loops |
| Scoped `go test` re-runs | 13.5% | ~7.4 s fixed cost per `dock.sh test` (two containers); 57 (agent, package) pairs ran 3+ times |
| Full suites | 106 runs | implementer, reviewer and fixer each rerun it on the same tree; 95% of runs force `-count=1` |
| int-check.sh | median 504 s | test, delta, vet, simval, gofmt, tsc, eslint run one after another |

Measured this session:
- Loading Go packages over the Windows bind mount: 46 s. The same tree streamed into a tmpfs with `tar`: 8.5 s.
- `tsc --noEmit`: 98–137 s over the mount, 23 s streamed (`node_modules` included; tar costs 1.6 s).
- Container start is 0.65 s, so fixed cost comes from the mount, not Docker.
- int-check per step (idle): test ~230 s, vet + simval ~37 s, gofmt + tsc ~100 s, then eslint.
- Golden suites never cache: `Done` writes `.results.tmp` at the end of every run, and Go refuses to cache a
  test that read a file younger than 2 s.

mod-playerbots solved the same thing with `~/.claude/scripts/pb-check` (+ `pb-syntax-check.sh`): one call
takes the changed paths, runs every applicable check in parallel, streams sources into the container by tar
instead of a bind mount, caps concurrent check containers at 2 (docker label, `BUSY` exit), prints one line
per check (`name STATUS what secs`) and only failure logs, and deletes logs on success. Its
`CLAUDE.local.md` rule: one foreground call per batch of edits, over everything changed so far, never
several calls over subsets.

User decisions (planning Q&A and `/grill-me`, 2026-11-02):
- UI Playwright tests stay out of the check; it prints a hint instead.
- Go's test cache is on by default; `--fresh` forces a full rerun, and the wave loop's integration check
  passes it. Reviewers rerun the check after their fixes without `--fresh`.
- The tool lives in the repo (`tools/check/`), on its own branch and worktree. P3 (UI build, dev server)
  is in scope as the last phase.
- `dock.sh test` and `tsc` stream too; `run`/`exec` keep the mount.
- `.results.tmp` is written only for a suite that differs from its golden.
- The check needs paths or `--base`; eslint compares per-file, per-rule counts; at most 2 checks run at
  once (targeted `dock.sh test` runs take no slot).
- The foreground, one-call-per-batch rule goes in CLAUDE.md's hard rules. `int-check.sh` is deleted. Wave
  `verify` lists keep only what the check doesn't cover.
- Golden-only failures report `MOVED` (exit 5), not `FAIL`.
- Agents start dev servers only via `dock.sh dev-up`; the UI build keeps its `tsc`; no incremental tsc for
  now.

## Effort setup

- Slug `fast-checks`: plan at `docs/fast-checks/fast-checks.PLAN.md` (copy of this file, written first).
- Branch `fast-checks`, worktree `G:\DevStuff\GitHub\wowsimwotlk-checks`. **Ask the user before creating
  either** (git rule; workflow.md says worktrees only on request).
- Register in `docs/guide/workstreams.md`: owns `tools/check/`; carve-outs: `dock.sh` streamed mode and new
  `dist`/`dev-up` commands (azerothcore-parity owns `tools/acore/`), `Done` in `sim/core/test_suite.go`
  and `dock.sh delta`'s no-tmp message (test-enrichment), `docs/wave-loop/int-check.sh` and the
  `wave-loop.workflow.js` brief (wave-loop), the `dev` service command in `compose.yaml` (docker-build).
- Phase loop per CLAUDE.md: an implementer subagent, a fresh reviewer that fixes and re-verifies, then commit
  on `fast-checks` and `git -C [sim] merge --ff-only fast-checks` ([sim] on `master`, clean). Docs edits go
  through `/compact-docs-writer` (wording pre-approved).
- Before P1, record a baseline on an idle machine in the PLAN: `dock.sh test -count=1 ./sim/... ./tools/... ./cmd/...`,
  `dock.sh test -count=1 ./sim/rogue`, `dock.sh tsc`, `dock.sh exec make dist/wotlk/.dirstamp`, all with `time`.

## P1: streamed container runs, cacheable goldens

**`tools/acore/dock.sh` streamed mode** (a `stream` helper used by `test`, `tsc`, and later `dist`):
- Host side: file list = `git ls-files -co --exclude-standard` minus `git ls-files -d`, plus generated files
  when present (`sim/core/proto/*.pb.go`, `ui/core/proto/*.ts`, `ui/core/index.ts`, `binary_dist/`, generated
  `ui/*/index.html`), plus `node_modules` only for node commands. `tar --force-local -cf - -T <list>` into
  `docker run -i --rm --tmpfs /wotlk:exec,size=8g`, same volumes and mounts as `dock()` (gomod, gocache,
  `/dbc`, `/ac`, host gateway), plus a bind-mounted out dir `<root>/tmp/dock-<pid>/` at `/out`.
- Container side: extract to `/wotlk` (same path as the mount, so `/wotlk/...` arguments keep working),
  `touch /tmp/stamp`, generate missing or stale protos and `binary_dist/dist.go` in this same container
  (drops `ensure_go_deps`' second container), run the command, then tar every file newer than the stamp
  (outside `node_modules`) to `/out/back.tar`. Host extracts it into the worktree, removes the out dir,
  exits with the command's code. So `-update` fixtures, `.results.tmp` and `SUITE_DEPTH_DIR=/wotlk/tmp/...`
  outputs still land, and regenerated protos reach the host. Files appear only when the run ends; a file a
  test deletes stays on the host.
- Before extracting, `test` deletes the host's `.results.tmp` in the package dirs it tested (the container
  writes their dirs, from `go list -f '{{.Dir}}' <args>`, to `/out`): a suite with no fresh `.tmp` passed.
- `run` and `exec` keep the bind mount: long tools write files and logs into the tree while they run.
- Set `NPM_CONFIG_UPDATE_NOTIFIER=false` in every container (84 outputs carried `npm notice` noise).

**Cacheable golden suites** (`sim/core/test_suite.go`, `IndividualTestSuite.Done`): write
`<suite>.results.tmp` only when `t.Failed()` (a missing golden already fails the test); otherwise
`os.Remove` a stale one, ignoring not-exist. A passing suite then reads only its golden and caches; `delta`
shows only suites that moved. `dock.sh delta` with no `.results.tmp` prints "every suite that ran matches
its golden" and exits 0 instead of "run a test first".

**Verify**: streamed `dock.sh test` gives the same pass/fail as the mount on a golden-moving edit (e.g. a
rogue constant, reverted after), and only the moved suite has a `.results.tmp`; `-update` on
`TestDeriveFixtureGolden` writes back to the host. Run the full set twice: every package should come back
`(cached)` the second time. Go ignores files outside the module (simval's `t.TempDir` fixtures) for caching,
but files inside it written during the run block it. Any package over ~10 s that doesn't cache gets fixed or
listed in the README. Check `go vet` caches too; if not, vet only the changed packages. Re-time the baseline
commands.

## P2: `tools/check`, and adopting it

**`tools/check/check.sh [--fresh] [--dry-run] [--base <ref>] [<path>...]`**, Bash, runnable from Git Bash
and as `bash tools/check/check.sh` from PowerShell. Paths are repo-relative or absolute; `--base` adds every
file changed since `<ref>`, committed or not, plus untracked (int-check's `changed()`), and is the eslint
baseline (default `HEAD`). Paths or `--base` are required: [sim] is shared, so no implicit "all changes".

Routing, first match wins: `tools/uitest/`, then `*.md`/`docs/`, then by extension, then by location:

| Changed | Checks |
|---|---|
| `*.go`, `go.mod`, `go.sum`, any other file outside `ui/` that no row above matches | `go-test`: `go test --tags=with_db -timeout 40m ./sim/... ./tools/... ./cmd/...` (`sim/web` included; the cache narrows it; `-count=1` with `--fresh`); `go-vet` on the same set; `gofmt` on changed `.go` via `tr -d '\r'` |
| anything under `sim/`, `tools/simval/` | `simval`: `go run ./tools/simval -records sim/core/testdata/simval/simval.jsonl` |
| `proto/*.proto` | regenerate protos in the container, then the Go checks and `tsc` |
| `.ts/.tsx/.js/.cjs/.mjs` in tsconfig scope, `tsconfig.json`, `package*.json`, `vite.config.js` | `tsc`; `eslint` on the changed script files vs the baseline; uitest hint |
| `tools/uitest/**` | uitest hint only |
| `*.sh`, `*.py` | `scripts`, on the host: `bash -n` plus an LF check, `python -m py_compile` |
| `*.md`, `docs/**` | nothing |

- One streamed container (P1 helper) runs every container check at once, each as a background job writing
  `<name>.log/.rc/.t` to `/out`; `node_modules` is streamed only when `tsc` or `eslint` runs. `scripts` runs
  on the host alongside.
- eslint: in the container, `cp -al /wotlk /wotlk-base`, then replace the changed files with their baseline
  copies (host `git show <ref>:<path>`, streamed in; `rm` before writing, to break the hard link; new files
  have no baseline). One `npx eslint --format json` over the changed files in each tree, both in parallel.
  FAIL when a file's count for a rule grows; print the new messages for that rule.
- Fresh `.results.tmp` files come back to the host; before extracting, delete the host's old ones under
  `sim/` (a suite without a fresh one passed, so it equals its golden).
- Concurrency: at most `CHECK_SLOTS` (2) containers labelled `wowsim-check`; wait up to `CHECK_WAIT`
  (300 s), then exit 4 `BUSY`. Only the check takes a slot.
- `MOVED`: when every failure in `go-test` is a golden suite row that `delta` lists as moved, the status is
  `MOVED` and the delta lines print. A build error, panic, RotationGuard or any other failing test makes it
  `FAIL`. MOVED is acceptable only when the change meant to move those suites: judge the delta per
  testing.md, then `dock.sh promote <dir>`.
- Output, modelled on pb-check: one line per check (`name STATUS what secs`), `skipped:`, the uitest hint
  when UI scripts changed, then only failing checks' logs, about 100 lines in all. A failed golden suite
  shows its `dock.sh delta` suite and test lines (no ability lines), not the raw ability log; other Go
  failures show their `--- FAIL` blocks, capped per package. Last line `OK: all N checks passed` or
  `FAILED: <names> (n of m checks; full logs: <dir>)`. Exit 0 pass, 1 fail (wins over the rest), 2 usage,
  4 busy, 5 moved.
- Logs go to `tmp/check/<timestamp>/` and are deleted on pass; `CHECK_LOGS=<dir>` writes and keeps them
  there (the wave loop's `.wave-loop/logs/checks/<name>`).
- `--dry-run` prints the routing without Docker. `tools/check/check_test.sh` runs path sets through it
  against expected check lists. `tools/check/README.md` holds usage, routing, exit codes, env.

**Adoption** (via `/compact-docs-writer`):
- `CLAUDE.md` hard rule: verify with `tools/check/check.sh <every path changed>` (or `--base <ref>`) in one
  foreground Bash call with `timeout: 600000`, once per batch of edits over everything changed so far;
  never several calls over subsets, never `sleep`/poll loops (if the call moves to the background, wait for
  its notification); `FAIL` ends the cycle (fix or report); `MOVED` needs the delta judged against the
  intended change before promoting. Doc-map row for the README.
- `testing.md`: the check is the default verification. Keep the targeted commands (`dock.sh test -run`,
  race, benchmarks, slow suite, depth runs) for their purposes. `(cached)` means it passed on identical
  inputs. Drop the "add `-count=1`" advice and the hand-run eslint recipe. Goldens: `.results.tmp` exists
  only for a suite that differs.
- `dev-environment.md`: `test`/`tsc`/`dist` stream the checkout and copy back what they write;
  `run`/`exec` mount it.
- `workflow.md` steps 1–3 and the wave-loop RUNBOOK: implementer and reviewer verify with the check; the
  reviewer reruns it after its fixes (an unchanged tree answers from cache). RUNBOOK 4.3 becomes
  `CHECK_LOGS=… tools/check/check.sh --fresh --base <pre-merge sha>` plus `dock.sh delta`; delete
  `docs/wave-loop/int-check.sh`. WI rule "build and test only through dock.sh" becomes "verify through
  the check, everything else through dock.sh".
- `wave-loop.workflow.js` brief: the verification line names `bash <wt>/tools/check/check.sh --base <baseSha>`
  first, then the item's own `verify` commands, with the foreground/no-poll rule. RUNBOOK: an item's
  `verify` list holds only what the check doesn't cover (live e2e, depth runs, a specific benchmark).

**Verify**: `check_test.sh` passes. On the worktree: a docs-only change says "nothing to check"; a no-op
rerun on an unchanged tree finishes in under ~30 s; a one-spec edit reruns only that spec and its importers;
a golden move reports `MOVED` (exit 5) with its delta lines and `dock.sh promote` works on the copied-back
`.tmp`, while the same move plus a broken non-golden test reports `FAIL`; a new eslint
error in a file with old errors FAILs, the old errors alone pass; a misformatted CRLF `.go` file FAILs
gofmt; three concurrent checks: the third waits (and with `CHECK_WAIT` small, exits 4). `--fresh` full run
time is compared against int-check's ~6 min.

## P3: UI build and dev server

- `dock.sh dist`: streamed `make dist/wotlk/.dirstamp devserver` with `SIM_COMMIT` from the host, streaming
  `dist/` and `node_modules` in so make stays incremental, copying back `dist/` and the `wowsimwotlk`
  binary.
- `dock.sh dev-up` (honours `WOTLK_DEV_NAME`, `WOTLK_DEV_PORT`): runs `dist`, then
  `docker compose up -d --force-recreate dev` with `WOTLK_DEV_PREBUILT=1` and `SIM_COMMIT`, and blocks until
  `GET /wotlk/` answers 200, or the container exits or 5 min pass (then prints its last 40 log lines). No
  curl loops in agents.
- `compose.yaml` `dev` command: skip the `make` when `WOTLK_DEV_PREBUILT=1`. Plain
  `docker compose up -d dev` still builds over the mount, as today.
- The UI build keeps its `npx tsc --noEmit` (it guards the prod image build).
- Docs: agents start dev servers only with `dock.sh dev-up` (dev-environment Dev server section, uitest
  README "after a UI change"); the check's uitest hint names `dev-up`.
- **Verify**: `dev-up` from a clean `dist/` and after a one-file UI edit; uitest smoke passes against it;
  times against the baseline `make dist` (237 s median) and the ~183 s dev-server start.

## Critical files

- `tools/acore/dock.sh` (streamed helper, `test`, `tsc`, `dist`, `dev-up`, `delta` message)
- `sim/core/test_suite.go` (`Done`)
- new `tools/check/check.sh`, `check_test.sh`, `README.md`
- `compose.yaml` (`dev` command)
- `CLAUDE.md`, `docs/guide/{testing,dev-environment,workflow,workstreams}.md`,
  `docs/wave-loop/wave-loop.RUNBOOK.md`, `docs/wave-loop/wave-loop.workflow.js`, `tools/uitest/README.md`;
  delete `docs/wave-loop/int-check.sh`
- Reference: `~/.claude/scripts/pb-check`, `pb-syntax-check.sh` (structure, slots, summary format);
  `docs/wave-loop/int-check.sh` (`changed()`, eslint baseline idea).

## Done when

Before/after table in the PLAN (baseline vs P1 vs P2 vs P3) shows: a no-op check under ~30 s, a one-spec
check well under the old 141 s full suite, a `--fresh` full check under int-check's ~6 min, tsc ~23 s,
`dev-up` well under make dist + start (~7 min). Durable facts promoted into the guide pages and README;
`workstreams.md` updated; the PLAN's status line says landed.
