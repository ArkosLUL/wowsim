#!/usr/bin/env bash
#
# Runs the sim's Go/TS toolchain in the Dockerfile's `toolchain` image, since
# neither Go nor node is installed on the host. See `usage` below.
set -euo pipefail

IMAGE=${WOWSIM_IMAGE:-wowsim-toolchain}
DBC_DIR=${DBC_DIR:-A:/WOW/dbc}
AC_DIR=${AC_DIR:-G:/DevStuff/GitHub/azerothcore-wotlk-pb}
GOMOD_VOLUME=${GOMOD_VOLUME:-wowsim-gomod}
GOCACHE_VOLUME=${GOCACHE_VOLUME:-wowsim-gocache}

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)

usage() {
	cat <<'EOF'
usage: tools/acore/dock.sh <command> [args]

  build             (re)build the toolchain image
  proto             regenerate the Go and TypeScript protobuf code
  test [args]       go test --tags=with_db, default ./sim/... ; args go to `go test`,
                    whose -timeout defaults to 40m in every container
  tsc               type-check the UI
  dist              build the UI and the server binary (make dist/wotlk/.dirstamp devserver)
                    with SIM_COMMIT (HEAD), incrementally over the existing dist/; a vite
                    rebuild also deletes the bundle/ files it didn't write
  dev-up            dist, then (re)start the dev server and wait until it answers; honours
                    WOTLK_DEV_NAME (wotlk-dev) and WOTLK_DEV_PORT (3334)
  run <pkg> [args]  go run a tool package, e.g. run ./tools/database/acdiff
  exec <cmd> [args] anything else inside the container
  dps [dir]         print DPS per test from the .results goldens under dir
  delta [dir]       DPS, HPS, TPS and DTPS of the last run against the goldens,
                    per test that moved, each followed by its moved abilities
                    (Average tests); stats and stat weights only show up in a
                    plain diff of the two files
  promote <dir>     copy that dir's .results.tmp over its .results

The checkout is at /wotlk. test, tsc and dist copy it into the container and copy
back the files the run created or changed when it ends (a file it deleted
stays); a suite that matches its golden leaves no .results.tmp. run and exec
mount it. DBCs are at /dbc. The AzerothCore checkout is at /ac: run and exec
mount it, test copies in its sources and configs (*.cpp, *.h, *.hpp, *.conf,
*.conf.dist, *.env under src, modules, configurationOverrides and
env/dist/etc/modules), tsc and dist get none. Override with DBC_DIR and AC_DIR, both
skipped when missing. The host is reachable as host.docker.internal, so tools
can talk to the live MySQL.
EOF
}

# Docker wants host paths, and MSYS rewrites anything that looks like one.
hostpath() {
	case "$(uname -s)" in
	MINGW* | MSYS* | CYGWIN*) (cd "$1" && pwd -W) ;;
	*) (cd "$1" && pwd) ;;
	esac
}

quote() {
	local out=
	local arg
	for arg in "$@"; do
		out+=" $(printf '%q' "$arg")"
	done
	printf '%s' "${out# }"
}

build_image() {
	MSYS_NO_PATHCONV=1 docker build --target toolchain -t "$IMAGE" "$(hostpath "$root")"
}

ensure_image() {
	if ! docker image inspect "$IMAGE" >/dev/null 2>&1; then
		echo "building $IMAGE" >&2
		build_image
	fi
}

# Fills the caller's `args` with what every container gets except the checkout itself.
base_args() {
	args=(
		--rm
		-w /wotlk
		-v "$GOMOD_VOLUME:/go/pkg/mod"
		-v "$GOCACHE_VOLUME:/root/.cache/go-build"
		--add-host=host.docker.internal:host-gateway
		-e NPM_CONFIG_UPDATE_NOTIFIER=false
		# go test's cache keys on -timeout, so every caller gets the same one; commands that don't know
		# the flag skip it
		-e GOFLAGS=-timeout=40m
	)
	if [ -d "$DBC_DIR" ]; then
		args+=(-v "$(hostpath "$DBC_DIR"):/dbc:ro")
	fi
	if [ -n "${AC_DSN:-}" ]; then
		args+=(-e "AC_DSN=$AC_DSN")
	fi
}

dock() {
	ensure_image
	local args
	base_args
	if [ -d "$AC_DIR" ]; then
		args+=(-v "$(hostpath "$AC_DIR"):/ac:ro")
	fi
	MSYS_NO_PATHCONV=1 docker run "${args[@]}" -v "$(hostpath "$root"):/wotlk" "$IMAGE" bash -c "$1"
}

# sim/web embeds the built client, so ./sim/... won't even compile without binary_dist/dist.go.
go_deps='make -s sim/core/proto/api.pb.go binary_dist/dist.go'

# Host side of /out for streamed runs.
out="$root/tmp/dock-$$"

# Set by a script that sources this file: a name for stream's container, extra docker run args, and a
# function stream calls right before docker run. A named container runs as a background job, since a
# foreground docker run holds off the caller's INT or TERM trap until the container exits.
stream_name=
stream_args=()
stream_before=

# Container side of stream; with "ac" as $1, [ac]'s files come in on stdin. A file's mtime comes from
# the host, so anything newer than the stamp was written by the run. Dirs get a fixed mtime: go's test
# cache hashes each opened dir's (the sim package opens all of sim/), and a host dir's moves with every
# ignored file made or deleted in it, like a .results.tmp. node_modules keeps the host's: make reads it.
unpack='set -e
pids=()
if [ -f /out/node.tar ]; then
	tar -x --no-same-owner -b 2048 -f /out/node.tar -C /wotlk &
	pids+=($!)
fi
tar -x --no-same-owner -b 2048 -f /out/in.tar -C /wotlk &
pids+=($!)
# foreground: a background job would read /dev/null, not stdin
if [ "${1:-}" = ac ]; then tar -xz --no-same-owner -f - -C /ac; fi
for pid in "${pids[@]}"; do wait "$pid"; done
# a killed host never runs its EXIT trap, so the big archives go now
rm -f /out/in.tar /out/node.tar
find . -path ./node_modules -prune -o -type d -print0 | xargs -0 touch -d @0
touch /tmp/stamp
rc=0
bash /out/run.sh </dev/null || rc=$?
find . -path ./node_modules -prune -o -type f -newer /tmp/stamp -print0 |
	tar -c --null --no-recursion -T - -f /out/back.tar
exit $rc'

# $out/files, NUL-separated, for stream: what git sees, minus deletions, plus the generated files the
# build needs.
stream_list() {
	(
		cd "$root" || exit
		{
			git ls-files -z -d
			printf '\n\0'
			git ls-files -z -co --exclude-standard
		} | awk 'BEGIN { RS = ORS = "\0" } $0 == "\n" { past = 1; next } !past { gone[$0]; next } !($0 in gone)' &&
			for f in sim/core/proto/*.pb.go ui/core/proto/*.ts ui/core/index.ts ui/*/index.html; do
				if [ -f "$f" ]; then printf '%s\0' "$f"; fi
			done
	) >"$out/files"
}

# The [ac] dirs tests read, as a gzipped tar of their sources and configs.
ac_tar() {
	(
		cd "$AC_DIR" || exit
		find "$@" \( -name .git -o -name build -o -name node_modules -o -name deps \) -prune -o -type f \
			\( -name '*.cpp' -o -name '*.h' -o -name '*.hpp' -o -name '*.conf.dist' -o -name '*.conf' -o -name '*.env' \) \
			-print0 | tar -cf - --null --verbatim-files-from -T - | gzip -1
	)
}

# stream [-n] [-d] [-a] <script>: runs <script> with bash in a container whose /wotlk is a tmpfs copy of
# the checkout, since over the Windows bind mount go takes 46 s just to load the packages. -n adds
# node_modules, -d dist/, -a [ac]'s subset (ac_tar) at /ac. $out is mounted at /out. Returns the
# script's exit code and leaves every file it created or changed under /wotlk, outside node_modules, in
# $out/back.tar for stream_land.
# Called from a `||` list, so bash ignores set -e in here: every step checks its own status.
stream() {
	local node= ac= dist= dir acdirs=()
	while :; do
		case "${1:-}" in
		-n) node=1 ;;
		-d) dist=1 ;;
		-a) ac=1 ;;
		*) break ;;
		esac
		shift
	done
	ensure_image || return
	rm -rf "$out" && mkdir -p "$out" || return
	trap 'rm -rf "$out"' EXIT
	stream_list || return
	printf '%s\n' "$1" >"$out/run.sh" || return
	local args trees=()
	base_args
	if [ -d "$root/binary_dist" ]; then trees+=(binary_dist); fi
	if [ -n "$dist" ] && [ -d "$root/dist" ]; then trees+=(dist); fi
	# through /out, not docker run -i: stdin moves ~18 MB/s, a file there read in 1 MB records ~200.
	# tar's status goes unchecked: a file changing mid-read only warns, a broken archive fails the unpack.
	local node_tar=
	if [ -n "$node" ]; then
		tar --force-local -C "$root" -b 2048 -cf "$out/node.tar" node_modules &
		node_tar=$!
	fi
	tar --force-local -C "$root" -b 2048 -cf "$out/in.tar" --null --verbatim-files-from \
		--no-recursion -T "$out/files" --recursion "${trees[@]}"
	# not a bare wait, which would also reap a sourcing script's own jobs
	if [ -n "$node_tar" ]; then wait "$node_tar"; fi
	if [ -n "$ac" ] && [ -d "$AC_DIR" ]; then
		for dir in src modules configurationOverrides env/dist/etc/modules; do
			if [ -d "$AC_DIR/$dir" ]; then acdirs+=("$dir"); fi
		done
	fi
	local run=(docker run "${args[@]}" "${stream_args[@]}" --tmpfs /wotlk:exec,size=8g -v "$(hostpath "$out"):/out")
	if [ -n "$stream_name" ]; then run+=(--name "$stream_name"); fi
	if [ -n "$stream_before" ]; then "$stream_before" || return; fi
	if [ ${#acdirs[@]} = 0 ]; then
		stream_docker "${run[@]}" "$IMAGE" bash -c "$unpack"
		return
	fi
	# go's test cache runs EvalSymlinks on every file a test opened outside the module: ~43 s for
	# spellmods' 3,900 over the mount. Through stdin (12 MB gzipped), so [ac]'s .env credentials never
	# land in tmp/. A find warning only drops files, so its status is ignored too.
	stream_docker "${run[@]}" -i --tmpfs /ac "$IMAGE" bash -c "$unpack" unpack ac < <(ac_tar "${acdirs[@]}" || true)
}

stream_docker() {
	if [ -z "$stream_name" ]; then
		MSYS_NO_PATHCONV=1 "$@"
		return
	fi
	# without the explicit <&0 a background job reads /dev/null
	MSYS_NO_PATHCONV=1 "$@" <&0 &
	wait $!
}

stream_land() {
	if [ -f "$out/back.tar" ]; then
		tar --force-local -xf "$out/back.tar" -C "$root"
	fi
}

# streamed [-n] <script>: stream, then land what it wrote.
streamed() {
	local rc=0
	stream "$@" || rc=$?
	stream_land
	return "$rc"
}

# A streamed run never writes node_modules back, so install it over the mount.
ensure_node_modules() {
	if [ ! -d "$root/node_modules" ] || [ "$root/package-lock.json" -nt "$root/node_modules" ]; then
		dock 'make node_modules'
	fi
}

# the host's tar drops the exec bit of node_modules' ELF binaries (vite's esbuild gets EACCES), while a
# bind mount shows every file as executable
dist_script='set -e
chmod -R +x node_modules
rc=0
make dist/wotlk/.dirstamp devserver || rc=$?
# vite leaves an outDir outside its root alone, so a rebuild keeps the old hashes next to the new ones.
# Even when devserver failed after it: the rebuild still lands.
if [ dist/wotlk/bundle/.dirstamp -nt /tmp/stamp ]; then
	find dist/wotlk/bundle -type f ! -newer /tmp/stamp -delete
	find dist/wotlk/bundle -type f >/out/bundle.list
fi
exit $rc'

cmd_dist() {
	local rc=0 commit
	ensure_node_modules || return
	commit=${SIM_COMMIT:-$(git -C "$root" rev-parse HEAD)}
	stream -n -d "export SIM_COMMIT=$(quote "$commit")
$dist_script" || rc=$?
	stream_land || return 1
	# only a vite rebuild writes the list; a host bundle/ file missing from it is an old hash
	if [ -f "$out/bundle.list" ]; then
		(cd "$root" && find dist/wotlk/bundle -type f) |
			awk 'FILENAME == ARGV[1] { keep[$0]; next } !($0 in keep)' "$out/bundle.list" - |
			(cd "$root" && xargs -r -d '\n' rm -f --) || return 1
	fi
	return "$rc"
}

# Rebuilds, recreates the dev container on the fresh build and waits for the UI to answer.
cmd_dev_up() {
	local name=${WOTLK_DEV_NAME:-wotlk-dev} port=${WOTLK_DEV_PORT:-3334} rc=0 t0 code
	local -x SIM_COMMIT=${SIM_COMMIT:-$(git -C "$root" rev-parse HEAD)}
	cmd_dist || rc=$?
	if [ "$rc" != 0 ]; then
		# the old server would serve whatever part of the build landed
		echo "dist failed; removing dev server $name" >&2
		(cd "$root" && MSYS_NO_PATHCONV=1 docker compose rm -sf dev) >&2 || true
		return "$rc"
	fi
	(cd "$root" && WOTLK_DEV_PREBUILT=1 MSYS_NO_PATHCONV=1 docker compose up -d --force-recreate dev) || return
	t0=$SECONDS
	while [ $((SECONDS - t0)) -lt 300 ]; do
		if [ "$(docker inspect -f '{{.State.Running}}' "$name" 2>/dev/null)" != true ]; then
			echo "dev server $name exited" >&2
			docker logs --tail 40 "$name" >&2
			return 1
		fi
		code=$(curl -s -m 5 -o /dev/null -w '%{http_code}' "http://localhost:$port/wotlk/" || true)
		if [ "$code" = 200 ]; then
			echo "dev server $name ready on :$port"
			return 0
		fi
		sleep 2
	done
	echo "dev server $name not ready after 300 s" >&2
	docker logs --tail 40 "$name" >&2
	return 1
}

cmd_test() {
	local rc=0 mod dir opts=(-a)
	# sim, tools/simval and spellset list the checkout's root through go/build, so its entries are part
	# of their cache key: streaming node_modules every time keeps them one key with tools/check's UI runs
	if [ -d "$root/node_modules" ]; then opts+=(-n); fi
	stream "${opts[@]}" "set -eo pipefail
$go_deps
go test --tags=with_db $(quote "${@:-./sim/...}") | tee /out/test.log" || rc=$?
	# A suite only writes .results.tmp when it fails, so an old one where this run tested is stale.
	# Packages that didn't build or ran no tests keep theirs.
	if [ -f "$out/test.log" ]; then
		mod=$(awk '$1 == "module" { sub(/\r$/, "", $2); print $2; exit }' "$root/go.mod")
		while IFS= read -r dir; do
			rm -f "$root/$dir"/*.results.tmp
		done < <(awk -F'\t' -v m="$mod" '
			($1 == "ok  " || $1 == "FAIL") && $2 !~ / / && !/\[no tests to run\]/ && ($2 == m || index($2, m "/") == 1) {
				print substr($2, length(m) + 2)
			}' "$out/test.log")
	fi
	stream_land
	return "$rc"
}

# Pulls "<test name><tab><metric><tab><value>" out of a .results prototext file, for each of dps,
# hps, tps and dtps the test has. Prototext leaves out zeros, so a missing metric is 0. An ability
# result's field comes out as "<test name><tab>ab:<field><tab><value><tab><ability key>".
result_metrics() {
	awk '
		{ sub(/\r$/, "") }
		/^dps_results: \{/ { inrec = 1; key = ""; next }
		inrec && /^ key: / { key = $0; sub(/^ key: "/, "", key); sub(/"$/, "", key); next }
		inrec && /^  (dps|hps|tps|dtps): / { if (key != "") print key "\t" substr($1, 1, length($1) - 1) "\t" $2; next }
		inrec && /^\}/ { inrec = 0 }
		/^ability_results: \{/ { inab = 1; key = ""; akey = ""; next }
		inab && /^ key: / { key = $0; sub(/^ key: "/, "", key); sub(/"$/, "", key); next }
		inab && /^   key: / { akey = $0; sub(/^   key: "/, "", akey); sub(/"$/, "", akey); next }
		inab && /^    (casts|hits|crit_pct|amount_per_hit|uptime_s|amount): / { if (key != "") print key "\tab:" substr($1, 1, length($1) - 1) "\t" $2 "\t" akey; next }
		inab && /^\}/ { inab = 0 }
	' "$1"
}

cmd_dps() {
	local dir=${1:-sim}
	local file
	while IFS= read -r file; do
		result_metrics "$file" | awk -F'\t' '$2 == "dps" { print $1 "\t" $3 }'
	done < <(find "$root/$dir" -name '*.results' | sort)
}

# One block per test whose metrics or abilities moved: a line with each moved metric as
# "name old -> new (change)", then one line per moved ability, indented four spaces, largest
# damage or healing change first. Tests only in the run show as new, tests only in the golden
# as gone. A test whose golden has no ability block gets a one-line count instead of a listing.
metric_changes() {
	awk -F'\t' '
		BEGIN {
			nm = split("dps hps tps dtps", metrics, " ")
			naf = split("casts hits crit_pct amount_per_hit amount uptime_s", afields, " ")
		}
		function fabs(x) { return x < 0 ? -x : x }
		# a golden from before the amount field still ranks by hits times amount per hit
		function total(arr, t, a,    v) {
			v = arr[t, a, "amount"]
			if (v != "") return v + 0
			return arr[t, a, "hits"] * arr[t, a, "amount_per_hit"]
		}
		FILENAME == ARGV[1] {
			if ($2 ~ /^ab:/) {
				f = substr($2, 4)
				# a test with all-zero metrics has no dps_results rows, only these
				if (!($1 in oldkey)) { oldkey[$1] = 1; oldorder[++no] = $1 }
				if (!(($1, $4) in oldabseen)) { oldabseen[$1, $4] = 1; oldab[$1, ++oldabn[$1]] = $4 }
				oldv[$1, $4, f] = $3
				next
			}
			if (!($1 in oldkey)) { oldkey[$1] = 1; oldorder[++no] = $1 }
			old[$1, $2] = $3
			next
		}
		{
			if ($2 ~ /^ab:/) {
				f = substr($2, 4)
				if (!($1 in newkey)) { newkey[$1] = 1; neworder[++nn] = $1 }
				if (!(($1, $4) in curabseen)) { curabseen[$1, $4] = 1; curab[$1, ++curabn[$1]] = $4 }
				curv[$1, $4, f] = $3
				next
			}
			if (!($1 in newkey)) { newkey[$1] = 1; neworder[++nn] = $1 }
			cur[$1, $2] = $3
		}
		function abilityLines(k,    n, i, a, j, f, o, v, line, cnt, idx, key, tie, t, otot, ntot, status) {
			if (oldabn[k] == 0) {
				if (curabn[k] > 0) return sprintf("    abilities\tnew (%d entries)\n", curabn[k])
				return ""
			}
			n = 0
			for (i = 1; i <= curabn[k]; i++) allab[++n] = curab[k, i]
			for (i = 1; i <= oldabn[k]; i++) if (!((k, oldab[k, i]) in curabseen)) allab[++n] = oldab[k, i]
			cnt = 0
			for (i = 1; i <= n; i++) {
				a = allab[i]
				otot = total(oldv, k, a); ntot = total(curv, k, a)
				line = ""
				if (!((k, a) in oldabseen)) status = "new"
				else if (!((k, a) in curabseen)) status = "gone"
				else status = ""
				if (status != "") line = status
				else for (j = 1; j <= naf; j++) {
					f = afields[j]
					o = oldv[k, a, f] + 0; v = curv[k, a, f] + 0
					if (o == v) continue
					line = line (line == "" ? "" : "\t") sprintf("%s %.5f -> %.5f", f, o, v)
				}
				if (line == "") continue
				if (otot != ntot || status != "") line = line sprintf("\ttotal %.5f -> %.5f", otot, ntot)
				cnt++
				lines[cnt] = "    " a "\t" line
				keyd[cnt] = fabs(ntot - otot)
				keyu[cnt] = fabs(curv[k, a, "uptime_s"] - oldv[k, a, "uptime_s"])
			}
			for (i = 2; i <= cnt; i++) {
				t = lines[i]; tie = keyd[i]; j = keyu[i]
				for (idx = i - 1; idx >= 1 && (keyd[idx] < tie || (keyd[idx] == tie && keyu[idx] < j)); idx--) {
					lines[idx + 1] = lines[idx]; keyd[idx + 1] = keyd[idx]; keyu[idx + 1] = keyu[idx]
				}
				lines[idx + 1] = t; keyd[idx + 1] = tie; keyu[idx + 1] = j
			}
			out = ""
			for (i = 1; i <= cnt; i++) out = out lines[i] "\n"
			return out
		}
		END {
			for (i = 1; i <= nn; i++) {
				k = neworder[i]
				line = ""
				for (j = 1; j <= nm; j++) {
					m = metrics[j]
					if (!(k in oldkey)) {
						if ((k, m) in cur) line = line sprintf("\t%s %.5f", m, cur[k, m])
						continue
					}
					o = old[k, m] + 0; v = cur[k, m] + 0
					if (o == v) continue
					if (o != 0) line = line sprintf("\t%s %.5f -> %.5f (%+.3f%%)", m, o, v, (v - o) / o * 100)
					else line = line sprintf("\t%s %.5f -> %.5f", m, o, v)
				}
				abil = abilityLines(k)
				if (!(k in oldkey)) {
					if (line != "") printf "  %s\tnew%s\n", k, line
					else if (abil != "") printf "  %s\n", k
				}
				else if (line != "" || abil != "") printf "  %s%s\n", k, line
				printf "%s", abil
			}
			for (i = 1; i <= no; i++) {
				if (!(oldorder[i] in newkey)) print "  " oldorder[i] "\tgone"
			}
		}
	' "$1" "$2"
}

cmd_delta() {
	local dir=${1:-sim}
	local tmp golden changes
	local suites=0 unchanged=0
	while IFS= read -r tmp; do
		golden=${tmp%.tmp}
		suites=$((suites + 1))
		if [ ! -f "$golden" ]; then
			echo "${golden#"$root/"} (no golden yet)"
			metric_changes /dev/null <(result_metrics "$tmp")
			continue
		fi
		changes=$(metric_changes <(result_metrics "$golden") <(result_metrics "$tmp"))
		if [ -n "$changes" ]; then
			printf '%s\n%s\n' "${golden#"$root/"}" "$changes"
		else
			unchanged=$((unchanged + 1))
		fi
	done < <(find "$root/$dir" -name '*.results.tmp' | sort)
	if [ "$suites" = 0 ]; then
		echo "no .results.tmp under $dir: every suite that ran matches its golden"
		return 0
	fi
	echo "$unchanged of $suites suites unchanged"
}

# Deliberately per directory: `make update-tests` wipes every golden in the
# repo, which silently promotes suites the run never touched.
cmd_promote() {
	local dir=${1:?promote needs a directory}
	local tmp golden count=0
	while IFS= read -r tmp; do
		golden=${tmp%.tmp}
		# the container writes LF; keep whatever the checkout uses so git stays quiet.
		# grep needs -U here, or MSYS strips the CR before matching.
		if [ -f "$golden" ] && grep -qU $'\r' "$golden"; then
			sed -e 's/\r$//' -e 's/$/\r/' "$tmp" >"$golden"
		else
			cp "$tmp" "$golden"
		fi
		echo "promoted ${golden#"$root/"}"
		count=$((count + 1))
	done < <(find "$root/$dir" -name '*.results.tmp' | sort)
	echo "$count promoted"
}

main() {
	local cmd=${1:-}
	[ $# -gt 0 ] && shift || true

	case "$cmd" in
	build) build_image ;;
	proto) dock 'make proto' ;;
	test) cmd_test "$@" ;;
	tsc)
		ensure_node_modules
		streamed -n 'set -e; make -s ui/core/proto/api.ts ui/core/index.ts; npx tsc --noEmit'
		;;
	dist) cmd_dist ;;
	dev-up) cmd_dev_up ;;
	run)
		[ $# -gt 0 ] || { usage; exit 1; }
		dock "set -e; $go_deps; go run $(quote "$@")"
		;;
	exec)
		[ $# -gt 0 ] || { usage; exit 1; }
		dock "$(quote "$@")"
		;;
	dps) cmd_dps "$@" ;;
	delta) cmd_delta "$@" ;;
	promote) cmd_promote "$@" ;;
	*)
		usage
		[ -z "$cmd" ] && exit 1 || exit 2
		;;
	esac
}

# tools/check/check.sh sources this file for its helpers
if [ "${BASH_SOURCE[0]}" = "$0" ]; then
	main "$@"
fi
