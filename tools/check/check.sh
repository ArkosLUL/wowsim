#!/usr/bin/env bash
#
# Runs every check the changed files need, all at once: Go tests, vet, gofmt, the simval replay, tsc
# and eslint as jobs in one streamed toolchain container, script syntax on the host. See README.md.
set -uo pipefail

check_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# shellcheck source=../acore/dock.sh
. "$check_dir/../acore/dock.sh"
set +e

CHECK_SLOTS=${CHECK_SLOTS:-2}
CHECK_WAIT=${CHECK_WAIT:-300}
PYTHON=${PYTHON:-python}

all_checks=(go-test go-vet gofmt simval tsc eslint scripts)
go_pkgs='./sim/... ./tools/... ./cmd/...'
simval_records=sim/core/testdata/simval/simval.jsonl
uitest_hint='uitest: not run; start a dev server with tools/acore/dock.sh dev-up, then run the Playwright suite against it (tools/uitest/README.md)'

fresh= dry= base= logdir= busy=
skipped_paths=0
files=()
gofmt_files=() eslint_files=() script_files=()
hint=
declare -A seen=() want=()

check_usage() {
	cat <<'EOF'
usage: tools/check/check.sh [--fresh] [--dry-run] [--base <ref>] [<path>...]

Runs every check the given files need, at once, and prints one line per check.
Paths are repo-relative or absolute; a directory stands for its files. --base
<ref> adds every file changed since <ref>, committed or not, plus untracked
ones, and is eslint's baseline (default HEAD). --fresh reruns every Go test
(-count=1). --dry-run prints the routing without Docker.

Exit: 0 pass, 1 a check failed, 2 usage, 4 no free slot, 5 only golden suites
moved. Env: CHECK_LOGS, CHECK_SLOTS, CHECK_WAIT, PYTHON, and dock.sh's.
EOF
}

# Prints $1 relative to the checkout, or fails when it's outside. A relative path starts at the
# checkout's root.
rel_path() {
	local p=${1//\\//} part parts out=()
	case $p in
	[A-Za-z]:/*) p=/$(printf '%s' "${p:0:1}" | tr 'A-Z' 'a-z')${p:2} ;;
	/*) ;;
	*) p=$root/$p ;;
	esac
	IFS=/ read -ra parts <<<"$p"
	for part in "${parts[@]}"; do
		case $part in
		'' | .) ;;
		..) if [ ${#out[@]} -gt 0 ]; then unset 'out[-1]'; fi ;;
		*) out+=("$part") ;;
		esac
	done
	p=
	for part in "${out[@]}"; do p+=/$part; done
	local lp=${p,,} lr=${root,,}
	if [ "$lp" = "$lr" ]; then
		return 0
	elif [ "${lp#"$lr"/}" != "$lp" ]; then
		printf '%s' "${p:${#root}+1}"
	else
		return 1
	fi
}

keep() {
	if [ -z "${seen[$1]:-}" ]; then
		seen[$1]=1
		files+=("$1")
	fi
}

add_path() {
	local rel f
	if ! rel=$(rel_path "$1"); then
		echo "skipping $1 (outside $root)" >&2
		skipped_paths=$((skipped_paths + 1))
		return
	fi
	if [ -z "$rel" ] || [ -d "$root/$rel" ]; then
		while IFS= read -r -d '' f; do keep "$f"; done < <(git -C "$root" ls-files -z -co --exclude-standard -- "${rel:-.}")
		return
	fi
	# a deleted file still counts: it changes what builds
	if [ -e "$root/$rel" ] || git -C "$root" cat-file -e "${base:-HEAD}:$rel" 2>/dev/null; then
		keep "$rel"
		return
	fi
	echo "skipping $1 (no such file)" >&2
	skipped_paths=$((skipped_paths + 1))
}

collect() {
	local p f
	for p in "$@"; do add_path "$p"; done
	if [ -n "$base" ]; then
		# --no-renames, or a moved file comes out under its new name only
		while IFS= read -r -d '' f; do keep "$f"; done < <(
			git -C "$root" diff -z --name-only --no-renames "$base" --
			git -C "$root" ls-files -z --others --exclude-standard
		)
	fi
}

# tsconfig.json's exclude list, plus the dot dirs and files its wildcards skip.
in_ts_scope() {
	case /$1 in
	/node_modules/* | /dist/* | /binary_dist/* | /.history/* | /ui/core/index.ts | /ui/core/proto/* | /tools/uitest/* | */.*) return 1 ;;
	esac
}

# First match wins; see the routing table in README.md.
route() {
	local f=$1 exists=
	if [ -f "$root/$f" ]; then exists=1; fi
	case $f in
	tools/uitest/*)
		hint=1
		return
		;;
	*.md) return ;;
	docs/*)
		# tsc compiles docs' JS too (wave-loop.workflow.js), and the wave loop runs docs' scripts
		case $f in
		*.sh | *.py | *.ts | *.tsx | *.js | *.jsx | *.cjs | *.mjs) ;;
		*) return ;;
		esac
		;;
	esac
	case $f in
	sim/* | tools/simval/*) want[simval]=1 ;;
	esac
	case $f in
	*.go)
		want[go-test]=1 want[go-vet]=1
		if [ -n "$exists" ]; then
			want[gofmt]=1
			gofmt_files+=("$f")
		fi
		;;
	go.mod | go.sum) want[go-test]=1 want[go-vet]=1 ;;
	proto/*.proto) want[go-test]=1 want[go-vet]=1 want[tsc]=1 ;;
	*.ts | *.tsx | *.js | *.jsx | *.cjs | *.mjs)
		in_ts_scope "$f" || return
		want[tsc]=1
		case $f in
		ui/*)
			# sim/optimizer's tests read some ui/ .ts files to hold Go's constants to them
			want[go-test]=1
			hint=1
			# npm run lint:js's scope
			case $f in
			*.ts | *.tsx | *.js | *.jsx)
				if [ -n "$exists" ]; then
					want[eslint]=1
					eslint_files+=("$f")
				fi
				;;
			esac
			;;
		vite.config.js) hint=1 ;;
		esac
		;;
	tsconfig.json | package.json | package-lock.json)
		want[tsc]=1
		hint=1
		;;
	*.sh | *.py)
		if [ -n "$exists" ]; then
			want[scripts]=1
			script_files+=("$f")
		fi
		;;
	ui/*.json)
		# golden suites load their APLs and gear sets from ui/, and the UI imports them
		want[go-test]=1 want[tsc]=1 hint=1
		;;
	ui/*) hint=1 ;;
	*) want[go-test]=1 want[go-vet]=1 ;;
	esac
}

planned() {
	case $1 in
	go-test) echo "go test --tags=with_db${fresh:+ -count=1} $go_pkgs" ;;
	go-vet) echo "go vet --tags=with_db $go_pkgs" ;;
	gofmt) echo "${gofmt_files[*]}" ;;
	simval) echo "go run ./tools/simval -records $simval_records" ;;
	tsc) echo "npx tsc --noEmit" ;;
	eslint) echo "${eslint_files[*]} (against ${base:-HEAD})" ;;
	scripts) echo "${script_files[*]}" ;;
	esac
}

print_routing() {
	local c skipped=()
	for c in "${all_checks[@]}"; do
		if [ -n "${want[$c]:-}" ]; then
			printf '%-8s %s\n' "$c" "$(planned "$c")"
		else
			skipped+=("$c")
		fi
	done
	if [ ${#want[@]} -gt 0 ] && [ ${#skipped[@]} -gt 0 ]; then echo "skipped: ${skipped[*]}"; fi
	if [ -n "$hint" ]; then echo "$uitest_hint"; fi
	if [ ${#want[@]} = 0 ]; then echo "nothing to check"; fi
}

# --- inside the container: serialized into the run script with declare -f ---

box_job() {
	local name=$1 t0
	shift
	t0=$(date +%s)
	"$@" >"/out/$name.log" 2>&1
	echo $? >"/out/$name.rc"
	echo $(($(date +%s) - t0)) >"/out/$name.t"
}

box_gofmt() {
	local f diff rc=0
	while IFS= read -r f; do
		[ -n "$f" ] || continue
		if [ ! -f "$f" ]; then
			echo "$f isn't in the container: it gets git's files, not ignored ones, and paths are case-sensitive"
			rc=1
			continue
		fi
		diff=$(tr -d '\r' <"$f" | gofmt -d 2>/tmp/gofmt.err)
		if [ -s /tmp/gofmt.err ]; then
			sed "s|<standard input>|$f|" /tmp/gofmt.err
			rc=1
		elif [ -n "$diff" ]; then
			echo "$f is not gofmt-formatted:"
			echo "$diff"
			rc=1
		fi
	done </out/gofmt.files
	return $rc
}

# Lints the changed files twice, as they are and in a copy of the checkout holding their baselines.
# The verdict comes from eslint_delta.py on the host.
box_eslint() {
	local base=/tmp/eslint-base f files=() based=() new rc=0
	while IFS= read -r f; do
		if [ -n "$f" ]; then files+=("$f"); fi
	done </out/eslint.files
	mkdir -p "$base"
	tar -C /wotlk --exclude=./node_modules -cf - . | tar -C "$base" -xf -
	ln -s /wotlk/node_modules "$base/node_modules"
	for f in "${files[@]}"; do
		rm -f "$base/$f"
		if [ -f "/out/base/$f.txt" ]; then
			cp "/out/base/$f.txt" "$base/$f"
			based+=("$f")
		fi
	done
	# exit 1 only means findings; 2 means eslint couldn't lint
	npx eslint --format json -- "${files[@]}" >/out/eslint-new.json &
	new=$!
	if [ ${#based[@]} -gt 0 ]; then
		(cd "$base" && npx eslint --format json -- "${based[@]}") >/out/eslint-base.json || [ $? = 1 ] || rc=1
	else
		echo '[]' >/out/eslint-base.json
	fi
	wait $new || [ $? = 1 ] || rc=1
	return $rc
}

box_main() {
	local count=$1 c gen=()
	shift
	for c in "$@"; do
		case $c in
		go-test | go-vet | simval) gen+=(sim/core/proto/api.pb.go binary_dist/dist.go) ;;
		tsc | eslint) gen+=(ui/core/proto/api.ts ui/core/index.ts) ;;
		esac
	done
	if [ ${#gen[@]} -gt 0 ] && ! make -s $(printf '%s\n' "${gen[@]}" | sort -u) >/out/gen.log 2>&1; then
		echo 1 >/out/gen.rc
		return 0
	fi
	for c in "$@"; do
		case $c in
		go-test) box_job go-test go test --tags=with_db $count $go_pkgs & ;;
		go-vet) box_job go-vet go vet --tags=with_db $go_pkgs & ;;
		gofmt) box_job gofmt box_gofmt & ;;
		simval) box_job simval go run ./tools/simval -records "$simval_records" & ;;
		tsc) box_job tsc npx tsc --noEmit & ;;
		eslint) box_job eslint box_eslint & ;;
		esac
	done
	wait
}

# --- host ---

box_script() {
	printf 'go_pkgs=%q\nsimval_records=%q\n' "$go_pkgs" "$simval_records"
	declare -f box_job box_gofmt box_eslint box_main
	printf 'box_main %s\n' "$(quote "${fresh:+-count=1}" "$@")"
}

wait_for_slot() {
	local waited=0 running
	while :; do
		running=$(docker ps -q --filter label=wowsim-check | wc -l)
		if [ $((running)) -lt "$CHECK_SLOTS" ]; then return 0; fi
		if [ "$waited" -ge "$CHECK_WAIT" ]; then
			busy=$(docker ps --filter label=wowsim-check --format '{{.Names}}' | tr -d '\r' | paste -sd ' ')
			return 4
		fi
		if [ "$waited" = 0 ]; then
			echo "$((running)) checks already running, waiting up to ${CHECK_WAIT}s for a slot" >&3
		fi
		sleep 2
		waited=$((waited + 2))
	done
}

# stream's last step before docker run: hand the container its file lists and eslint baselines (named
# .txt, since a stray .ts under tmp/ breaks a mounted tsc), then take a slot.
box_prepare() {
	local f
	printf '%s\n' "${gofmt_files[@]}" >"$out/gofmt.files"
	printf '%s\n' "${eslint_files[@]}" >"$out/eslint.files"
	for f in "${eslint_files[@]}"; do
		if git -C "$root" cat-file -e "${base:-HEAD}:$f" 2>/dev/null; then
			mkdir -p "$out/base/$(dirname "$f")" && git -C "$root" show "${base:-HEAD}:$f" >"$out/base/$f.txt" || return
		fi
	done
	wait_for_slot
}

on_signal() {
	docker rm -f "$stream_name" >/dev/null 2>&1
	# fd 4: the trap fires inside stream, whose stderr goes to container.log
	echo "interrupted: removed container $stream_name" >&4
	if [ -z "${CHECK_LOGS:-}" ]; then
		rm -rf "$logdir"
		rmdir "$root/tmp/check" 2>/dev/null
	fi
	exit "$1"
}

host_job() {
	local name=$1 t0=$SECONDS
	shift
	"$@" >"$logdir/$name.log" 2>&1
	echo $? >"$logdir/$name.rc"
	echo $((SECONDS - t0)) >"$logdir/$name.t"
}

check_scripts() {
	local f rc=0 py=()
	for f in "${script_files[@]}"; do
		case $f in
		*.sh)
			# grep needs -U, or MSYS strips the CR before matching
			if grep -qU $'\r' "$root/$f"; then
				echo "$f has CRLF line endings, which Linux bash (the toolchain container's) can't run: convert it to LF"
				rc=1
			elif ! bash -n "$root/$f"; then
				rc=1
			fi
			;;
		*.py) py+=("$f") ;;
		esac
	done
	if [ ${#py[@]} -gt 0 ]; then
		# a pycache prefix, so no __pycache__ lands next to the sources
		(cd "$root" && MSYS_NO_PATHCONV=1 "$PYTHON" -I -X pycache_prefix="tmp/check-pycache-$$" -m py_compile "${py[@]}") || rc=1
		rm -rf "$root/tmp/check-pycache-$$"
	fi
	return $rc
}

run_box() {
	local opts=() c f node= ui=
	for c in "$@"; do
		case $c in
		go-test)
			opts+=(-a)
			# the same checkout root as dock.sh test's, which go test's cache keys on (cmd_test)
			if [ -d "$root/node_modules" ]; then node=1; fi
			;;
		tsc | eslint) node=1 ui=1 ;;
		esac
	done
	if [ -n "$ui" ]; then ensure_node_modules >>"$logdir/container.log" 2>&1; fi
	if [ -n "$node" ]; then opts+=(-n); fi
	stream_name=wowsim-check-$$-$RANDOM
	stream_args=(--label wowsim-check)
	stream_before=box_prepare
	trap 'on_signal 130' INT
	trap 'on_signal 143' TERM
	stream "${opts[@]}" "$(box_script "$@")" >>"$logdir/container.log" 2>&1
	echo $? >"$logdir/container.rc"
	trap - INT TERM
	for f in "${@/%/.log}" "${@/%/.rc}" "${@/%/.t}" gen.log gen.rc eslint-new.json eslint-base.json; do
		if [ -f "$out/$f" ]; then mv -f "$out/$f" "$logdir/"; fi
	done
	if [ -f "$logdir/eslint.rc" ] && [ "$(cat "$logdir/eslint.rc")" = 0 ]; then
		(cd "$root" && MSYS_NO_PATHCONV=1 "$PYTHON" -I -X utf8 tools/check/eslint_delta.py \
			"$(hostpath "$logdir")/eslint-base.json" "$(hostpath "$logdir")/eslint-new.json") >>"$logdir/eslint.log" 2>&1
		echo $? >"$logdir/eslint.rc"
	fi
	: >"$logdir/fresh-suites"
	if [ -f "$logdir/go-test.rc" ]; then
		# a suite only writes its .tmp when it differs from its golden: any other one is stale
		find "$root/sim" -name '*.results.tmp' -exec rm -f {} +
		if [ -f "$out/back.tar" ]; then
			tar --force-local -tf "$out/back.tar" |
				sed -n 's,^\./,,; s,^\(sim/.*\)/\([^/]*\)\.results\.tmp$,\1 \2,p' >"$logdir/fresh-suites"
		fi
	fi
	stream_land
}

# Reads go test's output: prints the failures worth showing (build errors, panics, failing tests, but
# of a golden suite only its RotationGuard and its own errors, since delta covers the rows), then
# "verdict MOVED" when golden rows are all that failed, else "verdict FAIL".
go_test_report() {
	local mod
	mod=$(awk '$1 == "module" { sub(/\r$/, "", $2); print $2; exit }' "$root/go.mod")
	awk -v mod="$mod" -v suites="$logdir/fresh-suites" '
		BEGIN {
			while ((getline l < suites) > 0) golden[l] = 1
			verdict = "MOVED"
		}
		function reset() { nt = 0; cur = ""; delete tests; delete n; delete L; delete S; delete guard; delete other }
		function add(show) { L[cur, ++n[cur]] = $0; S[cur, n[cur]] = show }
		function endpkg(pkg, line,    dir, i, j, t, g, shown) {
			dir = pkg
			if (pkg == mod) dir = "."
			else if (index(pkg, mod "/") == 1) dir = substr(pkg, length(mod) + 2)
			failed = failed " " dir
			nfailed++
			if (line ~ /\[(build|setup) failed\]/ || nt == 0) verdict = "FAIL"
			if (line ~ /\[setup failed\]/) disp[++nd] = line
			shown = 0
			for (i = 1; i <= nt; i++) {
				t = tests[i]
				g = ((dir " " t) in golden)
				if (!g || guard[t] || other[t]) verdict = "FAIL"
				for (j = 1; j <= n[t]; j++) {
					if (g && j == 1 && !guard[t] && !other[t]) continue
					if (g && j > 1 && !S[t, j]) continue
					if (shown < 20) disp[++nd] = L[t, j]
					else if (shown == 20) disp[++nd] = "    ... more in go-test.log"
					shown++
				}
			}
			reset()
		}
		{ sub(/\r$/, "") }
		pcap > 0 && !/^(FAIL|ok  )\t/ { panics[++np] = $0; pcap--; next }
		/^(panic: |fatal error: )/ {
			verdict = "FAIL"
			if (np == 0) { panics[++np] = $0; pcap = 10 }
			next
		}
		/^# / { verdict = "FAIL"; inbuild = 1; if (nb < 30) build[++nb] = $0; next }
		inbuild && (/^\t/ || /\.go:[0-9]+(:[0-9]+)?: /) { if (nb < 30) build[++nb] = $0; next }
		{ inbuild = 0 }
		/^--- FAIL: / { cur = $3; tests[++nt] = cur; add(1); next }
		cur != "" && /^    --- FAIL: / {
			show = ($3 ~ /\/RotationGuard$/)
			if (show) guard[cur] = 1
			add(show)
			next
		}
		cur != "" && /^    [^ ]/ {
			show = !(/is in the golden, but the suite no longer runs it$/ || /: One or more tests failed!/)
			if (show) other[cur] = 1
			add(show)
			next
		}
		cur != "" && /^        / { add(show); next }
		/^FAIL\t/ { endpkg($2, $0); next }
		/^ok  \t/ { reset(); next }
		END {
			if (nfailed == 0) verdict = "FAIL"
			for (i = 1; i <= nb; i++) print build[i]
			for (i = 1; i <= np; i++) print panics[i]
			for (i = 1; i <= nd && i <= 40; i++) print disp[i]
			if (nd > 40) print "... " nd - 40 " more lines in go-test.log"
			if (failed != "") print "failed packages:" failed
			print "verdict " verdict
		}' "$logdir/go-test.log"
}

# The delta of every suite that wrote a .tmp, without the ability lines and with 8 tests a suite:
# Average rows, then the rest, then AllItems rows, which sort first in delta and say the least.
golden_report() {
	local dir name golden
	cmd_delta sim >"$logdir/delta.log" 2>&1
	awk '
		function flush(    i, b, shown, total) {
			shown = total = 0
			for (b = 1; b <= 3; b++) {
				for (i = 1; i <= n[b]; i++) if (shown < 8) { print rows[b, i]; shown++ }
				total += n[b]
				n[b] = 0
			}
			if (total > shown) print "  ... " total - shown " more tests in delta.log"
		}
		/^    / { next }
		/^[^ ]/ { flush(); print; next }
		{ b = /-Average-/ ? 1 : /-AllItems-/ ? 3 : 2; rows[b, ++n[b]] = $0 }
		END { flush() }' "$logdir/delta.log" | head -n 60
	while read -r dir name; do
		golden=$dir/$name.results
		if ! grep -qxF -e "$golden" -e "$golden (no golden yet)" "$logdir/delta.log"; then
			echo "$golden: only stats or stat weights rows moved; diff it against its .tmp"
		fi
	done <"$logdir/fresh-suites"
}

# Sets status and what for check $1.
judge() {
	local c=$1 rc
	status=FAIL what=
	if [[ $c != scripts && -n $busy ]]; then
		status=BUSY
		return
	fi
	if [[ $c != scripts && -f $logdir/gen.rc ]]; then
		what="setup failed"
		return
	fi
	if [ ! -f "$logdir/$c.rc" ]; then
		what="no result"
		return
	fi
	rc=$(cat "$logdir/$c.rc")
	case $c in
	go-test)
		what=$(awk -F'\t' '$1 == "ok  " { ok++; if ($3 ~ /cached/) cached++ } $1 == "FAIL" && NF > 1 { failed++ }
			END { if (failed) printf "%d of %d pkgs failed", failed, ok + failed; else printf "%d pkgs, %d cached", ok, cached }' "$logdir/go-test.log")
		if [ "$rc" != 0 ]; then
			go_test_report >"$logdir/go-test.report"
			if [ "$(tail -n 1 "$logdir/go-test.report")" = "verdict MOVED" ]; then status=MOVED; fi
		fi
		;;
	gofmt) what="${#gofmt_files[@]} files" ;;
	simval) what=$(sed -n 's/^\([0-9]*\) of \([0-9]*\) checks passed$/\2 checks/p' "$logdir/simval.log") ;;
	tsc) if [ "$rc" != 0 ]; then what="$(grep -c 'error TS' "$logdir/tsc.log") errors"; fi ;;
	eslint) what="${#eslint_files[@]} files" ;;
	scripts) what="${#script_files[@]} files" ;;
	esac
	if [ "$rc" = 0 ]; then status=PASS; fi
}

show_failure() {
	local c=$1
	printf '\n===== %s =====\n' "$c"
	if [[ $c != scripts && -f $logdir/gen.rc ]]; then
		echo "generating the protos or binary_dist failed:"
		tail -n 20 "$logdir/gen.log"
		return
	fi
	if [ ! -f "$logdir/$c.rc" ]; then
		echo "the container exited $(cat "$logdir/container.rc" 2>/dev/null) before this check finished:"
		tail -n 20 "$logdir/container.log"
		return
	fi
	case $c in
	go-test)
		grep -v '^verdict ' "$logdir/go-test.report"
		if [ -s "$logdir/fresh-suites" ]; then
			echo "golden suites that differ (dock.sh delta, ability lines left out):"
			golden_report
		fi
		;;
	simval) grep -E '^[^ ]|FAIL' "$logdir/simval.log" | head -n 40 ;;
	tsc) { grep 'error TS' "$logdir/tsc.log" || tail -n 20 "$logdir/tsc.log"; } | head -n 40 ;;
	*) head -n 40 "$logdir/$c.log" ;;
	esac
}

run_checks() {
	local start=$SECONDS c box=() host_pid= rc=0 ran=0 failed=() skipped=() secs status what
	if [ -n "${CHECK_LOGS:-}" ]; then
		logdir=$CHECK_LOGS
	else
		logdir=$root/tmp/check/$(date +%Y%m%d-%H%M%S)-$$
	fi
	mkdir -p "$logdir" && logdir=$(cd "$logdir" && pwd) || return 2
	exec 3>&1 4>&2
	if [ -n "${want[scripts]:-}" ]; then
		host_job scripts check_scripts &
		host_pid=$!
	fi
	for c in go-test go-vet gofmt simval tsc eslint; do
		if [ -n "${want[$c]:-}" ]; then box+=("$c"); fi
	done
	if [ ${#box[@]} -gt 0 ]; then run_box "${box[@]}"; fi
	if [ -n "$host_pid" ]; then wait "$host_pid"; fi

	for c in "${all_checks[@]}"; do
		if [ -z "${want[$c]:-}" ]; then
			skipped+=("$c")
			continue
		fi
		ran=$((ran + 1))
		judge "$c"
		secs=$(cat "$logdir/$c.t" 2>/dev/null)s || secs=-
		printf '%-8s %-6s %-26s %5s\n' "$c" "$status" "$what" "$secs"
		case $status in
		PASS) ;;
		MOVED | BUSY)
			failed+=("$c")
			if [ $rc = 0 ]; then
				if [ $status = MOVED ]; then rc=5; else rc=4; fi
			fi
			;;
		*)
			failed+=("$c")
			rc=1
			;;
		esac
	done
	if [ ${#skipped[@]} -gt 0 ]; then echo "skipped: ${skipped[*]}"; fi
	if [ -n "$hint" ]; then echo "$uitest_hint"; fi
	if [ -n "$busy" ]; then echo "busy: $CHECK_SLOTS checks already running ($busy), waited ${CHECK_WAIT}s"; fi

	for c in "${failed[@]}"; do
		if [[ $c == scripts || -z $busy ]]; then show_failure "$c"; fi
	done

	echo
	if { [ $rc = 0 ] || [ $rc = 4 ]; } && [ -z "${CHECK_LOGS:-}" ]; then
		rm -rf "$logdir"
		rmdir "$root/tmp/check" 2>/dev/null
	fi
	if [ $rc = 0 ]; then
		echo "OK: all $ran checks passed in $((SECONDS - start))s"
	elif [ $rc = 4 ]; then
		echo "BUSY: ${failed[*]} (no free slot in ${CHECK_WAIT}s: rerun the check)"
	elif [ $rc = 5 ]; then
		echo "MOVED: ${failed[*]} (judge each suite's delta against the intended change, then dock.sh promote <dir>; full logs: $logdir)"
	else
		echo "FAILED: ${failed[*]} (${#failed[@]} of $ran checks; full logs: $logdir)"
	fi
	return $rc
}

check_main() {
	local args=()
	while [ $# -gt 0 ]; do
		case $1 in
		--fresh) fresh=1 ;;
		--dry-run) dry=1 ;;
		--base)
			if [ $# -lt 2 ]; then
				check_usage >&2
				return 2
			fi
			base=$2
			shift
			;;
		--base=*) base=${1#--base=} ;;
		-h | --help)
			check_usage
			return 0
			;;
		--)
			shift
			args+=("$@")
			break
			;;
		-*)
			echo "unknown option $1" >&2
			check_usage >&2
			return 2
			;;
		*) args+=("$1") ;;
		esac
		shift
	done
	if [ ${#args[@]} = 0 ] && [ -z "$base" ]; then
		check_usage >&2
		return 2
	fi
	if [ -n "$base" ] && ! git -C "$root" rev-parse --verify --quiet "$base^{commit}" >/dev/null; then
		echo "--base $base: no such commit" >&2
		return 2
	fi
	collect "${args[@]}"
	if [ ${#files[@]} = 0 ] && [ "$skipped_paths" -gt 0 ]; then
		echo "no file to check: every path was skipped" >&2
		return 2
	fi
	local f
	for f in "${files[@]}"; do route "$f"; done
	if [ -n "$dry" ] || [ ${#want[@]} = 0 ]; then
		print_routing
		return 0
	fi
	run_checks
}

# check_test.sh sources this file to test the routing and the go test report
if [ "${BASH_SOURCE[0]}" = "$0" ]; then
	check_main "$@"
	exit $?
fi
