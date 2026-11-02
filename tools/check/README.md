# tools/check

One call runs every check the changed files need, at once, and prints one line per check.

```sh
bash tools/check/check.sh [--fresh] [--dry-run] [--base <ref>] [<path>...]
bash tools/check/check_test.sh   # its own tests, no Docker
```

- Paths are repo-relative (from the root, not the cwd) or absolute (Windows forms too); `.` and `..`
  resolve, and a directory stands for its files. A deleted file still routes. Exit 2 when every path
  was skipped.
- `--base <ref>`: adds every file changed since `<ref>`, committed or not, plus untracked ones. It's
  also eslint's baseline (default `HEAD`).
- Paths or `--base` are required: [sim] is shared, so there's no implicit "all changes".
- `--fresh`: `-count=1`, rerunning every Go test. Go's cache doesn't see `/ac`, `/dbc` or the live DB,
  so use it after those change.
- `--dry-run`: prints the routing without Docker.

## Routing

First match wins:

| Changed | Checks |
|---|---|
| `tools/uitest/**` | uitest hint only |
| `*.md`; `docs/**` but its scripts | nothing (docs' `.sh`/`.py` and JS route below: tsc compiles `wave-loop.workflow.js`) |
| `*.go` | `go-test`, `go-vet`, `gofmt` |
| `go.mod`, `go.sum` | `go-test`, `go-vet` |
| `proto/*.proto` | `go-test`, `go-vet`, `tsc` (the container regenerates stale protos) |
| `.ts/.tsx/.js/.jsx/.cjs/.mjs` in tsconfig scope | `tsc`; under `ui/` also `go-test` (sim/optimizer reads some), uitest hint, and `eslint` for `.ts/.tsx/.js/.jsx` (`lint:js`'s scope); `vite.config.js` also the hint |
| `tsconfig.json`, `package*.json` | `tsc`, uitest hint |
| `*.sh`, `*.py` | `scripts` |
| `ui/**/*.json` | `go-test` (golden suites load APLs and gear sets), `tsc`, uitest hint |
| other `ui/**` | uitest hint only |
| anything else | `go-test`, `go-vet` |

Anything under `sim/` or `tools/simval/` that reaches the extension rows also gets `simval`.

| Check | Runs |
|---|---|
| `go-test` | `go test --tags=with_db ./sim/... ./tools/... ./cmd/...` |
| `go-vet` | `go vet --tags=with_db` on the same set |
| `gofmt` | `tr -d '\r' < f \| gofmt -d` per changed `.go`; fails on a file the container lacks (gitignored, or a wrong-case path) |
| `simval` | `go run ./tools/simval -records sim/core/testdata/simval/simval.jsonl` |
| `tsc` | `npx tsc --noEmit` |
| `eslint` | the changed files as they are and at the baseline; fails when a file's count for a rule grows |
| `scripts` | on the host: `.sh` must be LF and pass `bash -n`; `.py` must `py_compile` |

All but `scripts` run as parallel jobs in one container, which `dock.sh`'s `stream` fills with the
checkout (plus [ac]'s subset for `go-test`). Fresh `.results.tmp` files come back; the old ones under
`sim/` are deleted first, since a suite that wrote none matches its golden. Go's test cache is shared
with `dock.sh test`: both pass `-timeout 40m` (through `GOFLAGS`) and stream `node_modules`
([why](../../docs/guide/dev-environment.md#toolchain-container)). `(cached)` means it passed on
identical inputs.

## Output and exit

One line per check (`name STATUS what secs`), `skipped:`, the uitest hint, then only the failing
checks' logs, then a last line: `OK: …`, `MOVED: …` or `FAILED: …` with the log dir.

| Status | Exit | Meaning |
|---|---|---|
| `PASS` | 0 | |
| `FAIL` | 1, wins over the rest | |
| | 2 | usage |
| `BUSY` | 4 | `CHECK_SLOTS` checks still ran after `CHECK_WAIT` |
| `MOVED` | 5 | `go-test` failed only on golden suite rows |

`MOVED` needs every failing test to be a golden suite that wrote a `.tmp`, failing only on its rows
or on golden tests it no longer runs. A RotationGuard failure, a suite's other errors, any other
failing test, a panic or a build error is `FAIL`. A moved suite shows its `dock.sh delta` suite and
up to 8 test lines (Average rows first, AllItems last); one that moved only stats or stat-weights rows (which delta doesn't list) gets a line
saying so. Judge each delta against the intended change ([testing](../../docs/guide/testing.md#goldens)),
then `dock.sh promote <dir>`.

## Env

| Var | Default | |
|---|---|---|
| `CHECK_LOGS` | `tmp/check/<timestamp>-<pid>/`, deleted on pass or `BUSY` | log dir; when set, kept |
| `CHECK_SLOTS` | 2 | containers labelled `wowsim-check` at once; `dock.sh test` takes none |
| `CHECK_WAIT` | 300 | seconds to wait for a slot |
| `PYTHON` | `python` | host Python for `scripts` and the eslint comparison |

`dock.sh`'s `WOWSIM_IMAGE`, `DBC_DIR`, `AC_DIR`, `AC_DSN` and volume vars apply too.

An INT or TERM removes the check's container (`wowsim-check-<pid>-<n>`) and exits. A kill that skips
the trap (`kill -9`, a closed terminal) leaves it running and holding a slot: `docker rm -f` it.
