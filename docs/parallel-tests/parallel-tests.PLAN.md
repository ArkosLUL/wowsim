# parallel-tests: run independent slow tests in parallel

**Status:** landed (PT1, PT2, PT3 on master). One-spec check (a code edit in `sim/rogue/eviscerate.go`),
loaded machine: ~195 s before, 122 s after, bound by `sim/optimizer`. Branch `parallel-tests`, worktree
`G:\DevStuff\GitHub\wowsimwotlk-parallel`.

## Notes from PT1–PT3

- `-race` proof: a scratch test calling `RegisterAll`, `botSpell` and `logAction` from 8 goroutines raced
  on the old code (3 reports, then "concurrent map writes") and is clean now.
- PT2 (loaded machine): `./tools/simval` 129 s → 28 s, `-race` ~2 min, same 161 top-level passes.
  `sim`, `sim/optimizer` and `tools/simval` together (what a spec edit reruns besides the spec) take
  ~2 min, bound by `sim/optimizer` (~110 s). The state-swapping tests that must stay serial are listed
  in `tools/simval/README.md`.
- PT3 (loaded machine, package wall): rogue 26 → 13 s, deathknight/dps 27 → 13 s, hunter 16 → 9 s,
  warlock 14 → 9 s, feral 12 → 10 s, mage 11 → 7 s, root `sim` 11 → 8 s, warrior/dps and balance
  ~2 s each. Each package now takes about its slowest suite. Full `-count=1` suite: 128 s.
- PT3 deviated from "test-level only" once: `Raid.GetRaidBuffs` (`sim/core/raid.go`) now copies its
  input like `GetPartyBuffs`. Each class's `AddRaidBuffs` wrote into the shared `core.FullRaidBuffs`,
  so in parallel Destruction's Blood Pact leaked into Affliction's results. Production results don't
  change; the clone costs ~136 ns against ~1 ms to build a sim.
- `sim/priest/healing` stays serial: `calcStatWeight` halves the shared
  `StatWeightsDefaultSimTestOptions.Iterations` in place, so TestHoly's golden depends on TestDisc
  running first. `-race` didn't catch it (the writes fall in different subtests).
- Correction to the Decisions: a subtest's panic never reaches the parent's `recover`, serial or not;
  the shared `testResults` maps are the reason the suite subtests stay serial.

## Context

After fast-checks, `tools/check/check.sh` on a one-file spec edit (e.g. `sim/rogue/eviscerate.go`) takes
~3 min on a loaded machine: Go reruns that spec plus every importer, and a few packages run their tests
one at a time. Measured with `dock.sh test -count=1 -json` (loaded machine, AC server up):

| Package | Wall | CPU | Top tests (share) |
|---|---|---|---|
| `tools/simval` | ~140 s alone | ~1.25 cores | `TestFightReplaysTheBotsOwnFight` 104 s (`fight_test.go:270`, 32 subtests), `TestFightReplays` 57 s (`:882`, one serial loop over the fights), `TestFightCatchesMismatches` 10 s (`:361`); 98% |
| `sim/optimizer` | ~105 s | ~22 of 32 cores | 8 tests in `caps_test.go`, `relic_test.go`, `hunter_ranged_test.go`, `weapon_talents_test.go`; 85% |
| spec packages, e.g. `sim/rogue` | 23 s | | its 3 suites (`TestCombat` 10 s) run serially |
| `sim` (root) | ~15 s | | `TestSimAOESpells`, `TestSimSpellGroups`, `TestServerDataConflicts`; 95% |

Scratch experiments (not committed) showed:
- simval's 3 tests in parallel: 171 s → 18 s, `-race` clean once registration was fixed.
- `sim/rogue`'s suites in parallel: 23 s → 9 s, goldens unchanged, `-race` clean.
- The optimizer's top 8 in parallel: only ~10% (86 → 77 s), because its sims already fill the machine.

So the optimizer becomes the floor. Expected one-spec check: ~190 s → ~105–115 s.

## Decisions

- Test-level `t.Parallel()` only. No change to what the tests check, and goldens must not move.
- `sim/optimizer` is left alone: ~10% isn't worth the shared-state risk (below).
- `RunTestSuite`'s subtests stay serial: they write shared `testSuite.testResults` maps
  (`sim/core/test_suite.go:68-100`), and a parallel subtest's panic bypasses the parent's `recover`.

## Effort setup

- Branch `parallel-tests`, worktree `G:\DevStuff\GitHub\wowsimwotlk-parallel`, plan at
  `docs/parallel-tests/parallel-tests.PLAN.md`. Ask the user before creating the branch or worktree.
- Register in `docs/guide/workstreams.md`, with carve-outs:
  - the parallel and shared-state edits in `tools/simval` (e2e-coverage);
  - `sim/register_all.go` (shared);
  - the top-level suite funcs in the spec packages' `*_test.go` (each spec's effort);
  - the 3 root `sim` tests.
- Phase loop per CLAUDE.md: an implementer, then a fresh reviewer, then commit and fast-forward master.
- Verify each phase with `tools/check/check.sh` on the changed paths, plus `-race` and before/after
  `dock.sh test -count=1 -json` timings of the touched packages.

## PT1: shared-state fixes

- `sim/register_all.go:31-35`: `RegisterAll` sets a plain `registered` bool, then fills
  `agentFactories`, `specSetters` and `configSpecs` (`sim/core/agent.go:142-160`). `newSimWith`
  (`tools/simval/damage.go:437`) calls it from every sim.
  - Make it `sync.Once`. This is also a production race: a second goroutine can see
    `registered=true` while the maps are still filling.
- `tools/simval/fight.go:61`: `fightSimActions` is a package map. `botSpell` writes it
  (`fight_test.go:84`), `keepFightAliases` swaps it (`fight_test.go:245-252`), and `logAction` reads it
  (`fight.go:649`).
  - Guard it with a mutex, and make `keepFightAliases` a no-op. The aliases are keyed by id plus a
    constant, so keeping them across tests is harmless.
- Add `-race` for `./tools/simval` and the spec suites to `docs/guide/testing.md`'s race list.

## PT2: simval in parallel

- `t.Parallel()` on `TestFightReplaysTheBotsOwnFight` and on its subtests.
- Split `TestFightReplays` into one `t.Run` subtest per fight file. Put a mutex on its shared `fought`
  map. Its after-loop checks stay in the parent, after the subtests.
- Run `TestFightCatchesMismatches`' two `run()` calls as parallel subtests.
- Leave the other 157 tests serial: they take ~4 s together.
- `-update` fixture runs (`costauras_test.go`, `talentpaths_test.go`) stay on `-run` selections.
- **Done:** `tools/simval` ≤ ~30 s wall, `-race` clean, the same pass/fail as before.

## PT3: spec suites and the root sim package

- Time every spec package. Add `t.Parallel()` to the top-level suite funcs (`TestCombat`, …) in each one
  with 2+ suites, slowest first. Each suite has its own `NewIndividualTestSuite`, and `Done` writes its
  own `<suite>.results.tmp`.
- Root `sim`: `t.Parallel()` on its 3 big tests. They only read `core` and build local maps. The
  package already uses `t.Parallel` at `item_wearers_test.go:164`.
- **Done:** no golden moves (the check reports PASS, not MOVED), `-race` clean on the touched packages,
  and per-package before/after times recorded here.

## Done when

The before/after table here shows a one-spec check at about the optimizer's time (~105–115 s loaded,
against ~190 s now). The durable facts are promoted:
- the race list and the parallel-safety rules in `testing.md`;
- simval's shared-state rule in `tools/simval/README.md`.
