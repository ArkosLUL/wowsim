# Dev environment

Host, toolchain container, protos, builds, running the sim. For verification, see [testing.md](testing.md).

## Host

- Windows 11, with Git Bash and PowerShell. `core.autocrlf=true`, so working-tree files are CRLF.
- Missing: Go, make, the mysql CLI, `bc`.
- Present: Python 3.14, Docker and Node. `node_modules` was installed from Linux, so npx, tsc and eslint
  only work in the container. `tools/uitest` has its own, installed on the host.
- Versions come from `go.mod` (Go 1.23), `Dockerfile` (`golang:1.23-bookworm`, `node:19.8.1`) and
  `.nvmrc`. The README's versions are stale.

## Toolchain container

`compose.yaml`'s `toolchain` service runs the Dockerfile's `toolchain` stage (Go, protoc, node; image
`wowsims-wotlk-dev`) with the checkout at `/wotlk` and Go caches in volumes `wotlk-gomod`/`wotlk-gocache`:

```sh
MSYS_NO_PATHCONV=1 docker compose run --rm toolchain sh -c '<command>'
docker compose build toolchain   # after a Dockerfile change
```

- Run it from the worktree you're working in: it mounts the compose file's directory. Each worktree is
  its own compose project.
- From PowerShell, drop `MSYS_NO_PATHCONV=1`.
- The cache volumes are external: on a new machine, `docker volume create` both first.
- The live DB is `host.docker.internal:3306`. For `ac-database:3306`, use plain `docker run` with the
  same image and volumes plus `--network azerothcore-wotlk-pb_ac-network`.
- The image has no docker CLI. Copy DBCs out on the host first, or mount the client-data volume
  ([azerothcore-server.md](azerothcore-server.md#dbcs)).
- `tools/acore/dock.sh` wraps all of this. It uses image `wowsim-toolchain`,
  volumes `wowsim-gomod`/`wowsim-gocache`, and mounts DBCs at `/dbc`. Subcommands:
  `build`, `proto`, `test [args]`, `tsc`, `dist`, `dev-up`, `run <pkg> [args]`, `exec <cmd>`, `dps`, `delta`,
  `promote <dir>`. `exec` quotes its arguments, so compound commands need `exec bash -c '…'`.
  - `test`, `tsc` and `dist` stream the checkout (git's files plus the generated protos, `binary_dist/`,
    `node_modules`, and for `dist` also `dist/`) into a tmpfs, and copy back what the run created or
    changed when it ends; a file it deletes stays. `run` and `exec` mount it, so writes land as they happen.
  - `test` streams `node_modules` whenever there is one: `sim`, `tools/simval` and `spellset` list the
    checkout's root through `go/build`, so its entries are part of their test cache key, which
    [tools/check](../../tools/check/README.md) shares. The check streams too, running all its container
    checks in one container.
  - Every container gets `GOFLAGS=-timeout=40m` ([why](testing.md#go)).
  - Files keep their host mtimes; dirs (except `node_modules`) get a fixed one, since go's test cache
    hashes each opened dir's mtime and a host dir's moves with every ignored file made or deleted in it.
  - `dist` runs `make dist/wotlk/.dirstamp devserver` with `SIM_COMMIT` (default: the host's HEAD) and
    copies back what it wrote to `dist/` and the `wowsimwotlk` binary. Make stays incremental: file
    mtimes and `node_modules`' survive the copy. ~85 s cold or after a UI edit (`tsc` + `vite`), ~6 s
    unchanged; over the mount, ~237 s (agents' median).
  - The host's tar drops the exec bit of `node_modules`' ELF binaries (vite's esbuild gets EACCES), so
    `dist` makes every file there executable, as the mount shows them.
  - Vite leaves an outDir outside its root alone: after a vite rebuild, `dist` deletes the `bundle/`
    files it didn't write, on the host too.
  - Streamed runs never write `node_modules` back: `tsc` and `dist` reinstall a stale one over the mount
    first.
  - [ac] is at `/ac`: `run` and `exec` mount it read-only, `test` copies in a subset over stdin (so its
    `.env` credentials never touch disk), `tsc` and `dist` get none. The subset: `*.cpp`, `*.h`, `*.hpp`, `*.conf`,
    `*.conf.dist` and `*.env` under `src`, `modules`, `configurationOverrides` and `env/dist/etc/modules`,
    skipping `.git`, `build`, `node_modules` and `deps` dirs (`ac_tar` in `dock.sh`). A test reading
    another [ac] file needs it extended. Why: go's test cache runs `EvalSymlinks` on every file a test
    opened outside the module, ~43 s for spellmods' 3,900 over the mount.
- The `wotlk-toolchain` image is a stray duplicate of the toolchain image.

## Protos

The generated `sim/core/proto/*.pb.go` and `ui/core/proto/*.ts` files are gitignored. Regenerate them
after a fresh clone or any `proto/*.proto` change. Run these lines in the container: host `npx protoc`
fails, and `make proto` can re-run `npm ci`.

```sh
protoc -I=./proto --go_out=./sim/core ./proto/*.proto
npx protoc --ts_opt generate_dependencies --ts_out ui/core/proto --proto_path proto proto/api.proto
npx protoc --ts_out ui/core/proto --proto_path proto proto/test.proto
npx protoc --ts_out ui/core/proto --proto_path proto proto/ui.proto
```

## Build

- `make wowsimwotlk` builds the full server with the UI embedded.
  - `make devserver` compiles only the Go server.
  - `make dist/wotlk/.dirstamp` builds the wasm and vite UI.
- `sim/web` doesn't compile without `binary_dist/dist.go` (`make binary_dist/dist.go`), and neither does
  `go mod tidy`.
- Plain `go build` of a tool drops a binary in the repo root. Use `-o /dev/null`, e.g.
  `go build -o /dev/null ./tools/database/gen_db`.
- Item DB: `make items` runs `gen_db -gen=azerothcore`, the Classic build from `assets/db_inputs/` with
  item data from the live server ([ADR 0002](../adr/0002-item-data-from-live-db.md)). It needs the live DB
  and a copy of the live DBCs ([README](../../tools/database/gen_db/README.md)). Rerun `accatalog`
  ([README](../../tools/database/accatalog/README.md)) after it: the server catalog's Classic fallbacks
  read `db.json`.

## Run

- **Prod**: `compose.yaml`'s `sim` service, container `wowsims-wotlk`, at http://localhost:3333/wotlk/.
  Run it from [sim] (PowerShell: set `$env:SIM_COMMIT` first):

  ```sh
  SIM_COMMIT=$(git rev-parse HEAD) docker compose up -d --build sim
  ```

  - Without `SIM_COMMIT`, optimizer results say sim "unknown": `.dockerignore` drops `.git`.
  - Failing at once with `additional privileges requested: pass "--allow=fs.read=Dockerfile"` (seen from Git Bash
    with the cwd on a lowercase `g:`): run it from PowerShell with `--project-directory G:\DevStuff\GitHub\wowsimwotlk
    -f G:\DevStuff\GitHub\wowsimwotlk\compose.yaml`.
  - It's distroless: no shell. It serves whatever was built into the image, so rebuild it to see
    changes. After a rebuild, reload every open sim tab: a page from the old build keeps sending its old
    requests.
  - Keep the `/wotlk/` path behind a reverse proxy.
  - Other LAN devices: `http://192.168.49.35:3333/wotlk/` (the host's static IP), with `http://` typed
    out: a browser that tries https first (Brave) fails with `ERR_SSL_PROTOCOL_ERROR`. Docker Desktop's
    firewall rule already lets the port in.
- **`/acoreRoster` wiring**, shared by prod and dev: the AC client-data volume (external), `../.wowsim`
  and `../azerothcore-wotlk-pb/configurationOverrides/Playerbot.env`, relative to the checkout; override
  with `WOWSIM_DIR` and `AC_DIR`. The `--acore*` settings are env vars in `compose.yaml`.
  - `.wowsim/prod.env` holds one line, `AC_DSN=root:password@tcp(host.docker.internal:3306)/` with the
    real password, unquoted, the final `/` included. It stays outside the repo. Without it, only
    `/acoreRoster` fails (503). Compose expands `$` and cuts a ` #` comment in it, while
    `tools/bischain`'s `docker run --env-file` reads it raw: keep both out of the password.
  - `/acoreReforge` also reads `AC_SOAP_USER` and `AC_SOAP_PASSWORD` from `prod.env`, two more lines of
    the same format; `AC_SOAP_URL` is set in `compose.yaml`. Without them, only `/acoreReforge` fails (503).
  - The mounted volume blocks `docker compose down -v` in [ac] until the sim containers are removed.
- **Dev server**: the `dev` service, container `wotlk-dev`, on :3334 since prod holds :3333. `--usefs`
  serves `./dist` from the mounted checkout. No hot reload: `dev-up` again after changes.
  **Agents start it only with `dock.sh dev-up`**: it runs `dist`, recreates the container with
  `WOTLK_DEV_PREBUILT=1` (so the container skips its own over-the-mount `make`, ~183 s) and `SIM_COMMIT`,
  and blocks until `GET /wotlk/` answers 200, or the container exits or 5 min pass (then prints its last
  40 log lines). No curl loops. A failed `dist` removes the container, which would serve a half-landed
  build.

  ```sh
  tools/acore/dock.sh dev-up
  docker compose up -d dev    # by hand: builds over the mount, minutes
  docker compose rm -sf dev   # stop it; plain `down` in [sim] removes prod and leaves dev
  ```

  - `dev-up` passes `SIM_COMMIT` (the host's HEAD) itself. By hand from a worktree, pass
    `SIM_COMMIT=$(git rev-parse HEAD)`: its `.git` points outside the mount, so the container can't read
    the commit. `restart` keeps the commit it was created with: after a commit, `up -d dev` again.
  - Another dev server (e.g. the wave loop's `wotlk-dev-<id>`): run it from its own worktree with
    `WOTLK_DEV_NAME` and `WOTLK_DEV_PORT` set.
  - Dev servers send no GM commands: their `AC_SOAP_URL` is `WOTLK_DEV_SOAP_URL`, empty unless set, so
    `/acoreReforge` answers 503 even with `prod.env`. Set it only for a live run.

- **`GET /acoreRoster`** returns the core raid as acraid's roster JSON
  ([acraid README](../../tools/database/acraid/README.md#from-the-sim-server)), read from the live
  server in one read-only transaction, one request at a time.
  - Flags, each falling back to its env variable; `--help` never shows a DSN:

    | Flag | Env | Required |
    |---|---|---|
    | `--acoreDsn` | `AC_DSN` | yes; no database name needed |
    | `--acoreDbcDir` | `AC_DBC_DIR` | yes |
    | `--acoreNamesFile` | `AC_RAID_NAMES_FILE` | yes; read on every request |
    | `--acoreLeader` | `AC_RAID_LEADER` | no: without it, list order |
    | `--acoreWorldBuffMatrix` | `AC_WORLD_BUFF_MATRIX` | no; read on every request |

  - Errors are `{"code", "error"}`: 400 `bad_request` (any query parameter), 403 `cross_site`,
    405 `method_not_allowed`, 409 `no_roster` (unknown name, empty names file), 500 `server_config`
    (unreadable file, bad DSN), 502 `database` (detail only in the log), 503 `not_configured` (names the
    missing flags), 504 `timeout` (30 s, queue wait included).
  - `AC_DSN` keeps the DSN off the command line. `--pprof`'s listener serves no `/debug/pprof/cmdline`,
    which would hand out `--acoreDsn`.
  - Item stats come from `wotlk/assets/database/db.json` in the files the server serves. It and the DBCs
    are cached by size and mtime, so a changed file needs no restart.
- **`POST /acoreReforge`** (`application/json`) applies reforges to a core-raid character through the
  worldserver's SOAP: `{character, items: [{acSlot, itemId, from, to}]}` becomes
  `reforge apply <name> <slot>:<item>:<from>:<to> ...`, and the reply is `{online, slots: [{acSlot, status, text}]}`.
  - The character must be in the names file; 1–19 items with unique `acSlot` 0–18; `from` and `to` are
    a pair the live config allows (`core.LiveReforging`) or both 0. One request at a time, 30 s.
  - Settings, each falling back to its env variable:

    | Flag | Env | Required |
    |---|---|---|
    | `--acoreSoapUrl` | `AC_SOAP_URL` | yes |
    | `--acoreSoapUser` | `AC_SOAP_USER` | yes |
    | none | `AC_SOAP_PASSWORD` | yes; env only, so it never shows in the process list |
    | `--acoreNamesFile` | `AC_RAID_NAMES_FILE` | yes; shared with the roster |

  - Checks run in this order: 405 `method_not_allowed`, 403 `cross_site`, 503 `not_configured` (before the body
    is read, so a `{}` POST tells a configured server from one that isn't), 400 `bad_request`, 409
    `not_in_roster`. Then 502 `soap` (fault text passes through; 401/403 reads "the SOAP login was refused"; a
    reply that isn't `character <name> online|offline` means mod-reforging is out of date) and 504 `timeout`
    (the worldserver still runs a command it got, so the message says to send again).
  - Each request logs the command it sends and a one-line summary of the reply.
  - The password and user name are masked in every error and log line.
- **API** (`/raidSim`, `/computeStats`) takes binary protobuf. `/version` returns JSON.
  - Encode and decode with the image's protoc: `protoc -I/p --encode=proto.RaidSimRequest /p/api.proto`,
    with `proto/` mounted at `/p`.
  - A minimal player needs a class options message, `equipment {}` and `rotation { type: TypeAPL }`, or
    it panics.
  - The server binary is built without `with_db`, so requests must carry item data in `player.database`,
    as the UI does.
  - An exported settings JSON keeps the rotation as `TypeAuto` without the APL the page resolves, so it
    sims at the wrong DPS (Fire Mage 0). For page-exact inputs, capture the `computeStats` request the
    page posts to its worker, as `tools/statweights` does.
  - `/optimizeGearAsync` runs one optimization at a time (409 while busy, naming the running id) and
    cancels a run nobody has polled for 2 minutes. `/cancelAsync` cancels by progress id. The CLI
    equivalent: `wowsimcli optimize --infile <OptimizeGearRequest JSON>`. A request without item data,
    like `sim/optimizer/testdata/search/*.json`, fails with "isn't in the database" unless the CLI is
    built with `--tags=with_db` (`go run --tags=with_db ./cmd/wowsimcli optimize …`).

## Shell gotchas

- In Git Bash, prefix docker commands with `MSYS_NO_PATHCONV=1`, or you get "Cwd must be an absolute
  path". Use `$(pwd -W)` for mount paths.
- Bash heredocs fail intermittently, so write scripts to files.
- Run container commands that contain `$` from Git Bash: PowerShell quoting mangles them.
- `> $null` in Git Bash creates a file named `$null`.
- MSYS `grep` miscounts CR, with or without `-U`. Count with `od -c` or Python.
- `sed -i` turns a CRLF file into LF; `core.autocrlf` hides that from `git diff`.
- `tar` reads a `C:/...` path as a remote host: add `--force-local`.
- Python exact-string edits miss on CRLF files.
- Host Python can't see Git Bash's `/tmp`: use Windows paths.
- Under `pipefail`, `tr </dev/urandom | head` exits 141.
- `*.sh` must be LF: the containers' bash fails on CRLF (Git Bash copes). `.gitattributes` enforces it
  in `tools/acore`, `tools/check`, `tools/perf` and `docs/wave-loop`; the check's `scripts` fails a CRLF one.
