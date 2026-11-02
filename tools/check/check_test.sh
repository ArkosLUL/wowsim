#!/usr/bin/env bash
#
# Tests check.sh without Docker: the routing through --dry-run, the usage errors, the go test report's
# MOVED/FAIL verdict on made-up logs, and eslint_delta.py on made-up reports.
#   bash tools/check/check_test.sh
set -u

check=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/check.sh
# shellcheck source=check.sh
. "$check"
# check.sh turns it on, and a writer killed by grep -q's early exit would fail the pipe
set +o pipefail

failures=0
fail() {
	echo "FAIL: $*"
	failures=$((failures + 1))
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# The checks a dry run picks for the given paths, space-separated.
routes() {
	bash "$check" --dry-run "$@" 2>/dev/null |
		awk '$1 == "skipped:" || $1 == "uitest:" || $0 == "nothing to check" { exit } { printf "%s%s", sep, $1; sep = " " } END { print "" }'
}

expect() {
	local want=$1 got
	shift
	got=$(routes "$@")
	if [ "$got" != "$want" ]; then fail "routes $*: got '$got', want '$want'"; fi
}

expect_hint() {
	if ! bash "$check" --dry-run "$@" 2>/dev/null | grep -q '^uitest:'; then fail "no uitest hint for $*"; fi
}

expect_no_hint() {
	if bash "$check" --dry-run "$@" 2>/dev/null | grep -q '^uitest:'; then fail "uitest hint for $*"; fi
}

go_checks='go-test go-vet'
expect "$go_checks gofmt simval" sim/rogue/eviscerate.go
expect "$go_checks gofmt" tools/database/atlasloot.go cmd/wowsimcli/cli_main.go
expect "$go_checks" go.mod go.sum
expect "$go_checks tsc" proto/api.proto
expect "$go_checks" assets/database/db.json compose.yaml makefile Dockerfile
expect "$go_checks simval" sim/core/testdata/simval/simval.jsonl sim/rogue/TestCombat.results
expect "go-test tsc eslint" ui/core/sim.ts
expect_hint ui/core/sim.ts
expect "go-test tsc" ui/hunter/apls/bm.apl.json
expect_hint ui/hunter/apls/bm.apl.json
expect "tsc" vite.config.js tsconfig.json package.json package-lock.json
expect_hint package.json
expect "tsc" tools/presetgen/page.js
expect_no_hint tools/presetgen/page.js
expect "tsc" docs/wave-loop/wave-loop.workflow.js
expect_no_hint docs/wave-loop/wave-loop.workflow.js
expect "" tools/uitest/playwright.config.ts tools/uitest/README.md
expect_hint tools/uitest/playwright.config.ts
expect "" README.md docs/guide/testing.md sim/core/testdata/simval/README.md tools/simval/README.md
expect_no_hint README.md
expect "" docs/azerothcore-parity/audit/talents_diff.csv docs/architecture-review/architecture-review-2026-09-23.html
expect "" ui/scss/core/components/detailed_results/_log_runner.scss
expect_hint ui/scss/core/components/detailed_results/_log_runner.scss
expect "scripts" tools/acore/dock.sh tools/check/eslint_delta.py
expect "scripts" docs/wave-loop/setup-wave.sh
expect "$go_checks gofmt simval tsc eslint scripts" sim/rogue/eviscerate.go ui/core/sim.ts tools/acore/dock.sh
expect "$go_checks gofmt simval" sim/rogue
expect "$go_checks gofmt simval" "$root/sim/rogue/eviscerate.go"
expect "$go_checks gofmt simval" "$(hostpath "$root")/sim/rogue/eviscerate.go"
expect "$go_checks gofmt simval" "$(hostpath "$root" | tr / '\\')\\sim\\rogue\\eviscerate.go"
expect "$go_checks gofmt simval" ./sim/rogue/eviscerate.go
expect "$go_checks gofmt simval" tools/../sim/rogue/./eviscerate.go
expect "$go_checks gofmt simval" "../$(basename "$root")/sim//rogue/eviscerate.go"
expect "$go_checks gofmt simval" "$(hostpath "$root")/tools/../sim/rogue/eviscerate.go"
expect "" C:/not/in/this/checkout.go
expect "" "$root-other/sim/rogue/eviscerate.go"
expect "" sim/rogue/no_such_file.go
if [ "$(bash "$check" --dry-run README.md 2>/dev/null)" != "nothing to check" ]; then fail "README.md alone isn't 'nothing to check'"; fi
if ! bash "$check" --dry-run sim/rogue/no_such_file.go 2>&1 >/dev/null | grep -q 'skipping sim/rogue/no_such_file.go (no such file)'; then
	fail "no warning for a missing file"
fi
if ! bash "$check" --dry-run --fresh sim/rogue/eviscerate.go | grep -q '^go-test .*-count=1'; then fail "--fresh doesn't add -count=1"; fi

expect_exit() {
	local want=$1 got
	shift
	bash "$check" "$@" >/dev/null 2>&1
	got=$?
	if [ "$got" != "$want" ]; then fail "check.sh $*: exit $got, want $want"; fi
}
expect_exit 2
expect_exit 2 --dry-run
expect_exit 2 --nope sim/rogue/eviscerate.go
expect_exit 2 --base
expect_exit 2 --base no-such-ref-at-all
expect_exit 0 --dry-run --base HEAD
expect_exit 0 README.md
expect_exit 2 sim/rogue/no_such_file.go
expect_exit 2 --dry-run C:/not/in/this/checkout.go

# go test logs: each case gets the log, the suites that wrote a .tmp, and the verdict it should get.
logdir=$tmp
mod=github.com/wowsims/wotlk
header() { printf -- '--- FAIL: %s (12.00s)\n' "$1"; }
row() { printf '    --- FAIL: %s (0.50s)\n        test_suite.go:571: DPS expected 1.000 but was 2.000!.\n' "$1"; }
once() { printf '    test_suite.go:626: One or more tests failed! If the changes are intentional, read each suite'"'"'s delta\n'; }
gone() { printf '    test_suite.go:618: %s is in the golden, but the suite no longer runs it\n' "$1"; }
guard() { printf '    --- FAIL: %s/RotationGuard (0.10s)\n        test_suite.go:460: %s-X: the rotation names {SpellID: 1}\n' "$1" "$1"; }
pkgfail() { printf 'FAIL\nFAIL\t%s/%s\t13.0s\n' "$mod" "$1"; }
pkgok() { printf 'ok  \t%s/%s\t(cached)\n' "$mod" "$1"; }

verdict() {
	local name=$1 want=$2 got
	got=$(go_test_report | tail -n 1)
	if [ "$got" != "verdict $want" ]; then fail "go test report '$name': got '$got', want 'verdict $want'"; fi
}

echo 'sim/rogue TestCombat' >"$logdir/fresh-suites"
{ header TestCombat; row TestCombat/Settings-Human-p1-Average-Default; gone TestCombat-Settings-Old; once; pkgfail sim/rogue; pkgok sim/core; } >"$logdir/go-test.log"
verdict "moved rows and a dropped row" MOVED
if go_test_report | grep -q 'DPS expected'; then fail "the report shows golden rows that delta covers"; fi

{ header TestCombat; row TestCombat/A; once; guard TestCombat; pkgfail sim/rogue; } >"$logdir/go-test.log"
verdict "RotationGuard in a moved suite" FAIL
if ! go_test_report | grep -q 'RotationGuard'; then fail "the report hides a RotationGuard failure"; fi

{ header TestCombat; row TestCombat/A; once; header TestEviscerateDamage; printf '    eviscerate_test.go:20: want 1, got 2\n'; pkgfail sim/rogue; } >"$logdir/go-test.log"
verdict "a moved suite and a broken test" FAIL
if ! go_test_report | grep -q 'want 1, got 2'; then fail "the report hides a failing test's message"; fi

{ header TestCombat; row TestCombat/A; once; printf '    test_suite.go:222: removing the stale TestCombat.results.tmp: denied\n'; pkgfail sim/rogue; } >"$logdir/go-test.log"
verdict "a suite's own error" FAIL

{ header TestAssassination; row TestAssassination/A; once; pkgfail sim/rogue; } >"$logdir/go-test.log"
verdict "a failed suite that wrote no .tmp" FAIL

{ header TestCombat; row TestCombat/A; once; pkgfail sim/rogue; header TestCombat; row TestCombat/A; once; pkgfail sim/hunter; } >"$logdir/go-test.log"
verdict "a same-named suite without a .tmp in another package" FAIL

{ printf '# %s/sim/rogue\nsim/rogue/eviscerate.go:54:3: undefined: foo\nFAIL\t%s/sim/rogue [build failed]\n' "$mod" "$mod"; pkgok sim/core; } >"$logdir/go-test.log"
verdict "a build error" FAIL
if ! go_test_report | grep -q 'undefined: foo'; then fail "the report hides a build error"; fi

{ header TestCombat; printf 'panic: boom [recovered]\n\tpanic: boom\n\ngoroutine 7 [running]:\n'; pkgfail sim/rogue; } >"$logdir/go-test.log"
verdict "a panic" FAIL
if ! go_test_report | grep -q '^panic: boom'; then fail "the report hides a panic"; fi

{ pkgfail sim/rogue; } >"$logdir/go-test.log"
verdict "a package that failed without a failing test" FAIL

{ printf 'go: errors parsing go.mod\n'; } >"$logdir/go-test.log"
verdict "no package result at all" FAIL

{
	for p in a b c; do
		for i in 1 2 3 4 5 6 7 8; do header "TestThing$i"; printf '    thing_test.go:9: want 1, got 2\n'; done
		pkgfail "sim/$p"
	done
} >"$logdir/go-test.log"
if [ "$(go_test_report | wc -l)" -gt 43 ]; then fail "the report shows more than 40 test lines"; fi
if ! go_test_report | grep -q 'more lines in go-test.log'; then fail "the report doesn't say it left lines out"; fi

# eslint_delta.py: reports in, verdict out.
msg() { printf '{"ruleId":"%s","message":"%s","line":%s,"column":1,"severity":2}' "$1" "$2" "$3"; }
report() {
	local root=$1 file=$2
	shift 2
	local IFS=,
	printf '[{"filePath":"%s%s","messages":[%s]}]' "$root" "$file" "$*"
}
delta() {
	(cd "$root" && MSYS_NO_PATHCONV=1 "$PYTHON" -I -X utf8 tools/check/eslint_delta.py \
		"$(hostpath "$tmp")/base.json" "$(hostpath "$tmp")/new.json")
}
expect_delta() {
	local name=$1 want=$2 got
	delta >"$tmp/delta.out" 2>&1
	got=$?
	if [ "$got" != "$want" ]; then fail "eslint_delta '$name': exit $got, want $want: $(cat "$tmp/delta.out")"; fi
}

report /tmp/eslint-base/ ui/a.ts "$(msg no-var 'Unexpected var.' 3)" >"$tmp/base.json"
report /wotlk/ ui/a.ts "$(msg no-var 'Unexpected var.' 4)" >"$tmp/new.json"
expect_delta "the same findings, moved a line" 0
report /wotlk/ ui/a.ts "$(msg no-var 'Unexpected var.' 4)" "$(msg no-var 'Unexpected var.' 9)" >"$tmp/new.json"
expect_delta "one more no-var" 1
if ! grep -q 'ui/a.ts: no-var 1 -> 2' "$tmp/delta.out"; then fail "eslint_delta doesn't name the grown rule: $(cat "$tmp/delta.out")"; fi
report /wotlk/ ui/a.ts >"$tmp/new.json"
expect_delta "fewer findings" 0
echo '[]' >"$tmp/base.json"
report /wotlk/ ui/b.ts "$(msg semi 'Missing semicolon.' 1)" >"$tmp/new.json"
expect_delta "a new file with a finding" 1

if [ "$failures" = 0 ]; then
	echo "check_test: all passed"
else
	echo "check_test: $failures failed"
	exit 1
fi
