# Wave loop: BiS optimizer, parity, item DB and raid import in one orchestrated program

## Context

The user wants a Best-in-Slot generator for the server ([bis-optimizer](../bis-optimizer/bis-optimizer.PLAN.md)).
BiS is only as good as the sim's parity with the server, so four efforts run together, in parallel work items
(WIs), from one orchestrator session:
- the remaining parity phases
- item-diff's AzerothCore item-DB mode
- raid-import Phase 3
- BiS

Each wave:
- An implementer agent and then a separate reviewer agent handle every WI, each WI on its own branch and
  worktree.
- The orchestrator merges the WIs into `integration`.
- `integration` fast-forwards `master`.

The procedure is in the [RUNBOOK](wave-loop.RUNBOOK.md).

## Decisions (settled with the user)

**Coordination**
- One loop and one integration branch for all four efforts. Parity is loop-driven.
- The orchestrator stops after every wave with a report and waits for "continue".

**Goldens and load**
- Golden-changing WIs are developed in parallel and promoted one at a time at integration.
- At most 4 WIs per wave, and at most 2 full-suite golden changers. P7 class WIs run only their own
  class's suites.
- BiS WIs change no goldens. BiS presets are new files, because the tests load
  `ui/<spec>/gear_sets/*.gear.json`.

**Specific WIs**
- P4 was committed unreviewed, so wave A reviews it (PAR-P4R).
- Recorded runs: playerbots fight a dummy in an instance, logged by Chronicle. A mismatch with the sim is a
  finding for that class's WI, not a blocker.

## Wave registry

G = changes goldens. FS = runs all 37 suites.

| Wave | WIs | BiS re-baseline |
|---|---|---|
| A | PAR-P4R (review-only; G, FS) · BIS-contract · PAR-P5-1 · AC-1 | |
| B | AC-2 (G, FS, 34 suites) · PAR-P3-1 · BIS-catalog · BIS-eval | |
| C | PAR-P6-2 (G, FS, 14 suites) · PAR-P5-23 · BIS-rules (with catalog changes) · BIS-raidctx | |
| D | PAR-P3-2 (G, FS) · PAR-P3-3 (G, FS) · BIS-search · BIS-ui-tab | ✔ |
| E | PAR-P3-4 (G, FS) · PAR-P3-5 (G, FS) · PAR-P6-1 · RI-3 | ✔ |
| F | PAR-P7-0a (G, FS) · PAR-P7-0b (G, FS) · BIS-tanks-racials · PAR-TOOLS-RR | ✔ |
| F2 | PAR-P7-0c (G, FS) · PAR-PERF · BIS-picker-switch | ✔ |
| G | PAR-P7-DK (G) · PAR-P7-HUN (G) · BIS-batch-ui · PAR-PERF-2 (G) | ✔ |
| H2 | PAR-P7-0d (G, FS) | ✔ |
| H | PAR-P7-ROG · PAR-P7-WAR · PAR-P7-RET (G) · BIS-raid-contrib | ✔ |
| H3 | PAR-P7-0e (G, FS) · PAR-P7-RET-RR · BIS-alt5 | ✔ |
| I | PAR-P7-MAG (G, FS) · PAR-P7-SHA · PAR-P7-DRU · PAR-P7-WLK (G) | ✔ |
| U | UI-RESULTS · UI-GEAR · UI-RAID · UI-SETTINGS | |
| I2 | PERF-TOOLS · PERF-CONC · BIS-seed · UI-FIX | ✔ |
| I3 | PERF-OPT · PERF-HOT · PAR-P7-0f · UI-FIX2 | ✔ |
| I4 | PAR-DECL (G, FS) · RI-4 · BIS-hunter-ranged | ✔ |
| I5 | PAR-DECL-1 (G) · PAR-DECL-2 (G) · PAR-DECL-3 (G) | ✔ |
| I6 | PERF-MISSILE (FS) · PAR-DECL-4 (G, FS) | ✔ |
| J | PAR-P7-PRI (G) · PAR-P7-TANK (G) · BIS-e2e-perf · AC-3 | ✔ |
| J2 | BIS-stage2 · BIS-adopt · PERF-RNG (FS) · BIS-stage2b | ✔ |
| K | PAR-P8 (G, FS) · BIS-tank-boss · BIS-presets | ✔ |
| L | PAR-FU-1 (G) · PAR-FU-2 (G) · UI-FIX3 · BIS-relic · BIS-oh-unique · BIS-caps · BIS-caps-hit · BIS-caps-race | ✔ |
| M | TE-ABILITY (G, FS) · TE-REPLAY (live) | ✔ |
| N | TE-GUARD (G) · TE-DAMAGE (C++, live) · PAR-FU-3 (G, live) · PERF-FU | ✔ |
| O | TE-TALENTS (G) · TE-GOLDCHAR (C++, live) | ✔ |
| P | TE-SWEEP (live) | ✔ |
| Q | PAR-FU-4 (G, FS, live) · PAR-FU-5 (G, FS) · PAR-FU-6 (G) · PAR-FU-7 (G, live) | ✔ |
| R | BIS-outclassed | ✔ |
| S | EC-SWEEP2 (live) · EC-STACK · EC-TIMING (C++, live) | ✔ |
| T | EC-SHEET · EC-SPELLMOD (live) · EC-THREAT (C++, live) · EC-AOE | ✔ |
| T2 | EC-COST-FIX (G, FS) · EC-TIMING-FIX (G, FS) · EC-SHEET-FIX (G) · EC-STACK-FIX (G) | ✔ |
| V | EC-THREAT-FIX (G, FS) · EC-STRIKES (C++, live) · EC-BUFFS (live) · PERF-COST | ✔ |
| W | EC-GEAR (C++, live) · EC-MOBS (live) · EC-STRIKES' live stage (from V) | ✔ |
| X | EC-FIGHT (live) | ✔ |
| X2 | EC-RECHECK (live) · EC-COVER (live) · EC-PROBES (C++, live) | ✔ |
| Y | EC-TICK-FIX (G, FS) · EC-CORE-FIX (G, FS) · EC-PET-FIX (G) · PERF-THREAT | ✔ |
| Z | EC-THREAT-FIX2 (G, FS, live) · EC-MELEE-FIX (G) · EC-NATURE-FIX (G, live) · EC-ARCANE-FIX (G, live) · PERF-Y | ✔ |
| Z2 | EC-THREAT-FIX3 (G, FS, C++, live) · EC-CORE-FIX2 (G, FS) · EC-CLASS-FIX (G, live) · PERF-Z · BIS-ALTS | ✔ |
| Z3 | BIS-OH-PAIR · BIS-QUICK-ALTS · BIS-WEAPON-PAIR · BIS-CURVES | ✔ |
| Z4 | BIS-ALTS-MEASURED | ✔ |
| Z5 | EC-CORE-FIX3 (G, FS, live) · EC-PET-FIX2 (G, live) · EC-CLASS-FIX2 (G, live) · EC-THREAT-FIX4 (G, FS, C++, live) | ✔ |
| Z6 | PAR-FU-8 (G, live) · PAR-FU-9 (FS, live) · PAR-FU-10 (G, FS, live) · RI-5 (live) | ✔ |
| Z7 | EC-CORE-FIX4 (G, FS) · EC-PET-FIX3 (G, live) · EC-CLASS-FIX3 (G, live) · EC-TOOLS | ✔ |
| Z8 | EC-CORE-FIX5 (G, FS) · EC-PET-FIX4 (G, live) · EC-CLASS-FIX4 (G, live) · BIS-TANK-MAGIC | ✔ |
| Z9 | EC-CORE-FIX6 (G, FS, live) · EC-PET-FIX5 (G, live) · EC-CLASS-FIX5 (G, live) · BIS-TANK-PICKS | ✔ |
| Z10 | EC-CORE-FIX7 (G, FS, live) · EC-CLASS-FIX6 (G, C++, live) · EC-TOOLS2 · BIS-TANK-SWAP | ✔ |
| Z11 | EC-CORE-FIX8 (G, FS, live) · EC-PET-FIX6 (G, live) · EC-CLASS-FIX7 (G, live) · EC-TOOLS3 (live) | ✔ |
| Z12 | EC-CORE-FIX9 (G, FS, live) · EC-PET-FIX7 (G, live) · EC-CLASS-FIX8 (G) · BIS-TANK-HEALTH | ✔ |
| Z13 | EC-CORE-FIX10 (G, FS) · EC-PET-FIX8 (G, live) · EC-CLASS-FIX9 (G, live) · EC-TOOLS4 (live) | ✔ |
| Z14 | EC-UPSTREAM (G, FS, live) · EC-CORE-FIX11 (G, FS, live) · EC-PET-FIX9 (G, live) · EC-CLASS-FIX10 (G) | ✔ |
| Z15 | EC-CORE-FIX12 (G) · EC-PET-FIX10 (live) · EC-CLASS-FIX11 (G, live) · EC-TOOLS5 (C++, live) | ✔ |
| Z16 | CAP-TAB · CAP-ROSTER | |
| Z17 | CAP-FLOORS · CAP-SERVER (C++, live) | |
| Z17b | EC-UPSTREAM2 (G, FS, live) | ✔ |
| Z17c | EC-UPSTREAM3 (G, FS, live) | ✔ |
| Z17d | EC-UPSTREAM4 (G, FS, live) | ✔ |
| Z17e | EC-CLASS-FIX13 (G) | ✔ |
| Z17f | EC-UPSTREAM5 (G, FS, live) | ✔ |
| Z18 | EC-CORE-FIX13 (G, FS) · EC-PET-FIX11 (live) · EC-CLASS-FIX12 (live) · EC-TOOLS6 | ✔ |

F2 is an inserted wave, not a fifth item in F: the core swing and cast fixes of PAR-P7-0c have to land
before the class items in G, a class item can't build on a core fix merging in its own wave, and F already
carries the 2 full-suite golden changers a wave is allowed. BIS-picker-switch moved in from G to give it a
second, light item. PAR-PERF sits there because F2 ends the core combat work: after it, G through J pile
eleven class items on top and a profile can no longer say what cost what.

H2 is inserted the same way: PAR-P7-0d's core cast, crit and pet fixes have to land before the caster
wave I, and H is full. The user ran it before H, so H's melee items build on its swing fixes. H3 is the
user's call too (2026-09-22): wave I's Mage item needs PAR-P7-0e's delay helper for Ignite. PAR-P7-RET-RR
rides along, as it only needs the live server. BIS-alt5 joined mid-wave, also the user's call.

In I, PAR-P7-MAG also fixes the delay helper's timing gap (the user's call) and tick-rounds the APL's
`spell.cast_time`, both in core, so it runs all 37 suites and merges first. I2 and I3, the performance pass,
are the user's call too: they come before J, whose BIS-e2e-perf uses their tools. So are I4 and I5
(2026-09-23), the [effect declarations](../azerothcore-parity/effect-declarations.PLAN.md): PAR-DECL is I4's only parity item,
since a class item can't build on a core change merging in its own wave, and both come before J so that
PRI, TANK and K's PAR-P8 build on them. I6 too (2026-09-26): PERF-MISSILE wins back what I5's travel waits
cost before J's BIS-e2e-perf times the optimizer, and PAR-DECL-4 adds the ids I5 found `serverdata` lacking.

U, the Playwright suite and the UI bugs it finds, comes before I2 (the user's call, 2026-09-23). Its items
touch only UI and test paths, so goldens, BiS and throughput can't move, and it skips the re-baseline.
UI-FIX joins I2 (the user's call): four fixes wave U's tests left open. PAR-P7-0f joins I3 (the user's call,
2026-09-24): two core fixes wave I2 found. So do UI-FIX2 in I3, and RI-4 and BIS-hunter-ranged in I4: two UI
bugs, the importer's missing pets, ammo and consumables, and a batch hung on a hunter, all found by the user.
J2 is the user's call too (2026-09-27): wave J's batch took ~8 h, and its stage 2 made most picks worse
([speed audit](../bis-optimizer/bis-optimizer.INVESTIGATION.md#speed-audit-after-wave-j)), so the optimizer
gets fixed before K builds presets with it. In K, PAR-P8 and BIS-tank-boss merge first, and the orchestrator
then regenerates the BiS presets on the merged tree: both change what the optimizer picks.
L is the user's call too (2026-09-28): the wave K leftovers a fix settles, and an Alliance default race on
every spec page. After the merges the orchestrator regenerates at Normal the presets of the classes whose
code moved; prod is rebuilt once L lands, and the full-roster batch isn't rerun. The DK disease-snapshot
timing, Master Poisoner on two targets and the BM capture's idle pet stay open: none is a plain fix.
BIS-relic joined mid-wave (the user's call, 2026-09-29): a batch run swapped a bear's effect idol for one
that does nothing, so the druid builds join the preset rerun. So did BIS-oh-unique, a fifth item past the
cap (the user's call, the same day): a unique one-hander worn in the main hand could never go in the off
hand, so the dual-wield builds' presets rerun after it merges. BIS-caps, a sixth (the user's call, the same
day), makes DPS picks reach their hit and expertise caps and stop at a haste cap, so all 28 builds' presets
regenerate after it. Two fixes followed it: BIS-caps-hit (hit talents on spells) and BIS-caps-race (each racial
finalist's gear meets the caps on its own traits).
M to P are the test-enrichment effort, after L lands (the user's call, 2026-10-01): richer goldens and live e2e.
PAR-FU-3 and PERF-FU join N, the user's call too (the same day): wave L's and M's follow-ups.
Q is the user's call (2026-10-02): the sim/server mismatches waves O and P dropped, and mod-spell-tweaks'
Shadow priest DoT haste. The DPS preset rerun follows Q, only on the user's go-ahead.
R is the user's call (2026-10-02): leave outclassed gear out of the optimizer's pool. The deferred preset rerun
then covers all 28 builds, tanks included, since the cut changes prot paladin and feral tank picks.
S to X are the e2e-coverage effort, after R lands (the user's call, 2026-10-02): live checks of what the sim
never compared with the server. The deferred BiS chain waits until X lands (the user's call, 2026-10-03).
T2 is the user's call too (the same day): it fixes the sim/server mismatches S and T drop or allowlist, after T
so EC-SPELLMOD's and EC-SHEET's finds join S's and each is fixed once. Each item re-measures its mismatches
first: some may be server quirks, not sim bugs.
PERF-COST joins V (the user's call, the same day): T2's cost arithmetic slowed Combat Rogue sims by a quarter.
Y and Z are the user's call (2026-10-05): fix the sim gaps the loop found, EC-FIGHT's 10 ms player tick included,
core in Y and class in Z, plus PERF-THREAT for V's threat cost. X2 goes first (the user's call, the same day): the
fixes then work on records from the current server build, and take whatever X2's new probes find.
PERF-Y joins Z as a fifth item (the user's call, 2026-10-06): wave Y slowed every bench, Elemental 16%.
Z2 is the user's call too (the same day): Z's follow-ups. EC-THREAT-FIX3's C++ needs one rebuild by the user, so the
code stages run first and the live stages after it.
Z3 is the user's call (2026-10-07): the BiS optimizer's backlog, before the deferred BiS chain reruns presets and
dataset. Z5 too (2026-10-07): the sim's parity backlog first; the BiS chain runs once the other items are done.
Z4 is inserted before it (the user's call, the same day): the BiS alternatives aren't the measured best, and a
pass doesn't repeat.
Z6 takes the three items the user planned on master on 2026-10-10 (PAR-FU-8 and PAR-FU-9 for "the next wave",
and RI-5) and PAR-FU-10, mod-spell-tweaks' new mage and warlock tweaks (the user's call, the same day); Z7 takes
Z5's follow-ups, specced at its close-out under the earlier call (the parity backlog first), and Z6's, added to
its specs. Z8 takes Z7's follow-ups, specced at its close-out under the same call, with BIS-TANK-MAGIC in
EC-TOOLS2's place (the user's call, 2026-10-11: the raid pass gears both tanks for avoidance against a melee-only
boss). Z9 takes Z8's follow-ups the same way, with BIS-TANK-PICKS in EC-TOOLS2's place again (the user's call,
2026-10-12: the 21-raider pass waits on the tank picks); EC-TOOLS2 waits for Z10. Z10 takes Z9's
follow-ups with EC-TOOLS2 at last and BIS-TANK-SWAP in EC-PET-FIX6's place, which waits for Z11 (the user's call,
2026-10-13: its one confirmed fix reaches Blood death knights only). Z12 takes Z11's follow-ups with BIS-TANK-HEALTH
in EC-TOOLS4's place, which waits for Z13, and the tank fixes and the hunter shots in EC-CLASS-FIX8 (the user's call,
2026-10-15: Bulwark gems Agility, the tanks take resistance, and the chain's P1 hunters simmed NaN); the deferred BiS
chain waits for Z12.
Z16 is the user's call (2026-10-22): the [Caps & Priority tab](../caps-and-priority/caps-and-priority.PLAN.md), before
Z15's follow-ups, which become Z18. Its items touch only the tab, its packages and tools, so goldens and BiS
can't move, and it skips the re-baseline. Z17 is the user's call too (2026-10-23): reforge suggestions that keep
the caps, and an "Apply on server" button over SOAP, also golden-neutral.
HL1 to HL3 are the user's call (2026-10-23), before Z18: the [healer pages](../healer-sims/healer-sims.PLAN.md),
whose own registry lists their items. HL1 and HL2 move only healer suites and skip the re-baseline; HL3's proc
type check moves DPS suites too, so it runs it. Z17b (the user, 2026-10-24) syncs the sim with the server's
upstream merge of that day, before Z18. HL4 (the user, 2026-10-25), before Z18 too: effective healing and the
healer haste caps. Z17c (the user, 2026-11-02), before Z18 too, syncs the server's upstream merge of that day.

**Where the specs are:**

| WI prefix | Spec |
|---|---|
| `PAR-` | [parity PLAN, "Loop work items"](../azerothcore-parity/azerothcore-parity.PLAN.md) |
| `AC-` | [item-diff PLAN, "Loop work items"](../azerothcore-item-diff/azerothcore-item-diff.PLAN.md) |
| `RI-` | [raid-import PLAN, Phase 3 and RI-4](../azerothcore-raid-import/azerothcore-raid-import.PLAN.md) |
| `BIS-` | [bis-optimizer PLAN, "Work items"](../bis-optimizer/bis-optimizer.PLAN.md) |
| `PERF-` | [sim-performance PLAN, "Work items"](../sim-performance/sim-performance.PLAN.md) |
| `UI-` | [ui-tests PLAN, "Work items"](../ui-tests/ui-tests.PLAN.md) |
| `TE-` | [test-enrichment PLAN, "Work items"](../test-enrichment/test-enrichment.PLAN.md) |
| `EC-` | [e2e-coverage PLAN, "Work items"](../e2e-coverage/e2e-coverage.PLAN.md) |
| `CAP-` | [caps-and-priority PLAN, "Work items"](../caps-and-priority/caps-and-priority.PLAN.md) |
| `HEAL-` | [healer-sims PLAN, "Work items"](../healer-sims/healer-sims.PLAN.md) |

## Current wave

- Wave: Z18 next (Z15's follow-ups), on the user's go.
  Z17f landed (EC-UPSTREAM5, the e2e-coverage PLAN: the server's upstream merges up to `cf27b0149`; the user's call,
  2026-12-25), outside the loop: branch `ec-upstream5` off `7db1af013`, fast-forwarded into `master`, so `integration`
  gets it with the next merge of `master`. Prod rebuilt from it on 2026-12-25; the BiS chain not rerun (the user's call).
  Z17e landed (EC-CLASS-FIX13, the warrior T10 4pc; the user's call, 2026-11-21; base `f6b38c866`, args
  `waveZ17e-build.py`, run `wf_65aeec9a-05b`). No cross-review (one small item, its own review found nothing) and no
  BiS re-baseline (no DPS suite moved beyond the Ymirjar rows). Follow-up: `fury.apl.json` and `fury_sunder.apl.json`
  still test aura 70847, which no longer exists (harmless; dropping it moves `db.json`). Then a prod rebuild and the
  full BiS chain with the rankings (the user's call).
  Z17d landed (EC-UPSTREAM4, the e2e-coverage PLAN: the server's upstream merge `e98ba65bc`; the user's call,
  2026-11-21; base `effeaae5f`, args `waveZ17d-build.py`, run `wf_ac21db16-ba9`; master merged at start, a
  fast-forward to `c98359635`). Cross-review `.wave-loop\z17d-run1\xreview.md` (brief `waveZ17d-xreview-brief.md`);
  item notes `.wave-loop\z17d-run1\ec-upstream4-tmp`. Prod not rebuilt and the BiS chain not rerun (the user's call).
  The Raise Dead guardian lost its owner stats and haste copy upstream (e7bf9cbfc), likely a regression; the sim
  models it and the server stays as is (the user's call).
  Z17c landed (EC-UPSTREAM3, the e2e-coverage PLAN: the server's upstream merge `b116692d3`; base `1162bd159`, args
  `waveZ17c-build.py`, run `wf_e3e21d17-1e0`; master merged at start and before landing, `810ac7807`). Cross-review
  `.wave-loop\z17c-run1\xreview.md` (brief `waveZ17c-xreview-brief.md`); item notes `.wave-loop\z17c-run1\ec-upstream3-tmp`.
  After it, on the user's call: mod-sim-validation derives the new glancing chance (its e2e passes on the rebuilt
  server, records re-recorded) and prod was rebuilt. The BiS chain hasn't been rerun.
  HL4 landed ([healer-sims PLAN](../healer-sims/healer-sims.PLAN.md): HEAL-CAPS, HEAL-EFFECTIVE; base `e37b39df1`,
  args `waveHL4-build.py`, run `wf_126541ca-02f`; master merged mid-wave, `1d365b5df`). Cross-review
  `.wave-loop\hl4-run1\xreview.md` (brief `waveHL4-xreview-brief.md`); item notes `.wave-loop\hl4-run1\heal-*-tmp`.
  No DPS suite moved, so no BiS re-baseline. Prod not rebuilt after it (the user's call).
  Z17b landed (EC-UPSTREAM2, the e2e-coverage PLAN; base `e25e40799`, args `waveZ17b-build.py`, run
  `wf_723d139c-669`). Cross-review `.wave-loop\z17b-run1\xreview.md` (brief `waveZ17b-xreview-brief.md`); item notes
  `.wave-loop\z17b-run1\ec-upstream2-tmp`. Prod not rebuilt after it (the user's call).
  HL3 landed ([healer-sims PLAN](../healer-sims/healer-sims.PLAN.md): HEAL-CORE, HEAL-PAL-2, HEAL-DRU-2;
  base `8f4569950`, args `waveHL3-build.py`, run `wf_cdad3276-19b`). Cross-review `.wave-loop\hl3-run1\xreview.md`
  (brief `waveHL3-xreview-brief.md`); item notes `.wave-loop\hl3-run1\heal-*-tmp`. Prod not rebuilt after it (the
  user's call).
  HL2 landed (HEAL-FIGHT, HEAL-PAL-1, HEAL-DRU-1; base `b7a4e4af7`, args `waveHL2-build.py`, run `wf_cb624648-495`).
  Cross-review `.wave-loop\hl2-run1\xreview.md` (brief `waveHL2-xreview-brief.md`); prod rebuilt after it.
  HL1 landed (HEAL-SHA, HEAL-PRI, HEAL-TEST; base `149c6a726`, args `waveHL1-build.py`, run `wf_d9e3f4f8-cee`, cut
  off by a PC restart; HEAL-SHA resumed as `wf_7a88f74d-116` via `waveHL1-resume-build.py`). Cross-review
  `.wave-loop\hl1-run1\xreview.md` (brief `waveHL1-xreview-brief.md`); HEAL-SHA's notes `.wave-loop\hl1-run1\heal-sha-tmp`.
  Z17 landed (base `65cc430ed`, run `wf_7326f510-421`, cross-review `.wave-loop\z17-run1\xreview.md`, build
  `waveZ17-build.py`); the server runs mod-reforging `e2ef2a6`; `.reforge apply` passed live round trips online
  and offline. The BiS
  chain ran 2026-10-21 (BiS chain, below).
  spec-balance is closed (2026-10-22). Its `Player.playerbot` switch (`docs/guide/playerbot-rules.md`) stays on in
  presetgen, statweights' capture and the rankings, so the BiS chain optimizes under bot rules.
  Live stages stay short: the user finds hours of recordings not worth it (2026-10-16).
  The server runs [ac] `cf27b0149` (Z17f) with mod-sim-validation `18e0552`, upstream merges over `e98ba65bc`, itself over `b116692d3` that Z17d synced; `b116692d3` (Z17c) merged over `ea83cc94b`; `ea83cc94b` (Z17b) merged over `62fb09c68`, the merge of 338 commits over `3d89793c7`.
  Other sessions rebuild its image for mod-playerbots; a rebuild compiles every module's working tree as it stands,
  so a wave's uncommitted module C++ goes live with it.
  EC-UPSTREAM2 recaptured the eight dual-wield fight logs on `ea83cc94b`; EC-UPSTREAM3 `mobs.jsonl`, `pets.jsonl` and
  the ShamanEnhancement log on `b116692d3`; EC-UPSTREAM4 the spelldump, `simval.jsonl`,
  `damage.jsonl`, `strikes.jsonl` and the DeathknightBlood, DeathknightFrost and DeathknightUnholy logs on
  `e98ba65bc`; EC-UPSTREAM5 the spelldump, those three files, `goldchar.jsonl`'s rogues, `buffs.jsonl` and the
  ShamanEnhancement, DeathknightFrost, DeathknightFrostUH and three feral logs on `cf27b0149`. The other committed records and fight logs are older.
  Z15's reports: `.wave-loop\z15-run1\*.json` and `xreview.md`; item notes
  `.wave-loop\{ec-core-fix12,ec-pet-fix10,ec-class-fix11,ec-tools5}-tmp`. Briefs to copy: `waveZ15-build.py`, the
  script `wave-loop-z14-wf_05383cd2-e97.js` (session `workflows\scripts`: an item's stages up to its first quiet live
  stage in parallel, a stage marked `concurrent` running there too; then the rest one item at a time; then reviews;
  a server stage that comes back `waiting-server` stays pending), `waveZ15-xreview-brief.md`,
  `waveZ15-specs-brief.md`, `waveZ15-guides-brief.md`, `waveZ12-picks-brief.md`; `journal-dump.py` splits a run's
  reports; the slow suite: `z15-slow.sh`, its row: the session scratchpad's `slow-row.py`; `lint-range.sh <base>`
  lints a cross-review's committed files.
  Another session's `wotlk-bisdata` container can load most cores, slowing `sim/optimizer` toward the check's
  40-minute test timeout.
  Proto numbers taken: `ServerSettings` 9, `Target` 24, `UnitMetrics` 25, `OptimizerMetrics` 7, `Raid` 10,
  `TargetedActionMetrics` 16, `IndividualSimSettings` 15, `APLValue` 67, `APLAction` 20, `UnitReference.Type` 9,
  `OtherAction` 18.
  Server: mod-spell-tweaks `9bf5c75`; mod-sim-validation C++ and HEAD `13586b3`.
  Prod runs master `cb163252c` (through Z13, plus dps-rankings P0 to P2; 2026-10-18); `wowsims-wotlk:rollback-z6`
  is Z6's `e5a289570`, `rollback-x` X's `25cb9dddc`. A sim page left
  open across a rebuild sends the optimizer's tank boss its old input group, and the run fails: reload it. Auto
  mode refuses the prod docker commands, a DSN on a command line and chained commands: the user's allow rules
  (`.claude/settings.local.json` in [sim]) cover each plain command.
- Open: the e2e-coverage backlog Z15 leaves, sim-performance's Left items, the sims' run time over Z6's (Sim
  throughput; EC-CORE-FIX8 has the dot ticking), the bis-optimizer backlog (Z3's As
  builts: the enchant residual, Mutilate's pair, Combat Rogue P3 Normal; Z4's: the surrogate overpricing a
  one-hander's pairing, stage 2 and the Heroic Presence checks not yet run on the new lists, whether
  Ecoterrorist's rotation casts Mangle (Idol of the Corruptor sims like a dead idol); Z5's re-baseline: the
  search ends on a weaker set after sim changes that leave the presets within 0.1%, Ret P4 Normal 40 rating
  over the expertise cap; Z10's to Z12's: Feral Tank P2's search unsettled; Z12's picks: identical tied loadouts; Z14's re-baseline: Fire P3's search settles 17 to 25 J lower after Combustion's change; Z15's: Prot Pal P3's gains 923 and 515 J less after Reckoning's charges; BIS-GEM-SIM's: Quick's
  noise loses tanks' Stamina twins, Bulwark P1 Quick 3 hit gems, Felesta P1 Quick Agility and hit in the figurine).
  Closed as not sim gaps: the sheet fields the server shows raw (per-school crit, Blood-Gorged, Mace and Holy
  Specialization), which the fixture README explains.
- BiS chain (the user's go, 2026-10-21), on integration fast-forwarded to master `0ddf696d9`, catalog 2026-10-14,
  work dir `.wave-loop\bis-chain-1021`:
  - Presets `5756270a2`: all 30 builds × 5 phases at Normal, from P1; no crit-immunity warnings.
  - Rankings `3b28d98dc` (spec-balance's check flags 97 cells, 112 before); stat weights
    `[int]\tmp\statweights-bis-chain-1021\weights.json` for playerbots' `generate_weights.py`.
  - Dataset `e1d97013` imported (the user's OK): 21 raiders × 5 phases, live parties, Deathsong's phases 3-5
    from his 2H pass; its SQL and merged batch in `[int]\tmp\bis-chain-1021`. `docs/bis-tooltip-addon/`'s PLAN
    still names `5942107f`: its effort updates it.
  - Perf scenarios refreshed `56a295570`, baseline on the 9950X3D `77b061b0c`.
  - Next time: [tools/bischain/README.md](../../tools/bischain/README.md) runs the whole chain; a narrowed run
    takes `--from-work bis-chain-1021`.
- Workflow runIds: Z17c's `wf_e3e21d17-1e0` (base `1162bd159`; the cross-review ran as a plain agent); Z17b's `wf_723d139c-669` (base `e25e40799`; the cross-review ran as a plain agent); Z17's `wf_7326f510-421` (both, base `65cc430ed`, resumed once for the live stage; the cross-review ran as a plain agent); Z16's `wf_b6e64cf4-f8b` (both, base `6e24c717c`; the cross-review ran as a plain agent); Z15's `wf_22003b88-2d4` (all four, base `0127441aa`; the cross-review, the specs and the guides ran as plain agents); Z14's `wf_05383cd2-e97` (all four, base `36e678932`; the cross-review, the specs and the guides ran as plain agents); Z13's `wf_6395e35a-086` (all four, base `d61bbed61`; the cross-review, the specs and the guides ran as plain agents); Z12's `wf_661e4362-520` and `wf_ce509f13-550` (base `9a5d8fb6a`; the cross-review, the picks, the specs and the guides ran as plain agents); Z11's `wf_ccee67e3-394` (all four, base `434442b93`; the spawn spots, the cross-review, the specs and the guides ran as plain agents); Z10's `wf_bd8bf9a8-4de` (all four, base `346249292`; the cross-review, the phase 4 picks, the specs and the guides ran as plain agents); Z9's `wf_68977dde-6ef` (all four, base `b4e8f6d52`) `wf_bade63ce-ecd` (BIS-TANK-PICKS's picks stage) and `wf_af6c63ed-d23` (its review); Z8's `wf_22d8a7f1-a8a` (all four, base `c244f8ee9`) and `wf_6d39358e-cad` (EC-PET-FIX4's live stage and review); Z7's `wf_90c05e5f-5b7` (all four, base `fd12d68cc`); Z6's `wf_9f63df91-dcd` (all four, base `c00231f37`); Z5's `wf_2bd87279-a32` (run 1, base `a1bb8d403`), `wf_caa6cd72-af1` (the rotations, base
  `5692dd49d`), `wf_0d256663-f64` (EC-THREAT-FIX4's live stage) and `wf_4c054cc8-0ce` (the live records, base
  `ef598ad48`); Z4's `wf_e9e036c7-5bd`; Z3's `wf_9aabe6e6-7af` (all four); Z2's `wf_7c79ba74-4ca` (code stages) and `wf_7e9c6966-820` (live stages, BIS-ALTS); Z's `wf_8821da6d-91f` (all five); Y's `wf_e58e8b14-102` (all four), `wf_d290cc37-ee6` and `wf_fe29d895-a35` (EC-TICK-FIX's rest and
  review); X2's `wf_b555c578-f46` (code stages), `wf_a0107f34-c7b` (live stages) and `wf_b00ecbe0-79a` (EC-RECHECK's
  live stages again, after an API error); X's `wf_a31ea7ec-8e3`; W's `wf_aa1b462c-590` (code stages) and
  `wf_894cf391-8a3` (live stages); V's `wf_ea73babf-e53`; T2's `wf_5af2b99d-6d0`; T's `wf_8a59e202-2f8`,
  `wf_59a7bdbf-cbc` and `wf_beaacdaa-bbc` (the live reruns; journals in the session's `subagents/workflows/<runId>`);
  S's `wf_ae61e19e-2c1`; R's `wf_445767f0-4a1` (base `9f1f2f94f`); Q's `wf_47a2be77-20d` and `wf_6f439290-bf9` (PAR-FU-5
  and 6's live stages; base `fdbc3df49`); P's `wf_9c73b1de-ff3` (base `c678de53e`); O's `wf_cd004c46-c80` (base
  `b069c688b`); N's `wf_4b37e171-123` (base `7f4174efb`); M's `wf_8ab862a5-d37` (base `33da5ca34`); L's
  `wf_34052b28-d62`, `wf_1a26dbdb-51c`, `wf_ac1129b6-8d7`, `wf_a59f095c-4b7`, `wf_f5be2bcf-e23`, `wf_42fc0b7c-42a`; args
  `wave<X>*-args.json` in `G:\DevStuff\GitHub\.wave-loop`, transcripts in
  `C:\Users\boss2\.claude\projects\g--DevStuff-GitHub-wowsimwotlk\2b733101-1b9b-4106-be24-1e2f5864000d\subagents\workflows\<runId>`.
- J2's full-roster batch ran 2026-09-28 in 52 min at Quick, output in
  `G:\DevStuff\GitHub\.wave-loop\bis-j2-full`; its times are the INVESTIGATION's batch rows.

## BiS baseline

The `optimizer_slow` suite after each wave ([how to run](../guide/testing.md#go)), as J over the spec's
preset gear. A `J_preset` move the goldens don't explain is worth tracing (wave D caught Glyph of
Reckoning that way), but J isn't DPS: see below.

| Wave | Fury P1 | Combat Rogue P3 | Fire Mage P3 | Ret P4 | Prot Pal P3 | Feral Tank P2 |
|---|---|---|---|---|---|---|
| D | 8607.6, +273 / +244 | 10547.1, +823 / +838 | 5044.3, +14 / +20 | 13140.6, +102 | | |
| E | 8963.3, +267 / +261 | 10546.7, +838 / +839 | 5042.8, +14 / +16 | 13141.4, +140 / +109 | | |
| F | 8961.6, +253 / +276 | 10546.7, +840 / +870 | 5042.7, +15 / +9 | 13141.4, +117 / +143 | -91924.9, +5493 / +5984 | -1336.3, +1421 / +1469 |
| F2 | 8808.8, +258 / +258 | 10546.6, +833 / +865 | 5042.7, +15 / +9 | 13141.4, +117 / +143 | -91924.9, +5493 / +5984 | -1326.7, +1408 / +1460 |
| G | 8808.8, +258 / +258 | 10546.6, +833 / +865 | 5042.7, +15 / +9 | 13141.4, +117 / +143 | -91924.9, +5493 / +5984 | -1326.7, +1408 / +1460 |
| H2 | 8808.8, +258 / +258 | 10546.6, +833 / +865 | 5059.8, +31 / +29 | 13141.4, +117 / +97 | -92086.3, +5511 / +5999 | -1326.7, +1408 / +1460 |
| H | 8744.8, +259 / +326 | 10686.4, +616 / +748 | 5059.8, +31 / +29 | 12929.9, +103 / +184 | -91847.8, +5451 / +5891 | -1326.7, +1408 / +1460 |
| H3 | 8865.0, +282 / +278 | 10686.4, +616 / +942 | 5059.8, +31 / +29 | 12956.4, +231 / +227 | -91848.5, +5451 / +5891 | -1326.7, +1408 / +1460 |
| I | 8842.8, +253 / +304 | 10686.4, +616 / +942 | 5064.5, +43 / +40 | 12956.7, +224 / +256 | -91848.5, +5451 / +5891 | -1324.8, +1405 / +1456 |
| I2 | 8842.8, +253 / +304 | 10686.4, +616 / +942 | 5064.5, +43 / +40 | 12956.7, +224 / +256 | -89694.0, +3349 / +3736 | -668.4, +750 / +799 |
| I3 | 8842.8, +272 / +304 | 10686.4, +608 / +942 | 5064.5, +43 / +40 | 12962.2, +224 / +228 | -89694.0, +3349 / +3736 | -668.4, +750 / +799 |
| I4 | 8842.8, +272 / +304 | 10686.4, +608 / +942 | 5064.5, +43 / +40 | 12962.2, +224 / +228 | -89694.0, +3349 / +3736 | -668.4, +750 / +799 |
| I5 | 8860.8, +284 / +293 | 10728.5, +653 / +813 | 5064.6, +43 / +43 | 12963.5, +224 / +182 | -89267.2, +3186 / +3703 | -668.4, +750 / +799 |
| I6 | 8860.8, +284 / +293 | 10728.5, +653 / +813 | 5064.6, +43 / +43 | 12963.5, +224 / +182 | -89267.2, +3186 / +3703 | -668.4, +750 / +799 |
| J | 8860.8, +282 / +286 | 10728.5, +624 / +926 | 5064.6, +43 / +63 | 12963.5, +229 / +228 | -97067.0, +3376 / +3759 | -1644.5, +727 / +821 |
| J2 | 8725.6, +253 / +297 | 10728.7, +674 / +799 | 5064.5, +40 / +47 | 12964.3, +213 / +231 | -96051.1, +3590 / +3707 | -1642.4, +740 / +804 |
| K | 8725.1, +237 / +284 | 10730.8, +675 / +807 | 5064.5, +40 / +47 | 12963.8, +186 / +212 | -17821.9, +4813 / +4831 | -1056.8, +850 / +894 |
| L | 8725.1, +224 / +284 | 10730.8, +734 / +777 | 5066.6, +41 / +48 | 12963.8, +175 / +232 | -17821.9, +4836 / +4799 | -1056.8, +913 / +900 |
| M | 8725.1, +224 / +284 | 10730.8, +734 / +777 | 5066.6, +41 / +48 | 12963.8, +175 / +232 | -17821.9, +4836 / +4799 | -1056.8, +913 / +900 |
| N | 8725.1, +224 / +284 | 10730.8, +734 / +777 | 5066.6, +41 / +48 | 12963.8, +175 / +232 | -17821.9, +4836 / +4799 | -1056.8, +913 / +900 |
| O | 8725.1, +224 / +284 | 10730.8, +734 / +777 | 5066.6, +41 / +48 | 12963.8, +175 / +232 | -17821.9, +4836 / +4799 | -1056.8, +913 / +900 |
| P | 8725.1, +224 / +284 | 10730.8, +734 / +777 | 5066.6, +41 / +48 | 12963.8, +175 / +232 | -17821.9, +4836 / +4799 | -1056.8, +913 / +900 |
| Q | 8715.9, +195 / +276 | 10730.8, +734 / +777 | 5066.6, +41 / +48 | 12963.8, +175 / +232 | -17856.7, +4842 / +4804 | -1056.8, +913 / +900 |
| R | 8715.9, +236 / +230 | 10730.8, +708 / +903 | 5066.6, +41 / +51 | 12963.8, +148 / +225 | -17856.7, +4795 / +4847 | -1056.8, +917 / +888 |
| S | 8715.9, +236 / +230 | 10730.8, +708 / +903 | 5066.6, +41 / +51 | 12963.8, +148 / +225 | -17856.7, +4795 / +4847 | -1056.8, +917 / +888 |
| T | 8715.9, +236 / +230 | 10730.8, +708 / +903 | 5066.6, +41 / +51 | 12963.8, +148 / +225 | -17856.7, +4795 / +4847 | -1056.8, +917 / +888 |
| T2 | 8690.7, +273 / +273 | 10730.8, +708 / +903 | 5066.6, +41 / +51 | 12963.8, +148 / +225 | -17856.9, +4795 / +4847 | -1056.8, +917 / +888 |
| V | 8690.7, +273 / +273 | 10730.8, +708 / +903 | 5066.6, +41 / +51 | 12963.8, +148 / +225 | -17672.3, +4831 / +4777 | -1211.2, +892 / +891 |
| W | 8690.7, +273 / +273 | 10730.8, +708 / +903 | 5066.6, +41 / +51 | 12963.8, +148 / +225 | -17672.3, +4831 / +4777 | -1211.2, +892 / +891 |
| X | 8690.7, +273 / +273 | 10730.8, +708 / +903 | 5066.6, +41 / +51 | 12963.8, +148 / +225 | -17672.3, +4831 / +4777 | -1211.2, +892 / +891 |
| X2 | 8690.7, +273 / +273 | 10730.8, +708 / +903 | 5066.6, +41 / +51 | 12963.8, +148 / +225 | -17672.3, +4831 / +4777 | -1211.2, +892 / +891 |
| Y | 8646.8, +205 / +221 | 10774.4, +567 / +539 | 5048.0, +80 / +103 | 12979.9, +174 / +258 | -16943.2, +5205 / +5188 | -1181.2, +978 / +982 |
| Z | 8755.4, +203 / +203 | 10772.2, +596 / +647 | 5048.0, +68 / +101 | 12979.9, +174 / +258 | -16924.7, +5282 / +5172 | -1186.3, +710 / +740 |
| Z2 | 8771.0, +221 / +235 | 10760.6, +527 / +658 | 5044.5, +68 / +101 | 12972.8, +161 / +218 | -17045.6, +5214 / +5178 | -1160.0, +704 / +733 |
| Z3 | 8771.0, +216 / +202 | 10760.6, +665 / +573 | 5044.5, +92 / +102 | 12972.8, +248 / +253 | -17045.6, +5318 / +5255 | -1160.0, +735 / +733 |
| Z4 | 8771.0, +216 / +202 | 10760.6, +765 / +725 | 5044.5, +92 / +102 | 12972.8, +248 / +253 | -17045.6, +5318 / +5255 | -1160.0, +735 / +733 |
| Z5 | 8770.8, +195 / +187 | 10763.9, +656 / +683 | 5043.3, +59 / +107 | 12926.7, +162 / +196 | -16806.3, +5292 / +5032 | -1132.9, +732 / +741 |
| Z6 | 8770.8, +195 / +187 | 10763.9, +656 / +683 | 5006.4, +203 / +305 | 12926.7, +162 / +196 | -16806.3, +5292 / +5032 | -1132.9, +732 / +741 |
| Z7 | 8790.3, +215 / +199 | 10770.5, +789 / +690 | 5008.5, +221 / +284 | 12918.7, +188 / +240 | -16814.4, +5205 / +5036 | -1122.7, +729 / +737 |
| Z8 | 8938.8, +173 / +231 | 10778.3, +838 / +854 | 5012.8, +103 / +88 | 12920.8, +243 / +243 | -16810.8, +1851 / +3205 | -223.3, +65 / +46 |
| Z9 | 8737.0, +182 / +194 | 10774.4, +796 / +817 | 5013.8, +92 / +89 | 12923.5, +204 / +217 | -16892.1, +2642 / +3276 | -164.7, +1 / +58 |
| Z10 | 8795.2, +202 / +168 | 10769.7, +759 / +827 | 5013.2, +109 / +98 | 12922.4, +196 / +227 | -16056.1, +3310 / +3290 | -155.4, +112 / -12 |
| Z11 | 8599.5, +173 / +199 | 10770.0, +786 / +821 | 5013.3, +79 / +108 | 12922.4, +200 / +227 | -16056.0, +3284 / +3323 | -155.3, -2 / +16 |
| Z12 | 8599.5, +173 / +199 | 10770.0, +855 / +875 | 5013.3, +93 / +84 | 12922.4, +201 / +227 | 5732.1, +2026 / +2386 | 1846.3, -74 / +108 |
| GEM | 8599.5, +173 / +206 | 10770.0, +855 / +875 | 5013.3, +92 / +84 | 12922.4, +197 / +234 | 5732.1, +2168 / +2498 | 1846.3, -74 / +129 |
| Z13 | 8603.0, +217 / +218 | 10770.0, +855 / +875 | 5012.8, +97 / +98 | 12922.4, +230 / +234 | 5722.6, +2167 / +2485 | 1846.3, -74 / +129 |
| Z14 | 8603.0, +217 / +218 | 10770.0, +855 / +875 | 5012.8, +80 / +74 | 12922.4, +230 / +234 | 5722.6, +2167 / +2485 | 1846.3, -74 / +129 |
| Z15 | 8603.0, +217 / +218 | 10770.0, +855 / +875 | 5012.8, +80 / +74 | 12929.4, +222 / +259 | 5744.3, +1244 / +1970 | 1846.3, -74 / +129 |
| HL3 | 8645.8, +214 / +211 | 10809.7, +865 / +875 | 5009.8, +100 / +85 | 14006.9, +104 / +89 | 5744.3, +2045 / +1970 | 1846.3, +6 / +129 |
| Z17b | 8742.8, +210 / +227 | 10813.7, +650 / +696 | 5009.8, +100 / +85 | 14006.9, +104 / +89 | 5744.3, +2045 / +1970 | 1846.3, +6 / +129 |
| Z17c | 8848.7, +193 / +221 | 10809.1, +652 / +670 | 5007.9, +63 / +75 | 14048.8, +141 / +150 | 5645.7, +2090 / +2132 | 1838.5, -17 / +127 |
| Z17d | 8848.7, +193 / +221 | 10809.1, +652 / +670 | 5007.9, +63 / +75 | 14048.8, +141 / +150 | 5655.0, +1456 / +2437 | 1838.5, -17 / +127 |

Quick / Normal. Ret P4 ran at Quick only in wave D, after the glyph fix; its wave C numbers
(12821.9, +54 / +73) came from a seed that wore the glyph. The two tanks arrive with
BIS-tanks-racials in F; their J is negative because DTPS and TMI carry negative normalizers, so
only the deltas say anything.

**Reading `J_preset`.** J is DPS over an AP normalizer (dDPS/dAP) each run measures from paired ±100 AP
sims. So `J_preset` moves when AP's marginal worth moves, not only when DPS does, and it carries the
normalizer's noise, which the slow line's ± leaves out: about 1.2% for Fury, whose rage feedback
decorrelates the paired sims, against 0.04% for Combat Rogue. F2's Fury drop (-1.7%) was that noise:
the preset's DPS rose on all 7 seeds tried, and at 100k iterations the two builds agree. Feral Tank's
+0.7% is real, from P7-0c's off-hand start on Algalon. Wave E's open gaps, Fury +4.1% and Ret flat
against goldens +0.1% and +8.9%, fit the same reading but weren't traced. Judge the deltas, and a
`J_preset` move against the slow line's `dps_preset`. From I: Fury 8210.4, Combat Rogue 9945.9, Fire
Mage 11280.3, Ret 16140.2, Prot Pal 294.9, Feral Tank 4140.9. Normal's pick is path-dependent: H2 moved
Ret's golden by 0.007% and its Normal gain fell from +143 to +97. In H the DPS presets rose with their
goldens (Fury +9.6%, Combat Rogue +9.1%, Ret +7.0%); Combat Rogue's Quick gain fell from +720 to +574 DPS
while Normal held. Prot Pal's preset lost 11% DPS against TestProtection's -0.6%, not traced (PAR-P7-TANK).
In H3 Ret's preset lost 1.8% with its goldens (-1.4%) and its gains rose to +231 / +227, as its items were
revalued; Combat Rogue's Normal gain rose to +942 from a 4th or 5th runner-up (BIS-alt5). In I the Fire Mage
preset lost 4.0% with TestFire (-3.7%) while its J rose, since the normalizer fell with it; Combat Rogue and
Prot Paladin, whose classes the wave left alone, didn't move at all. In I2 the DPS rows held. BIS-seed scores
the slow line's `J_preset`, gains and `dps_preset` against the preset as equipped, which the pool's trim
had cut into for both tanks: their `J_preset` rose and their gains fell by as much, while their Normal
`J_opt` held within 0.4. Their `dps_preset` now reads Prot Pal 257.1, Feral Tank 4282.9. In I3 PERF-OPT
moved two Quick gains within earlier rows' range: Fury +272, Combat Rogue +608. Ret's `J_preset` and
`dps_preset` (16147.1) rose 0.04% with PAR-P7-0f's +20.61 Spell Power, and its Normal gain fell from +256
to +228, the path dependence H2 showed. In I4 nothing moved: the wave's one golden move, Frost mage, isn't
in the suite. In I5 Prot Pal's `dps_preset` fell 16% (215.6) against TestProtection's -1.1%, likely Holy
Shield's proc (-15%) weighing more against a boss that keeps hitting (not traced). Combat Rogue's fell 0.2%
(9927.0) with its goldens (-0.7%); its Normal gain fell to +813 and Ret's to +182, the path dependence again.
In I6 nothing moved: PERF-MISSILE keeps every golden, and PAR-DECL-4's (hunter, Frost mage) aren't in the suite.
In J PAR-P7-TANK moved both tanks' `J_preset`: Prot Pal's `dps_preset` rose 21% (260.8), back near I4's, as
Holy Shield no longer misses, and Feral Tank's DTPS rose with its goldens (+5.9%, Faerie Fire no longer procs
Savage Defense). Four Normal gains rose, Combat Rogue's to +926, likely BIS-e2e-perf's neighborhood adopting a
clear win on its last round.
In J2 PERF-RNG's per-unit streams gave the optimizer new random numbers: Fury's `J_preset` fell 1.5%
(8725.6), inside its normalizer's noise, and the DPS specs' `dps_preset` moved under 0.1%. Where BIS-adopt
took a better swap, Quick gained (Combat Rogue +674, Prot Pal +3590); Normal fell for Combat Rogue (+799)
and Fire Mage (+47), the path dependence again. Racing cut Normal's sims about 23% and its wall 18–24% on
the DPS specs.
In K both tanks fight BIS-tank-boss's generic boss, at the damage the cross-review corrected: Prot Pal's
`dps_preset` rose from 269.3 on Anub'arak's scripted fight to 4489.9, Feral Tank's fell 2.3% (4183.3). The DPS
rows moved with their goldens (Fury +0.22%, Combat Rogue +0.48%, Fire Mage and Ret flat); Ret's gains fell to
+186 / +212, the path dependence again.
In L the DPS picks meet their hit and expertise floors and haste ceilings (BIS-caps). Fire Mage's
`dps_preset` rose 0.16% (11290.9) with PAR-FU-1's Fire goldens; the gains moved within earlier rows' range, the
tanks' with BIS-relic pricing every libram and idol. Idle, Ret's Normal run took 40% longer than K's (64.9 s),
the rest within 8% or faster.
In M nothing moved: TE-ABILITY and TE-REPLAY change tests only. Nor in N: PERF-FU keeps every result bit-identical,
and the suite's Search stage already took 2 s or less. Nor in O: tests, tools and the UI's talent trees only. Nor in P: tests and tools only.
In Q Fury's `J_preset` fell 0.1% (Execute without Two-Handed Weapon Specialization) and Prot Pal's 0.2%
(block value takes the server's 10 off); the gains moved within earlier rows' range.
In R BIS-outclassed cut each case's pool by 31–54%: no `J_preset` moved, and the gains moved both ways, a
one-time shift from response curves measured over the smaller pools (Fury's Normal gain fell below its Quick;
Combat Rogue's Normal rose 126).
In T2 Fury's `J_preset` fell 0.3% (8690.7) while its `dps_preset` rose 0.006%: the normalizer. Every other row
matches T's; the cost and timing fixes reach no slow case's DPS. It ran idle, so walls fell 10–30%, but Combat
Rogue's only 2% (see Sim throughput).
In V EC-THREAT-FIX moved the tanks: Prot Pal's `J_preset` rose 1.0% (TPS +2.7%), Feral Tank's fell 14.6% (Dire Bear
Form and unmodified Maul and Lacerate cut its TPS 5.6%); the DPS rows match T2's. It ran beside the user's game: walls
rose 40–46% over T2's idle run, Combat Rogue's only 21–22% (PERF-COST).
In Y the DPS presets rose with their goldens (`dps_preset` Fury +2.0%, Combat Rogue +4.2%, Fire Mage +6.0%,
Ret +1.7%); Fury's `J_preset` fell 0.5% and Fire Mage's 0.4%, the normalizer. Combat Rogue's gains fell to
+567 / +539 and the tanks' rose. Normal's walls rose 20–36% over X2's, both beside the live server: the
sim's own cost (see Sim throughput).
In Z the presets moved with their goldens: `dps_preset` Combat Rogue -1.9% (Prey on the Weak), Fury -0.2%,
Feral Tank +1.3% (its enchants load, so its gains fell to +710 / +740); Fury's `J_preset` rose 1.3%, the
normalizer. Normal's walls fell 7–22% under Y's, both beside the live server (PERF-Y).
In Z2 every `dps_preset` fell 0.02–0.07% (damage truncation); Prot Pal's `J_preset` fell 0.7% (energize threat, its
TPS −0.55%), Feral Tank's rose 2.2% and Fury's 0.2%, the normalizer. Feral Tank Normal adopts trinket 45609
(BIS-ALTS). Normal's walls rose 11–22% over Z's, both beside the live server with no player online; Z2's idle
bench shows no sim slowdown (see Sim throughput), which leaves BIS-ALTS ranking every priced item, or the load.
In Z3 the presets held; every J move is BIS-CURVES' (the merge adds none). Quick gains +24 to +138 in five cases
(Fury −5); Normal: Fury −33.5, Combat Rogue −85, Ret +35, Prot Pal +77, the rest flat. Quick sims −5% to +13%
(BIS-QUICK-ALTS' pricing, BIS-WEAPON-PAIR's probes on the rogue), Normal's +2–6%, Fury's +20% (verification racing
two close picks). Walls ran beside the live server.
In Z4 only Combat Rogue moved: weapon moves that drop the meta's gem now reach the search's forced runners-up,
and it adopts main hand 46969 at Quick, off hand 47001 and a ring at Normal. Sims rose 1.5–1.7× at Quick and
1.3–1.6× at Normal (the alternatives stage, 15 simmed per slot). One item, so no cross-review: its own review
covered the wave's whole diff.
In Z5 the presets' DPS held within 0.1%; J_preset moves with the reference weight (Ret's AP is worth 0.3% more,
the tanks' threat weights moved). The gains fell in ten of twelve cases: in DPS by 15–19 (Fury), 40–103 (Combat
Rogue), 71–109 (Ret) and 78 (Fire Mage Quick); Fire Mage Normal rose 11 and Feral Tank Normal 22. Ten cases end
on other items, in one to ten slots, and Ret P4 Normal's pick sits 40 rating over the expertise cap (170
against 130; 131 in Z4). That's the search's path, which Z4 measured at 0.5–0.7% between seeds, not the sim
pricing a set lower: Fury's goldens didn't move, and its curves' slopes agree to four digits. Walls ran beside
a Chronicle replay on six cores (up to +82%).
In Z6 only Fire Mage moved; the other five repeat Z5's to the digit, sims included. Its `dps_preset` rose 7.7%
(Pyroblast's hasted, critting DoT) and spell power's worth 8.4%, so `J_preset` fell 0.7%. The gains rose from
+141 / +254 DPS to +522 / +785 (the preset predates the tweak; not traced to a stat). Normal's walls ran beside
the live server with no player online, 22–42% under Z5's.
In Z7 every `J_preset` moved by under 0.25% but Feral Tank's +0.9% (the explosives' smaller hits on the tank).
Fire Mage Quick fails the suite: its pick wears a trinket the measured alternative 40255 beats by 37.1 ± 3.5,
past the 4 se guard; Normal passes. Combat Rogue Quick again beats Normal, now by 99.
In Z8 all twelve pass. The tank columns start a new series: BIS-TANK-MAGIC changed their fight (Anub'arak and
Algalon with abilities, healing pinned to the worn gear) and their score (thirds with chance of death, Armor
offset 2000), and the unpaired death term widens the gain's se to 130 to 200 for the paladin. Fury's `J_preset`
rose 1.7% on a 2.3% lower AP normalizer (its DPS fell 0.6%). Fire Mage's preset lost 3.2% DPS to Ignite's race and
the gains fell from +565 / +725 DPS to +255 / +217, not traced to a stat; its Quick pick passes the guard again.
Combat Rogue Normal is ahead of Quick now, by 16.
In Z9 all twelve pass. Fury's `J_preset` fell 2.3% on a 2.2% higher AP normalizer (its DPS fell 0.1%): it
undoes Z8's rise, both the normalizer's noise. Fire Mage's preset lost 0.9% DPS with TestFire (−0.6%)
and spell power's worth fell with it, so its J held. Ret's gains fell from +243 / +243 to +204 / +217 on a preset
0.3% lower. Feral Tank's fight gained Quantum Strike (BIS-TANK-PICKS): Armor is worth a quarter more against DTPS
(−1.627 a point for −1.297), `J_preset` moved with it, and Quick no longer beats the preset (+0.8 ± 6.5; Normal
+58). Prot Paladin's Quick gain rose from +1851 to +2642 (se 112 for 200, not traced); Normal's held.

In Z10 (`5098e3521`, logs `.wave-loop/logs/z10-rebaseline`) all twelve pass. Fury's `J_preset` rose 0.7% on a 0.7%
lower AP normalizer with its DPS flat, the normalizer's noise again; its Normal now ends 33 under its Quick (se
2.8). Combat Rogue's and Fire Mage's presets lost 0.3% DPS to the long tick and their J held. Prot Paladin's
`J_preset` rose 5% and its gains' se fell from 112 and 127 to 14: the death term's coefficient is capped at the
worn Armor and Penetrating Cold can miss (BIS-TANK-SWAP); Quick and Normal agree now. Feral Tank's Normal
ends 124 under its Quick (−12 ± 6.3 against a preset 54 hit under the floor, so the test passes): the search
isn't settled on this case (Z8 +65 / +46, Z9 +1 / +58).

In Z11 (`64dd56964`, logs `.wave-loop/logs/z11-rebaseline`, a host loaded by another session) all twelve pass.
Fury's `J_preset` fell 2.2% with its DPS flat (8292.7 for 8291.4): the AP normalizer's noise. Every other preset
holds. Feral Tank swapped ends: Quick -1.6 ± 6.5, Normal +15.6, the search still unsettled on this case.

In Z12 (`dc36c48f2`, logs `.wave-loop/logs/z12-rebaseline`) all twelve pass. The tanks' J is on a new scale (the
health margin, BIS-TANK-HEALTH), so their rows don't compare with Z11's. The gem-swap check lifts Combat Rogue's
gains by 54 to 69; Fire Mage's Normal ends 10 under its Quick, with 30% more sims. Feral Tank's Quick ends
-74 ± 5.8 under its preset (Normal +108): still unsettled.

In GEM (`86968b184`, logs `.wave-loop/logs/gem-rebaseline`) all twelve pass, with 4 to 10% more sims. The gem
check's sim prices lift Prot Paladin by 142 / 112 and Feral Tank's Normal by 21; the rest move within 2 se.

In Z13 (`90ca43251`, logs `.wave-loop/logs/z13-rebaseline`) all thirteen pass. Fury's search gains 44 / 12, Ret
Quick's 33 and Fire Normal's 15 (with 19% fewer sims); Combat Rogue and Feral Tank are unchanged.
In HL3 (`ca49ca1a2`, logs `.wave-loop/logs/hl3-rebaseline`) all twelve pass. Ret's `J_preset` rose 8.3%
(`dps_preset` 16369.2 to 16905.4, normalizer 1.266 to 1.207) and Combat Rogue's 0.4% from spec-balance's buffs
(`ca5062282`), which landed after Z15's run; Fire Mage's fell 0.06% (Flare of the Heavens off landings), Fury's
rose 0.5% (its noise). The gains moved within earlier rows' range.
In Z17b (`1269d7464`, logs `.wave-loop/logs/z17b-rebaseline`) all twelve pass. Fury's `dps_preset` fell 1.4% (8293.2
to 8179.0) with TestFury, and its J rose 1.1% on a 2.5% lower normalizer. Combat Rogue's rose 6.0% (10920.4 to
11573.1; TestCombat +3.3%) and its J held on a 5.9% higher normalizer; its gains fell from +865 / +875 to +650 / +696
(not traced). The other four repeat HL3's.
In Z17c (`f9a2a4105`, logs `.wave-loop/logs/z17c-rebaseline`) all twelve pass. Every `dps_preset` fell with its
goldens' crit loss: Fury 7879.3 (-3.7%), Combat Rogue 11282.8 (-2.5%), Fire Mage 12010.7 (-1.8%), Ret 16471.3 (-2.6%),
Prot Pal 4403.5 (-2.4%), Feral Tank 4236.2 (-2.6%). The normalizers fell with them (Fury -4.8%, Ret -2.9%), so Fury's J
rose 1.2% and Ret's 0.3%, the others' fell up to 1.7% (Prot Pal). Feral Tank's Quick pick scores under the preset (-17;
Normal +127; Z12's Quick was -74).
In Z17d (`163ec2338`, logs `.wave-loop/logs/z17d-rebaseline`) eleven of twelve pass; five specs repeat Z17c's numbers.
Prot Pal's `dps_preset` rose 0.05% (4405.5; Retribution Aura no longer misses) and its J 0.16%. Its Quick fails the
4 se guard: Trinket 2's alternative 47949 scores +296.1 ± 65.3 over the pick, and the gain fell to +1456 while
Normal's rose to +2437 and passes.

## Sim throughput

`BenchmarkSimulate` after each wave ([how to run](../guide/testing.md#go)), ms per op, median of three runs
on an idle machine. No golden measures time, so parity work that costs the hot paths shows up only here.

From G the benches run their suites' default players with rotations, at 1 and 100 iterations:

| Wave | Combat Rogue | Ret Paladin | Hunter | Elemental | Raid |
|---|---|---|---|---|---|
| G | 1.538 / 130.8 | 0.491 / 33.6 | 0.610 / 41.7 | 0.327 / 15.1 | 4.604 / 311.4 |
| H2 | 1.561 / 129.4 | 0.515 / 35.0 | 0.613 / 43.2 | 0.343 / 16.1 | 4.755 / 313.9 |
| H | 1.451 / 130.8 | 0.477 / 32.4 | 0.585 / 40.8 | 0.327 / 15.1 | 4.568 / 300.2 |
| H3 | 1.490 / 132.8 | 0.493 / 33.6 | 0.602 / 42.9 | 0.332 / 15.4 | 4.586 / 304.2 |
| I | 1.588 / 134.8 | 0.573 / 34.0 | 0.784 / 46.1 | 0.495 / 16.8 | 6.026 / 302.5 |
| I2 | 1.685 / 128.3 | 0.639 / 33.2 | 0.774 / 43.1 | 0.444 / 15.6 | 5.382 / 294.8 |
| I3 | 1.101 / 74.8 | 0.553 / 27.9 | 0.757 / 41.4 | 0.386 / 12.2 | 5.355 / 250.0 |
| I4 | 1.088 / 75.2 | 0.510 / 27.8 | 0.743 / 40.3 | 0.414 / 12.5 | 5.029 / 250.6 |
| I5 | 1.059 / 78.6 | 0.508 / 28.5 | 0.727 / 45.7 | 0.488 / 18.7 | 5.463 / 263.4 |
| I6 | 1.104 / 76.5 | 0.530 / 28.6 | 0.823 / 44.1 | 0.503 / 17.0 | 5.296 / 263.6 |
| J | 1.087 / 77.1 | 0.527 / 28.7 | 0.755 / 43.2 | 0.480 / 17.2 | 5.213 / 262.6 |
| J2 | 1.043 / 77.5 | 0.561 / 28.7 | 0.759 / 44.3 | 0.493 / 16.9 | 5.300 / 272.8 |
| K | 1.146 / 78.7 | 0.527 / 29.7 | 0.729 / 47.1 | 0.542 / 16.9 | 5.328 / 275.6 |
| L | 1.069 / 77.6 | 0.559 / 29.7 | 0.782 / 45.5 | 0.555 / 16.9 | 5.460 / 268.1 |
| M | 1.082 / 78.9 | 0.528 / 29.4 | 0.808 / 45.9 | 0.511 / 17.4 | 5.348 / 267.7 |
| N | 1.095 / 77.1 | 0.581 / 29.5 | 0.865 / 46.5 | 0.486 / 18.4 | 5.479 / 288.3 |
| O | 1.090 / 79.8 | 0.652 / 30.0 | 0.808 / 46.7 | 0.537 / 18.9 | 5.500 / 297.6 |
| Q | 1.059 / 81.2 | 0.589 / 29.5 | 0.830 / 47.8 | 0.533 / 18.4 | 5.669 / 275.1 |
| T2 | 1.394 / 101.4 | 0.573 / 29.5 | 0.808 / 45.9 | 0.531 / 17.2 | 5.445 / 276.7 |
| V | 1.196 / 89.0 | 0.589 / 31.9 | 0.847 / 48.2 | 0.457 / 18.2 | 5.489 / 285.3 |
| Y | 1.367 / 96.2 | 0.616 / 34.5 | 0.926 / 54.5 | 0.502 / 21.2 | 5.636 / 295.5 |
| Z | 1.293 / 96.2 | 0.614 / 37.2 | 0.866 / 50.8 | 0.622 / 20.9 | 7.648 / 300.3 |
| Z2 | 1.311 / 98.2 | 0.629 / 34.0 | 0.892 / 50.0 | 0.473 / 19.7 | 5.640 / 297.3 |
| Z5 | 1.510 / 100.2 | 0.603 / 39.8 | 1.006 / 56.5 | 0.552 / 22.5 | 7.135 / 311.3 |
| Z6 | 1.273 / 95.9 | 0.660 / 35.7 | 0.849 / 51.3 | 0.531 / 22.9 | 5.592 / 301.3 |
| Z9 | 1.585 / 105.8 | 0.836 / 44.4 | 1.062 / 59.7 | 0.687 / 26.3 | 6.342 / 357.9 |

Z7 and Z8 have no row: the run needs the AC containers stopped, the user's call each time.

H2 ran with the live worldserver using half a core, which moved whole runs by up to 2×
and cost a few percent here (Ret, which H2 barely touched, +4%). An interleaved A/B against the base
puts H2's own cost at 5-7% for Hunter and Elemental at 100 iterations, the raid flat. H ran with the
worldserver at a sixth of a core, and every case came in at or under G's. H3, same load, came in 0.4-5% over
H: Combat Rogue, whose hot path H3 barely touched, +1.5-2.7%, so most of it is noise; Hunter at 100
iterations +5%, likely the pending action each Piercing Shots proc now queues.

I's row sits 20-30% over H3's at one iteration, but the base re-measured beside it that day did too (Ret
0.584, Hunter 0.865, Elemental 0.428, raid 5.915), so the machine moved, not the sim. Its interleaved A/B
puts the wave's own cost at Elemental +15.7% at one iteration and +6.6% at 100, from the spells the id
splits add at setup; every other case lands within ±5%, some negative. Read the A/B, not the row.

I2's row ran idle, the worldserver stopped: at 100 iterations every case sits 2-7% under I's, at one
iteration between 11% under (the raid) and 12% over (Ret). An interleaved A/B against master, the wave's
base, taken under load, put every case within ±10%, 8 of 10 faster. The bench drives `RunRaidSim`, which
PERF-CONC left one stream, so the Simulate button's speedup shows in the
[harness baseline](../sim-performance/sim-performance.INVESTIGATION.md#baseline-integration-idle-machine),
not here.

I3's row ran idle, with the worldserver, database and Chronicle stopped. Against I2's, PERF-HOT's cuts at 1 /
100 iterations: Rogue -35% / -42%, Elemental -13% / -22%, Retribution -13% / -16%, the raid -1% / -15%, Hunter
-2% / -4%. The harness's re-timing is in the
[INVESTIGATION](../sim-performance/sim-performance.INVESTIGATION.md#re-timing-after-wave-i3-integration-idle-machine).

I4's row ran idle (the worldserver stopped, the database up). Elemental is 7% over I3's at one iteration and
2% at 100: PAR-DECL's cost, +2.5% / +3.5% in its A/B against the wave base, with no new code in the profile,
so the cause is open. The other cases are within 3% at 100 iterations and 1-8% faster at one.

I5's row ran idle (the worldserver, authserver and database stopped). At 100 iterations Elemental is 50%
over I4's, Hunter 13%, the raid 5%, Rogue 5%, Ret 3%. An interleaved A/B of Elemental against `sim/shaman`
at the wave base puts PAR-DECL-2's cost at +39% / +47%: a 100-iteration op allocates 139k objects, not
34k (7.2 MB, not 1.2), from `WaitTravelTime`'s delayed action per missile and `NewResult` allocating
while an earlier missile holds the spell's cached result (Lightning Bolt, Searing Totem). Clearing that
cache in `Spell.reset` alone saves 1.6%. Hunter's +13% fits the same cause, not measured.

I6's row ran idle too. At 100 iterations PERF-MISSILE brought Elemental 9% under I5's and Hunter 4%; the rest
moved under 3%. Elemental stays 36% over I4: an op queues 112k actions, not 64k, and makes 12.5k more APL
passes that cast nothing, the rotation since I5 rather than allocation. One-iteration Hunter reads 13% over I5
here, but an interleaved A/B of the whole wave puts it at -1.6% (-4.0% at 100 iterations): read the A/B.

J's row ran idle (the worldserver and database stopped): every case within 2% of I6's at 100 iterations, and
at one iteration Hunter 8% under, the rest within 5%. Elemental's is a re-run, one of the first three having
read 74% over the others at 100 iterations; another session's container used under a core during it.

J2's row ran idle too (the worldserver stopped, the database up). At 100 iterations every case is within 3%
of J's but the raid, +3.9%. PERF-RNG's own interleaved A/B found no difference outside noise: these benches
run with `IsTest` off, where rolls take the old path.

K's row ran idle (the worldserver, database and prod container stopped). At 100 iterations Hunter is 6% over
J2's, likely PAR-P8's pet AI no longer pooling focus, so the pet casts more; Ret +3.5%, the rest within 2%.
No A/B.

L's row ran idle (the worldserver, authserver and database stopped): within 4% of K's at 100 iterations, 7% at
one. The `tools/perf` full baseline wasn't retaken: K's raid25 scenarios push it past 2 h (raid DPS Quick alone
39 min at one proc), so it was cut off; its partial report sits in [int]'s `tmp/perf/bench-20261001-072308`. M's row ran idle the same way: within 3% of L's at 100
iterations, 8% at one.

N's row ran idle the same way, before a game started on the host. At 100 iterations it's within 2% of M's but
Elemental +6% and the raid +8%, whose three runs spread 273 to 367. No N change reaches the sim's hot paths
(TE-GUARD's list fills only on a miss at rotation setup): noise. The `tools/perf` full run took 54 min with
PERF-FU's defaults, but beside that game (about 2.3 cores), so `baseline.json` stays I3's.

O's row ran idle the same way: within 4% of N's at 100 iterations; at one, Ret +12%, Elemental +10%, Hunter -7%.
O changes no sim code: noise.

P has no row: it changes no sim code, and a game held 40–58% of the host's CPU (outside Docker, so `docker stats`
misses it); loaded, it read up to 14% over O (Hunter at 100).

Q's row ran idle, the host at 12% outside Docker: within 3% of O's at 100 iterations except the raid (-7.5%); at one,
Ret -10%. Q's sim changes are class-local: noise.

R has no row: it changes no sim code, and a game held 13–16% of the host's CPU.

S and T have no row: they change no sim code.

T2's row ran idle (the worldserver, authserver and database stopped; the host at 5–8% before): at 100 iterations
Combat Rogue is 25% over Q's (32% at one), Elemental 6% under, the rest within 4%. A CPU profile puts 42% of the
rogue's time in the APL's energy check (`aplCostBlocked` → `ApplyCostModifiers` → `costFor`): EC-COST-FIX's server
cost arithmetic runs on every readiness check of every energy action. Caching the computed cost until an input
changes would win it back.

V's row ran idle the next morning (the worldserver, authserver and database stopped; the host at 10%). Combat Rogue
is 14% under T2's at one iteration and 12% at 100 (PERF-COST); at 100 Ret is 8% over, Elemental 6%, Hunter 5%, the raid
3%. An interleaved A/B against the wave base, idle, at 100 iterations: Rogue −9.8%, Elemental +7.1%, Ret +6.2%, Hunter
+3.7%, the raid flat; one iteration within noise. Elemental's profile puts EC-THREAT-FIX's per-cast threat bookkeeping
(`closeThreatCast`, `openThreatCast`, `addAssistThreat`) at about 5% of its time.

W, X and X2 have no row: they change no sim code.

Y's row ran idle (the AC containers and Chronicle stopped; the host at 2–7%). At 100 iterations Elemental is 16% over
V's, Hunter 13%, Rogue and Ret 8%, the raid 4%, with PERF-THREAT's saving in. Profiles put 5–7% of Elemental's and
Hunter's time in Gift of Arthas' flat damage taken (`Spell.flatDamageTaken`: `dealsWeaponDamage` and the coefficient
lookup on every hit, both fixed per spell); the rest isn't attributed to an item (no A/B).

Z's row ran idle too. At 100 iterations against Y's: Hunter −7%, Elemental −1%, Rogue flat, the raid +2%, Ret +8%
(its runs spread 32–39 ms: noise). PERF-Y cut Gift of Arthas' share of Elemental's profile from 7.1% to 1.4% and
the cross-review the hunter pet's tick from 3.4% to 2.1%, so Z's class fixes likely added back most of Elemental's
saving (no A/B).

Z2's row ran idle (the AC containers and Chronicle stopped; the host at 1–2%), by `.wave-loop/rebase-z2-idle.sh`,
logs in `.wave-loop/logs/z2-bench`. At 100 iterations against Z's: Elemental −6%, Ret −9% (Z's was noise), the
rest within 2%. Then perf's `optimizer/quick/raid25_raiddps_p1` at 16 procs (4 tanks, 5 healers): 287.8 s against
wave O's idle baseline 292.1 s, on 146,250 whole-raid sims against 158,000, so 6% more a sim across the 10 ms
player tick and Z2. A BiS batch's 107 minutes against about 60 was the contended machine.

Z5's row ran with the AC containers stopped and Chronicle idle (the host at 7–9% before, a wallpaper program
among it), by `.wave-loop/rebase-z5.sh`, logs in `.wave-loop/logs/z5-bench`. Its third run shared the machine
with another session's container (265% CPU) and came in 30–40% over; the two idle runs' means at 100 iterations
are 98.6, 37.8, 54.3, 21.9 and 312.8. Against Z2's: Ret +11%, Hunter +9%, Elemental +11%, the raid +5%, Rogue
flat. Not attributed (no A/B): EC-THREAT-FIX4 queues a Replenishment event a second for every mana user,
EC-PET-FIX2 moved the pets' timers, EC-CORE-FIX3 truncates each bonus. The raid optimizer scenario ran wholly
beside that container (756 s at 60% utilisation, load average 23), so its wall says nothing; it now runs
231,500 sims against Z2's 146,250, which is Z4's alternatives stage.

Z6's row ran idle (the AC containers stopped, Chronicle idle, no other container), by `.wave-loop/rebase-z6.sh`,
logs in `.wave-loop/logs/z6-bench`; the three runs agree within 5% but Hunter's first (+8%). At 100 iterations
against Z5's two idle runs: Ret −6%, Hunter −6%, the raid −4%, Rogue −3%, Elemental +5%, so the wave cost
nothing that shows. The raid optimizer scenario: 451.9 s at 98% utilisation on 230,750 sims, 1.96 ms a sim as
in Z2 (1.97); the wall over the baseline's 292.1 s is Z4's alternatives stage.

Z9's row ran idle (the AC containers stopped with nobody online, Chronicle idle, no other container), by
`.wave-loop/rebase-z9.sh`, logs in `.wave-loop/logs/z9-bench`; at 100 iterations the three runs agree within 2%
but Elemental's first (+5%). Against Z6's, three waves on, at 100 iterations: Ret +24%, the raid +19%, Hunter +16%,
Elemental +15%, Rogue +10%. Not attributed (no A/B, and Z7 and Z8 have no row); the candidates are Z8's 10.27 ms
world tick and Z9's update grid, whose lookups are about 10% of a TestElemental run (EC-CORE-FIX7). The raid
optimizer scenario: 550.2 s at 98% utilisation on 245,250 sims, 2.24 ms a sim for Z6's 1.96. The six tank
scenarios ran on requests rebuilt for Z9's fights and are `tools/perf/baseline.json`'s points now, at 16 procs
only (the rest of the file is wave O's): Quick 13.3 s (feral tank P2), 10.2 (prot paladin P3), 12.5 (raid25 tank
P1); Normal 88.2, 72.2, 103.1.

Z10 has no idle row. EC-CORE-FIX7's interleaved A/B on a loaded host, each tree's time over Z6's at 100
iterations, Ret / Elemental / raid: Z7 1.07 / 0.96 / 1.15, Z8 1.05 / 1.03 / 1.12, EC-CORE-FIX6's jittered grid
1.28 / 1.12 / 1.22, Z9 1.21 / 1.16 / 1.21, Z10's base 1.26 / 1.20 / 1.24. The grid is about 11% of a Ret or
Elemental run, half their gap to Z6; Z7's dot ticking (`Dot.runTick`) about 4% of the raid's (EC-CORE-FIX8);
the rest of Ret's is spread with no hot spot. The grid's table won back 3 to 5% on Ret and 1 to 5% on
Elemental, and the long tick costs 2 to 4%. Pairs in `.wave-loop/ec-core-fix7-tmp/ab_*.txt`.

Z11 has no idle row either (the user's call). EC-CORE-FIX8's dots re-arm their tick action: allocations an op fall
60% on the raid, 51% on Ret, 40% Hunter, 20 to 24% Elemental and Rogue. In five loaded interleaved rounds only
Ret's gain clears the noise, about 7% (`.wave-loop/ec-core-fix8-tmp/speed/ab_final*.txt`).

Z12 has no idle row. EC-CORE-FIX9's 16 interleaved dot re-arm pairs, beside the user's game, new over old: Ret
0.972, Hunter 0.994, Elemental 0.992, Rogue 1.002, raid 0.999.

E to F2 ran the old requests: one iteration, and no rotation for Ret, Hunter and Elemental.

| Wave | Combat Rogue | Ret Paladin | Hunter | Elemental | Raid |
|---|---|---|---|---|---|
| E | 1.388 | 0.387 | 0.474 | 0.470 | |
| F | 1.005 | 0.290 | 0.380 | 0.369 | |
| F2 | 0.882 | 0.212 | 0.311 | 0.283 | 6.883 |

Wave F came in 18-26% under wave E on all four at once, including the two specs with no pet, which
nothing in the wave explains. F's row was taken on an idle machine and reproduces within 3%, so the
gap is what else was running during E, not the sim. Compare F onward; treat E as a loose ceiling.

F2 is PAR-PERF's fixes: 12-27% under F on the same requests, median of three runs. The raid bench
crashed before F2, so its column starts there.

## Status

`direct`: committed straight on `integration`, with no branch to merge; `no change`: nothing to commit.

| WI | Status | Merge commit | Notes |
|---|---|---|---|
| PAR-P4R | merged | `21f3881b3` | TestBlood golden promoted in `e43b0540f` |
| BIS-contract | merged | `11012001c` | |
| PAR-P5-1 | merged | `35f5544be` | |
| AC-1 | merged | `63553f9ef` | |
| AC-2 | merged | `80e9cd8c7` | 34 goldens promoted in `9db9bd34b` |
| PAR-P3-1 | merged | `d9597704b` | capture driver in mod-sim-validation `a77f6f3` |
| BIS-catalog | merged | `aeded1153` | re-run on AC-2's `db.json`: unchanged |
| BIS-eval | merged | `42291df9a` | |
| PAR-P6-2 | merged | `d17c2838c` | 30 goldens promoted in `7e1567b9f` |
| PAR-P5-23 | merged | `ac367aa97` | |
| BIS-rules | merged | `92027abb1` | catalog regenerated: 186 items moved |
| BIS-raidctx | merged | `61b8c303c` | |
| PAR-P3-2 | merged | `763d0056e` | 21 goldens promoted in `2df9b319b` |
| PAR-P3-3 | merged | `ef34b0059` | 34 goldens promoted in `936c96e19` |
| BIS-search | merged | `67b8ea2d3` | |
| BIS-ui-tab | merged | `5683f6892` | icons and tooltips fixed after the user's check, `302a6e29a` |
| PAR-P3-4 | merged | `d9de023d3` | 23 goldens promoted in `e9a444be8`; e2e `7368cac` |
| PAR-P3-5 | merged | `edae7e9c6` | 34 goldens promoted in `0f1ad932b` |
| PAR-P6-1 | merged | `9e4030986` | `db.json` regenerated in `70711a632`, replay fixtures in `33a7a63d7`; e2e `d8d7310` |
| RI-3 | merged | `ec483fa1a` | offline checks in `ui/raid/acore_harness` (`5b0e5703c`); the user's click-through found a truncated import alert and squashed checkboxes, both fixed in `059eb8004` |
| PAR-P7-0a | merged | `593158291` | 37 goldens promoted in `8c56ed770`; needed no serverdata regeneration |
| PAR-P7-0b | merged | `eea3298fc` | 20 pet goldens in `82f9e3a22`, re-promoted in `f3b2d9467` after the cross-review |
| BIS-tanks-racials | merged | `f688a9246` | `db.json` regenerated for Titanguard in `4c69521ed` |
| PAR-TOOLS-RR | merged | `e20ac0f21` | e2e `0339692`; 2 of the 4 recorded runs captured |
| wave F cross-review | direct | `3e0c922c8` | 3 bugs, each inside one item; the only cross-item finding was a tank run's cost, sent to BIS-batch-ui |
| PAR-P7-0c | merged | `922ffc7ab` | 14 goldens promoted in `e52af57b0` |
| PAR-PERF | merged | `8a963ff77` | goldens unchanged on top of PAR-P7-0c's; what changes results went to PAR-PERF-2 |
| BIS-picker-switch | merged | `f1c9d4f4d` | the orchestrator kept Save for an equipped improved pick |
| wave F2 cross-review | direct | `0fe9b481a` | no code bugs; a held-swing edge case to PAR-P7-WAR; Fury's `J_preset` drop traced to normalizer noise |
| PAR-P7-DK | merged | `cc1f42afa` | 5 DK goldens promoted in `8b87ec76a`; e2e `1c56fe2`; `db.json` regenerated for its spell ids in `d4fa9b3f7` |
| PAR-P7-HUN | merged | `694a92eb1` | 3 hunter goldens promoted in `68a2a4bfb`; e2e `e5aa956`; the INVESTIGATION's deviation rows renumbered at merge |
| BIS-batch-ui | merged | `4887ef580` | |
| PAR-PERF-2 | merged | `956ba4988` | goldens unchanged |
| wave G cross-review | direct | `a2b24100d`, `3ac9069fc` | split in two (parity; optimizer and UI); one batch bug (Apply and Save on a roster changed mid-run); the old DK ids now alias in the APL lookup; tooling moved out of scratch in `73e159351` |
| PAR-P7-0d | merged | `18b64143b` | 26 goldens promoted in `85c870717`; four stages and a review, 1.86M tokens across the five agents |
| wave H2 cross-review | direct | `3b9a3c6e6`, `ec0164745` | fixed the user's DK reforge report: the item cache kept items a stale page sent without server stats, and the DK registered its runeforges and sigils late (mispriced first optimize, a possible crash); its claim that the permanent ghoul lacks 51996 was wrong (a Ghoul family passive) and was reverted |
| PAR-P7-ROG | merged | `bfe3ec2f3` | 3 rogue goldens promoted in `1e1cbdc6a`; e2e `55764db` |
| PAR-P7-WAR | merged | `3b51edc5b` | 3 warrior goldens promoted in `3f29eb79a`; e2e `3f59b6b`; serverdata regenerated for Slam's damage spell |
| PAR-P7-RET | merged | `74a9a8c60` | 2 paladin goldens promoted in `be8b078a0`; e2e and the recorded run's talent and tier steps `da7028e`; its two deviation rows were module behaviour, dropped by the cross-review |
| BIS-raid-contrib | merged | `f6da0097a` | goldens unchanged |
| wave H cross-review | direct | `2ae1e1906` | 5 bugs: Slam's split left Recklessness and the T8 2pc on the cast, Deadly Poison kept its first haste, Exorcism was limited to undead and demons, the Ret capture's talent reset failed; Assassination +2.2% (goldens `6ca712f26`); module `39e086e`; spell audit refreshed in `ba4252567` |
| PAR-P7-0e | merged | `c056bfd24` | 6 goldens promoted in `051d8e6b9` |
| PAR-P7-RET-RR | merged | `30caa2716` | 2 paladin goldens promoted in `3390bacf0`; e2e `f4060b1`; a repair round redid the first run's per-ability table, which compared melee with glances on one side only and mixed crit rate into hit size |
| BIS-alt5 | merged | `826e952c4` | goldens unchanged; its reviewer fixed a pick lost on a tight budget |
| wave H3 cross-review | direct | `d2bf9e5e9`, `050ec2fac` | 1 bug: a delayed refresh landed after a same-tick swing or dot tick, paying the tick twice (Fury -1.5%, Arms -1.3%, Ret -0.8%); retail deviations for munching and spell mods dropped or moved to unsettled; module `1bd7607` |
| PAR-P7-MAG | merged | `e01becb6d` | 13 goldens promoted in `de48cfabf`; a live Fire capture closed PAR-P7-0e's delay gap; module `4f2cb34` |
| PAR-P7-WLK | merged | `727738cf6` | 3 goldens promoted in `eea8954f8`; serverdata regenerated in `733088729`; Affliction recaptured; module `7af08bd`, which also fixed a ranged recorded run losing line of sight |
| PAR-P7-SHA | merged | `3b624ddf6` | 2 goldens promoted in `18c0e3429`; its live round found the totem-dot split panicking any APL that named the summon's dot; module `987b74e` |
| PAR-P7-DRU | merged | `b4fff9609` | 5 goldens promoted in `667779e0f`; serverdata regenerated in `8fad1a579`; module `b5d8135` |
| wave I cross-review | direct | `38c7b5243`, `4c9fde2d3` | 4 bugs: the spirit wolves took Windfury Totem and Improved Icy Talons twice, the totems' own hits fed the shaman's procs, Fire Nova's crits stopped granting Clearcasting, and Ignite read a cast time a missile had outlived; Elemental and Enhancement re-promoted |
| UI-RESULTS | merged | `05329a523` | 15 bugs fixed, among them the whole-raid timeline, the target filter and the damage-row pie; the log tab gained search and raider filtering; 3 fixtures |
| UI-GEAR | merged | `febe74f8b` | 13 bugs fixed, mostly swap and batch enchant lists, the batch setup on reload, and leaked listeners; 1 fixme |
| UI-RAID | merged | `cafc5b44d` | 11 bugs fixed: tanks and buff targets follow their raider through edits, imports and reloads; 1 fixme; `1851b79d8` settled its clash with UI-SETTINGS's exporter header |
| UI-SETTINGS | merged | `70247564c` | 22 bugs fixed across the encounter, talents, importers and exporters; 1 fixme |
| wave U cross-review | direct | `305acaf57` | 3 bugs: the results page built the whole log with the Log tab closed, slowing every tab; `activateTab` never switched tabs; closed modals kept their window listeners. 3 timing-dependent tests fixed. The gate now lists every eslint file (`68720687a`) and no longer breaks tsc while it lints (`9d73e93b4`) |
| PERF-TOOLS | merged | `5751dd72b` | profiling flags on the CLI, pprof moved off the sim's port behind `--pprof`, `tools/perf` trace reader and bench harness, benchstat in the toolchain image; baseline taken at `93e62aecd` |
| PERF-CONC | merged | `891421898` | the Simulate button shards its iterations over GOMAXPROCS-1 goroutines: 7.1 to 8.8× at 16 threads, idle; bulk sim at GOMAXPROCS goroutines |
| BIS-seed | merged | `d31d32c9e` | equipped items stay in the pool, gains are against the gear as equipped, the score names its stat; 1 bug fixed in review (a locked second ring that moved up left its pool entry behind) |
| UI-FIX | merged | `b332259d9` | all four fixes, plus Block Value's multiplier; the warrior row is "Stance & Shout"; Might counted twice in the tooltip's snapshots found and left (moves goldens) |
| wave I2 cross-review | direct | `93e62aecd` | 2 bugs: a 40-player raid crashed when a raider in groups 6 to 8 had a healing model (presim sized 25), and the batch sim's progress reporter could send on a closed channel; the harness's optimizer requests refreshed for BIS-seed's `equipped`; a test keeps pprof off the sim's port |
| PERF-OPT | merged | `8c1ab4802` | Quick 9 to 40% faster idle, evaluator busy 56 to 89% at 16 threads (was 53 to 78%); raid mode screens sets on the raider's own DPS, 4 simmed where 11 were |
| PERF-HOT | merged | `bb1e35ab4` | goldens byte-identical; sims up to 41% faster idle (Rogue), stat weights 39%, bulk 48%; Protection Warrior +3% CPU at 16 threads in its A/B |
| PAR-P7-0f | merged | `3abef3a1f` | Enhancement and Retribution goldens promoted in `48fd72cab` (+20.61 Spell Power; the spec expected none) |
| UI-FIX2 | merged | `49344a96c` | |
| wave I3 cross-review | no change | | no findings |
| PAR-DECL | merged | `accba95f6` | Frost goldens promoted in `812eb7771` (-0.02%, Frostbolt); missile speeds move nothing until I5 adds the travel waits; Elemental bench +2.5% / +3.5%, cause open |
| RI-4 | merged | `fc052a747` | acbis rejected version 1 rosters, fixed at merge |
| BIS-hunter-ranged | merged | `4a04a6c4d` | |
| wave I4 cross-review | direct | `d1814fae3` | 2 bugs: RI-4's real pets exposed Spore Cloud going to a Bat, not a Spore Bat, in the raid stats and the BiS batch's raid context; a Thori'dal hunter's export cleared their ammo, so every other bow simmed without any. A mistyped `FromSpellID` now panics |
| PAR-DECL-1 | merged | `26663ada7` | 7 goldens promoted in `8f4752244`: Frost mage +0.38% (Mirror Image takes the mage's Frostbolt talents), Destruction -0.54% (Conflagrate, Imp Firebolt, Chaos Bolt's travel) |
| PAR-DECL-2 | merged | `facac0b37` | 7 goldens promoted in `b0c156289`: Survival +3.3% (Explosive Shot's 0.16 AP), Enhancement -2.9% (fire elemental), Elemental -1.5% (travel, Clearcasting kept for the next cast, fire elemental; Intellect weight 0.37 to 3.03); review fixed Savage Fury declared flat, not a percent |
| PAR-DECL-3 | merged | `90a8ea16f` | 13 goldens promoted in `b15974648`: DK Frost +1.9% (off-hand Frost Strike's flat bonus unhalved, Obliterate's halved), Blood Tank -2.7% (Rune Strike), Assassination +1.6% (poisons), Protection Paladin -1.1% (Holy Shield); review fixed Death Coil and Unholy Blight dealing 1 over, and Death Coil rolling at landing |
| wave I5 cross-review | no change | | no findings; Improved Earth Shield's percent mod on Earth Shield, which it couldn't confirm from source, checked in the live Spell.dbc |
| PERF-MISSILE | merged | `ffe8b7ea1` | goldens byte-identical; its A/B at 100 iterations: Elemental -12% (allocations -59%), Hunter -4%, the raid -2%. Elemental stays ~29% over I4, from more queued actions, not allocation |
| PAR-DECL-4 | merged | `97b207b14` | 4 goldens promoted in `57b62de5b`: hunter BM, MM and SV +0.006% to +0.007% (Explosive Trap's burst scales to level 80), Frost mage +0.0004% (Deep Freeze's SP) |
| wave I6 cross-review | direct | `148cd9eaf` | 1 bug: Languish read its triggering hit's result after a delay, which PERF-MISSILE's reuse lets another cast overwrite (multi-target only, no golden moves) |
| PAR-P7-PRI | merged | `3812fd681` | 4 goldens promoted in `6679ad909`: Smite +2.3% (Holy Fire's dot), Holy +0.56% (Empowered Renew multiplies), Shadow -0.14%; module `dcecf85`. The orchestrator sent back Mind Flay's tick dropping its 196 base, which the channel hands it (Shadow had read -7.5%) |
| PAR-P7-TANK | merged | `b9e77cded` | 7 goldens promoted in `32d09f2be`: a GenericBoss case in each tank suite, Protection +0.41% (Holy Shield never misses), Feral Tank DTPS +5.9% (Faerie Fire no longer procs Savage Defense), Blood -0.15% (rune weapon); BM and Combat lose a phantom dodge rating; module `926df4c`. The orchestrator sent back a permanent Savage Defense and Feral Swiftness dropped from bear dodge, and gave the generic boss Patchwerk 25's damage (`fb7dbda45`); `db.json` in `63209f728` |
| BIS-e2e-perf | merged | `6dc2141b5`, timing run `cc0a1e03a` | goldens unchanged. The timing run moved Quick's target to 3-11 s and the tanks' to 1.6x a DPS run; a roster at Normal takes about 4 days, so the batch's "Normal overnight" waits on the user. The batch took ~8.3 h at Quick, stage 2 for phase 1 only (the user's call) |
| AC-3 | merged | `b634b26cc` | goldens unchanged; `db.json` regenerated in the merge |
| wave J cross-review | direct | `eaafe11bd` | no bugs: Mind Sear under-counted its casts in multi-target fights, and the INVESTIGATION had Leeching Swarm's two ids swapped; spell audit refreshed |
| PERF-RNG | merged | `faeb8c649` | goldens unchanged. With it on, a raid-mode delta's SE fell from ±27.1 to ±4.2 raid DPS (raid25, +100 hit); "Damage Roll" and the PPM procs still share streams |
| BIS-adopt | merged | `e3ae9d86c` | goldens unchanged. Quick adopts a clearly better swap: 2 of the slow suite's 6 Quick picks gained, none lost |
| BIS-stage2 | merged | `1686e5c63` | goldens unchanged. Phase 1 on the live roster took 16.5 min against wave J's ~123 (only Fel re-ran, +248 raid DPS). Sent back: its party pass only removes extra Draenei (BIS-stage2b) |
| BIS-stage2b | merged | `7e057b86c` | goldens unchanged; proto comment `6ded31a1e`. Phase 1: the party checks took 47 s and gave Angry, Assasin and Smartface Draenei (+234 to +254 raid DPS each); every final pick together beat all stage 1 picks by +822 ± 12 |
| wave J2 cross-review | direct | `1493175df` | 1 bug: the driver gave up on a pass 2 with nothing left to run. Also: old stage 2 picks still counted for raiders without stage 2, stage 2 texts said "as equipped" for the stage 1 pick, a cancelled party check read as an error |
| PAR-P8 | merged | `174d9a3ed` | 13 goldens promoted in `3052f1985`; module `9eebe97`. Sent back: every shaman learns Flame Shock's crit aura (75461) with Elemental Combat, which wave I and stage 1 missed; Conflagrate's dot now needs Improved Immolate 3/3, the shadow dots Shadowform |
| BIS-tank-boss | merged | `5354d6a60` | goldens unchanged. Its implementer's `taskkill /IM chrome.exe` closed every Chrome on the machine (a RUNBOOK rule since) |
| BIS-presets | merged | `444d104ab` | goldens unchanged. Sent back: the generator wrote only at Quick and the tooltips were typed by hand; 43 unused Classic gear files deleted |
| wave K cross-review | direct | `61d374f98`, `255b54f4a` | 3 bugs: Conflagrate reads Immolate's boosted amount (Destruction +4.7%, +0.6% net of P8), the generic boss hit for half since wave J (tanks take 2 to 3.4 times the damage), the hunter's runtime percent mods still added; `db.json` in `b415c0f48` |
| Tiny Abomination fix | direct | `215fb2882` | the preset run crashed Assassination P5: a rogue's off-hand strike with no off-hand weapon made the trinket fire an off-hand attack it never registered (also at the wave base) |
| rogue weapon fixes | direct | `01af4a0d8`, `1e0bc463a` | every Assassination preset held a mace off hand, which can't Mutilate on the server: Mutilate now needs two daggers and off-hand strikes an off-hand weapon; Mutilate and Fan of Knives multiply their bonuses, Tiny Abomination picks its hand 50/50. 8 goldens; TestAssassination sweeps daggers only |
| BiS presets at Normal | direct | `ef5f48d20`, `f010ed638` | 140 runs in 3.9 h on `b415c0f48`; Assassination rerun on `1e0bc463a`. Perf harness tank requests in `60b063229` |

| PAR-FU-2 | merged | `256d3add8` | goldens promoted in `8084619b4`: Assassination -0.07% (Mutilate's hand order, poison check), Scourgeborne rows +0.5% to +1.2% (Death Strike's set bonus), a few multi-target Balance and mage rows (stacking trinkets' target) |
| UI-FIX3 | merged | `4c4ac0bca` | the spec pages default to an Alliance race; the blacksmithing socket test stayed `fixme` until the cross-review |
| PAR-FU-1 | merged | `53b88c7bf` | goldens promoted in `8ada676f6`: Elemental -2.7%, Enhancement -1.0% (percent mods multiply), mage +0.2% to +0.6% (Mirror Image takes the mage's mods), Demonology -2.9%, Destruction -3.6%. Live: no level-80 shaman or warlock knows 75461 or 75445 |
| wave L cross-review | direct | `73df60295`, `bbd3d8929` | Frostbolt now gets Winter's Chill's crit; Mirror Image drops the mage's meta gem and Critical Mass; several mage bonuses still added; Fire and Brimstone checks the target it hits; the blacksmithing test runs again |
| BIS-relic | merged | `12c47a866` | goldens unchanged. Every relic candidate gets a screening sim: relics carry no stats, so the budget cut kept a few by pool order |
| BIS-oh-unique | merged | `fff0ac1ec` | goldens unchanged. A unique main hand can go in the off hand |
| BIS-caps | merged | `a1d0a9079` | goldens unchanged. Sent back: default-on caps put every DPS search on the slow full-rescore path (`capGain` fixed it) |
| BIS-caps-hit | merged | `6c79a6a62` | goldens unchanged. Hit floors count per-spell hit talents (Shadow Focus, Arcane Focus, Elemental Precision); the review added Serpent Sting |
| BiS presets at Normal | direct | `f67242686` | 140 runs in 4.7 h on `fc3b96070`, then the 15 arcane, elemental and shadow runs on `6c79a6a62`; 21 runs warn a cap 1 to 23 short |
| wave L cross-review 2 | direct | `ff0920a96` | 2 bugs: wands and physical ranged weapons took the relic path; the unreachable-cap fallback replaced seeds that met every floor |
| BIS-caps-race | merged | `202558043` | goldens unchanged. One gear search per racial finalist, its floors priced on its own traits. P2 Normal batch: Mighty Troll 12065, Stormweaver Troll 5853, every floor met (were Orc 10422, Draenei 5219); idle job wall 76 → 120 s and 28 → 48 s |

| TE-ABILITY | merged | `ea9f1a150` | 37 suites' ability blocks promoted in `5b61e0488`, no metric moved; contract changes `c4c568cde` |
| TE-REPLAY | merged | `a4515aecb` | goldens unchanged; fixture recaptured, simval 508 → 1060 checks; module `c5d0adc`. The unarmed warrior's white swings run 2 over the sim's, record dropped (follow-up) |
| wave M cross-review | direct | `89d8dde7d`, `345c883aa` | 2 bugs: white swings didn't count glances as landed hits (Fury's main hand read 98% crits); dot ticks that aren't hits left their damage out of the block (Smite 14%), now an `amount` field. Also the replay's attack-type check, 1078 checks |

| TE-GUARD | merged | `fb2338fda` | 5 goldens promoted in `a117b44fb`: Unholy +14.9% (Scourge Strike taken), Frost mage's AoE rows (Blizzard 42939 → 42940), Enhancement's Windfury rows, BM -0.3% (Aimed Shot), Blood Tank's Blood Aggro as its own row; `db.json` regenerated, unchanged |
| TE-DAMAGE | merged | `7b15c738c` | goldens unchanged; module `dcf2591`, server rebuilt 17:30-17:37; 344 checks over 66 live records, no mismatch. Review fixed dot crits never compared and a tolerance widened both ways |
| PAR-FU-3 | merged | `472ad8b4c` | goldens unchanged: the warrior's +2 is Battle Stance's 10% armor penetration, which the sim has and the replay model lacked; the unarmed warrior's record is back, simval 1114 checks |
| PERF-FU | merged | `e025c1fe8` | results bit-identical; captured P2 Normal jobs: Mighty 136 → 56 s, Stormweaver 52 → 40 s; the harness's full run about 50 min, raid DPS at Normal skipped by default |
| wave N cross-review | direct | `887e9152a` | no bugs: the golden-mismatch hint said `make update-tests`; docs on where `damage` records go; module long lines (`9dfacf6`) |
| TE-TALENTS | merged | `8ceb8e61a` | 21 Talents-* rows in 20 suites promoted in `9d300299a`, no existing row moved; guard over 615 implemented talents, 12 allowlisted |
| TE-GOLDCHAR | merged | `675b0f90a` | goldens unchanged; module `ab68bfd`, server rebuilt 23:44-23:49 (2026-10-01); 32 setups live, 9 mismatches dropped (fixture README) |
| wave O cross-review | direct | `07f1aa576` | 2 bugs: the talent export's rank spells were the trees' compressed lists; 4 trees had wrong rank spells (Sudden Death's 2 and 3 swapped, so WarriorArms ran 2/3 on the server; re-recorded live), now held to the spelldump |
| TE-SWEEP | merged | `b9930fa63` | goldens unchanged; module `fbb859e` (`maxPower`), server rebuilt 12:53-13:00 (2026-10-02); 685 steps on 30 paths: 111 agree, 560 move no field, 14 dropped (fixture README) |
| wave P cross-review | direct | `3d3b6be3c` | no bugs: three drop reasons corrected; the trim now keeps the old fixture's records of paths a rerun skips |
| PAR-FU-4 | merged | `c4ddff0de` | TestShadow +5.5% (Average-Default); module `06f0cb5`; live e2e ticks match the sim |
| PAR-FU-5 | merged | `0d49cc58c` | Arms -0.56%, Fury -0.17%, Prot Warrior -0.12%, Prot Pal -0.06%, Assassination's Turn the Tables row -1.3%; WarriorFury and Arms re-recorded (Fury's legal 71 points) |
| PAR-FU-6 | merged | `40eb38ce9` | MM +0.18%, SV -0.001%, Affliction -0.24%; the three hunters re-recorded; Affliction's optimizer hit floor 368 to 289 |
| PAR-FU-7 | merged | `a6c814732` | Resto Shaman HPS -4.4%, Elemental -0.009%, feral suites' ranged AP stat only; ShamanElemental and DruidBalance re-recorded |
| wave Q cross-review | direct | `b595e8c0c` | no bugs past the e2e's always-passing 71167 check (module `d0699fa`); every golden-character and sweep drop is gone |
| BIS-outclassed | merged | `9df3b9044` | goldens unchanged. Ret pools 2.6k–4.6k to 1.2k–3.2k candidates; slow-suite gains move both ways, Fury P1 Normal −45 |
| wave R cross-review | no change | | no bugs, nothing changed; the glossary's "Outclassed gear" reworded at close-out |
| EC-SWEEP2 | merged | `053eed5e8` | goldens unchanged; 6 talent paths rerun live 10:18–10:23 (146 records); 7 steps dropped (fixture README): Mace Specialization on daggers, Blood-Gorged, Frigid Dreadplate's ranged, Arctic Winds, 3 fire-crit |
| EC-STACK | merged | `6fa263419` | goldens unchanged; 113 server spell groups; 14 real mismatches allowlisted, e.g. Power Infusion with Arcane Power, Bestial Wrath and Enrage with Hysteria, poisons with the crit debuffs |
| EC-TIMING | merged | `015036135` | goldens unchanged; module `9557bed`, server rebuilt 10:41–10:46; 1513 checks over 192 live records; known mismatches (fixture README): some costs, Bloodlust tick rounding, the hunter's 10% ranged haste |
| wave S cross-review | direct | `b9af4a09f` | 3 bugs fixed: known timing mismatches now name their passes (an unneeded one fails); the bare mana regen ones were the replay's own raid buff; the default `run.sh` skips TestSimvalTiming (module `dc14202`) |
| EC-SHEET | merged | `1d217be59` | goldens unchanged; 1565 checks over 131 records of 32 bots; 38 drops (fixture README): ArmorDamageModifier armor, Rogue Endurance, block value from strength, Moonkin armor and AP, Blood-Gorged ArP, parry without the Parry spell, `.modify hp`'s stale max health, HunterMM's Trueshot Aura |
| EC-AOE | merged | `beafed015` | goldens unchanged; `TestSimAOESpells`, 62 spells, 13 allowlisted, e.g. Holy Wrath and Mind Sear uncapped, guardian casts capped, the hunter pet's Swipe and Berserk Mangle single-target |
| EC-SPELLMOD | merged | `6764063ac` | goldens unchanged; module `5309b16`; sweep live 13:22–13:40, 2251 probes over 30 paths: 448 steps agree, 377 move nothing, 253 not compared, 93 disagree (102 checks dropped, fixture README): % cost mods 1 high, cost talents missing (Benediction, Efficiency, Focused Rage, Mental Quickness, Shadow Focus), crit talents missing (Annihilation, Vicious Strikes, Tidal Mastery) or ×0.01 (Improved Searing Pain), Nature's Swiftness skipping heals |
| EC-THREAT | merged | `689d8c91e` | goldens unchanged; module `3cd16f5`; the worldserver the user rebuilt at 16:18 (the permission check refused the agent's rebuild; ac-db-import not rerun, so `.simval threat` lacks its help row); live 16:55–17:05, 114 records, 135 mismatches allowlisted for EC-THREAT-FIX (fixture README): `SpellLevel` bonus, unmodified and split flats, missing `spell_threat` rows, Dire Bear, Unholy Presence, Shadowform, Fanaticism never applied; a core `ServerMailReward` crash at 17:02 (bot relog) restarted the worldserver and left orphan bot Svtleadhrneb (guid 540540; removed 18:06, the user's OK) |
| wave T cross-review | direct | `9b134ed60` | no bugs; a health-cost timing record (Bloodrage) parses; the damage, timing and threat replays share one sim setup and aura lookup; the golden-character check builds its sim once; the sweeps share `sweepPrepare` (module `25d88f9`) |
| EC-COST-FIX | merged | `e382cdcda` | 26 goldens promoted in `41b854121` (Feral +1.9%, Elemental +1.4%, Arcane −0.8% on the default rows; up to 8% on mana-starved NoBuffs rows); the server's cost arithmetic in `sim/core/cost.go`, the missing cost talents and bases; every cost drop gone |
| EC-TIMING-FIX | merged | `b0bb26462` | 12 goldens promoted in `5c5510b26`, each under 0.7% but Balance's Dreamstate row (−0.44%, its APL wastes Nature's Swiftness on Starfire) and one Disc item row (−4.9%, noise); the hunter's haste was the bot's quiver; Healing Wave's Nature's Swiftness drop stays (Improved Healing Wave) |
| EC-SHEET-FIX | merged | `81e87739d` | 33 goldens promoted in `f68a104d5`, most in character stats only; Blood +0.4%; `db.json` regenerated (63 items' bonus armor); Blood-Gorged, Mace Specialization and Holy Specialization's sheet crit stay dropped as sheet artifacts; RogueCombat's new Endurance step dropped until a live rerun |
| EC-STACK-FIX | merged | `6fa25a10f` | 5 goldens promoted in `a3753780e`: Balance −1.75% (Starfall's splash skips the star's target), Feral Tank multi-target +4% (Berserk Mangle), Ret multi-target −0.04% (Holy Wrath capped), BM's aura key; Master Poisoner's pairs not a sim gap |
| wave T2 cross-review | direct | `f6b05f9c6` | 1 bug: spells the sim registers without a school (Rapid Fire, Icy Veins, Water Elemental) lost their school cost auras; pets got the player-only block value and bonus armor; Permafrost at 1–2 points; hunter and mage goldens promoted with it; server-parity gained T2's facts |
| EC-THREAT-FIX | merged | `b3ba8bd08` | 35 goldens promoted in `46c5c82da`, TPS only: Retribution −28% (Fanaticism), Shadow −30% (Shadowform), Protection Warrior −10.8%, Feral Tank −5.6%, DKs −1 to −7.7%, DPS classes +0.3 to +3.7% (each cast's level bonus); `knownThreatMismatches` empty, the `spell_threat` rows generated |
| EC-STRIKES | merged | `13508d09b`, live stage `a4bacf0fa` | module `c7abf1f`, live fixes `c18ce5b`; the server the user rebuilt at 13:50 on 2026-10-04 (the permission check refused the orchestrator's rebuild); `strikes.jsonl` 102 records (live 16:23–16:26 after 7 earlier runs), 534 checks over 87 pass, 119 known mismatches: cat and bear form weapon damage, Felguard weapon damage, the Imp's Firebolt crit ×2 (server ×1.5), Ghoul Frenzy's cadence, pet base stats and regen, Force of Nature's treant; review found the hunter pet probed before its scaling auras fill |
| EC-GEAR | merged | `42c62739e` | module `df3bf6d` (`.simval enchant`, `.simval gem`); `goldchar.jsonl` recaptured in full gear (live 15:05–15:23, 32 setups, 1996 checks); EC-SHEET's capture faults fixed; new drops, real sim gaps: Lightweave's +1 spirit, druid weapon feral AP 1 short, Stoneskin Gargoyle's defense skill, crit damage bonuses (aura 163) summed for spells, DK magic spells' 1.5 crit base |
| EC-MOBS | merged | `0942e51c4` | module `448897a`; dummies 999004–999008 and `DungeonScale.env`; `mobs.jsonl` 128 lines (live 15:30–15:37), 49 agree, 58 move nothing, 5 dropped as sim gaps: Elixir of Demonslaying (+105 AP, sim 265), the Undead Slaying set multiplying, versus AP reaching spells and scaled by weapon percent, Predatory Strikes taking weapon enchants |
| EC-BUFFS | merged | `d989f3d83` | module `1e2fdcd`; 65 states agree; 2 pairs dropped as sim gaps: Curse of Weakness + Vindication, Insect Swarm + Scorpid Sting |
| PERF-COST | merged | `e1187f470` | goldens byte-identical; loaded A/B: Combat Rogue −10 to −11%, the raid −2.8% at 100 iterations |
| wave V cross-review | direct | `36ec0d8a8` | no bugs; stale docs fixed (the default e2e run's skips, the fixture README's drop rule); server-parity gained the threat rules |
| wave W cross-review | direct | `6b235e3a4` | 1 bug: the strike and tick replays lost their forced hit and crit after the first attempt (no capture affected), so EC-MOBS' no-crit workaround went; testing.md and the fixture READMEs caught up with EC-MOBS |
| EC-FIGHT | merged | `9178fe553` | module `2138637`; 32 golden-setup fights (90 s, live 2026-10-04 on the worldserver rebuilt at 20:33, rev 15282384e), 106 KB, replayed by `TestFightReplays`: 2047 checks, 45 dropped as sim gaps (see Current wave); CRLF fix `c3257777a` |
| wave X cross-review | direct | `687228a1a` | 3 bugs: power gain totals hid wrong gain sizes (Master of Elements), Hot Streak's sim-only counter merged into Hot Streak, refreshes widened uptime slack; module comment `c0d3ef9`; the world-tick claim confirmed in source, `spell-data-and-timing.md` corrected |
| EC-RECHECK | merged | `512eeaeb0` | module `f72dbf7`; simval, damage, goldchar, buffs (Expose Armor added) and mobs records and all 32 fights recorded again on X2's build: nothing compared moved; fights 2049 checks, 42 dropped (3 new: Rake's crit mean, Brain Freeze, Vindication's misses; 6 gone); a spelldump recapture, report only: 32 spells moved, one sim gap (T8 4-piece) |
| EC-COVER | merged | `aaec6476c` | module `ee32ca5`; the 10 never-seen talents all show; dropped: Improved Devotion Aura, Improved Imp, Enhancing Totems' Flametongue, Berserk's costs (server `27e096204`); the Infernal's raid buffs allowlisted |
| EC-PROBES | merged | `62371bfc0` | module `0676faa`; `.simval combopoints` and `.simval engage`; Rupture and Slice and Dice at 1 to 5 points and assist threat over three creatures agree; the five threat `recapture` drops are back |
| wave X2 cross-review | direct | `e7902de96` | no bugs; a stale README line, and `newSweepSim` moved next to its only caller, a test |
| EC-TICK-FIX | merged | `36ed3bdb3` | players on the 10 ms world tick, creatures, pets and area dots on the map update with a creature aura's early first tick; the 7 `world tick` drops gone, a new `map update length` one; Ignite's and Righteous Vengeance's instant-cast delay off a world-tick-stale clock; all 37 suites move (Fire +7.6%, Subtlety +4.1%) |
| EC-CORE-FIX | merged | `2c609daa4` | X2's spelldump; summed crit damage, DK magic crit base, procs on ticks, cost order and rune costs, debuffs, gear and versus-creature AP, Gift of Arthas, meta activation; 34 suites move (Feral -2%, tanks' DTPS -7 to -13%) |
| EC-PET-FIX | merged | `b1bf58d68` | create stats, scaling, regen and buff immunity from the server; per-pet weapons, the Imp's crit, Ghoul Frenzy, Improved Imp at every rank; 24 pet suites move (Blood Tank -5.9%, Demonology +2.0%) |
| PERF-THREAT | merged | `1616f7ab9` | goldens byte-identical; Elemental's bookkeeping 2.7% → 1.5% of its profile |
| wave Y cross-review | direct | `91bc1a112` | the rune weapon's strikes lost the DK's meta crit (TestBlood -0.1%); Rend's tick crit drop back; the Fire cap test made robust |
| EC-THREAT-FIX2 | merged | `f5ecd941b` | module `77e03b5`; heal threat as assist threat, `ATTR1_NO_THREAT`, `SPELL_EFFECT_THREAT`, per-tick and chain bonuses, school auras, 41 self buffs' assist threat, summons at full health; `threat.jsonl` re-recorded (147 records); TPS moves in 34 suites (Disc +1659%, Holy +2180%, Feral Tank +1.4%) |
| EC-MELEE-FIX | merged | `0f92334e2` | the rune model, Rend, Flurry, Vindication, Prey on the Weak, Hemorrhage, Honor Among Thieves, Frost Vulnerability, Blade Barrier, Improved Devotion Aura, Fury's 71 points; 11 suites move (Blood -3.6%, Combat -1.9%, Arms -1.7%) |
| EC-NATURE-FIX | merged | `69af7c189` | module `7e89c62`; Eclipse, Vengeance, Rake, form weapons, feral AP, Lava Lash, Enhancing Totems, Improved Healing Wave, the feral tank's enchants, Force of Nature's 33831, Balance's 71 points; 6 suites move (Balance -3.6%, Enhancement +2.4%, Feral Tank DTPS -6.4%) |
| EC-ARCANE-FIX | merged | `2e45823ad` | Torment the Weak, T8, Brain Freeze, Enduring Winter, Master of Elements and Burnout, Blizzard, Ranged Weapon Specialization, Hunter's Mark, Thrill of the Hunt, Explosive Decoy; 7 suites move (Frost +7.7%, MM +0.1%) |
| PERF-Y | merged | `133b6b914` | goldens byte-identical; Gift of Arthas' per-hit lookups cached per spell (Elemental's `flatDamageTaken` 7.1% → 1.4% of its profile) |
| wave Z cross-review | direct | `54defd5ad` | serverdata as gen_serverdata emits it (Vindication rank 1 and Burnout were missing); the pet scaling tick cheaper (Hunter 3.4% → 2.1%); goldens unchanged |
| EC-THREAT-FIX3 | merged | `44a550639` | module `968e125` (one rebuild by the user); energize threat, self heals' heal threat, Sunder 7386, Penance's ticks; `threat.jsonl` re-recorded (161 records, every check passes); TPS moves in all 37 suites (Disc +192%, LongMultiTarget down to −31%) |
| EC-CORE-FIX2 | merged | `d7c6813cd` | damage truncation, Hunter's Mark and creature-type AP as one bonus, Kill Shot's speed, Stoneskin Gargoyle as skill; 35 suites move (MM −0.21%, Blood Tank DTPS −2.9%) |
| EC-CLASS-FIX | merged | `0361d60ba` | module `408f7b5`; death rune reverts, miss costs, the rune weapon's creature-type AP, Improved Devotion Aura at 1–2, Honor Among Thieves per cast, Starfall, T10, Fingers of Frost, Torment the Weak, Precision and Arcane Focus; three fights re-recorded, Rime drop gone; cost-aura records; 7 suites move (Frost mage +0.39%, Arcane −0.35%); cost-aura list `26b9be5db` |
| PERF-Z | merged | `cbedeaae8` | goldens byte-identical; no allocation per hardcast or failed cast (raid −50%, Hunter −45%, Elemental −32%) |
| BIS-ALTS | merged | `5319540e0` | alternatives ranked from every priced item; 11 of 12 slow picks kept, Feral Tank P2 Normal better |
| wave Z2 cross-review | direct | `4c9ef52d0` | the rune weapon's creature-type AP and Troll Beast Slaying, Icebound Fortitude's defense skill, off-hand aura 122 out of the flat bonus, Crusade split; 8 suites move (Combat Twin Blades −0.28%, Ret DTPS +3.0%) |
| BIS-OH-PAIR | merged | `971ff7603` | one-hand alternatives to a two-hand pick simmed with their best off hand, `off_hand` on the alternative, an Equip per runner-up; slow picks unchanged |
| BIS-QUICK-ALTS | merged | `f10a00c08` | Quick sims the unpriced items that could rank, up to 5% of its budget (+4–6% sims); Normal unchanged |
| BIS-WEAPON-PAIR | merged | `76d96ec07` | rogue and warrior weapon-type talents priced from both hands by twin-weapon probes; only Combat Rogue Quick moves (the probes' budget) |
| BIS-CURVES | merged | `c05b8fcb2` | curve knots on a lattice around the seed; Fury P1 Normal's cut and uncut pools within 2 se (+201.9 / +194.8); every case's items or gems move |
| BIS-ALTS-MEASURED | merged | `803b415ac` | alternatives are the measured best 5 of 15 simmed per slot; weapon moves keep the meta active by moving other slots' gems; the optimizer's seed pinned (the sim's fixed seed, else 1); only Combat Rogue's picks move |
| wave Z3 cross-review | direct | `5b2538301` | late-priced weapons net out the talent term, the screen pairs one-handers, `off_hand` also marks a dropped off hand, alternatives rebuilt on the final best, Defense cap at D*; goldens unchanged |
| EC-CORE-FIX3 | merged | `316355e81` | module `6e7d862`; heals, SP and AP bonuses, base rolls and stacked dots whole, magic crit before resist, cooldowns after the cast checks, the undead sets and the DK's creature-type bonus per target, Chimera Shot - Serpent; HunterMM re-recorded with Hunter's Mark and Kill Shot; goldens `a4e7993a4`: all 37 move (most under 0.1%, Enhancement +0.27%, MM −0.92%) |
| EC-PET-FIX2 | merged | `9e6978676` | module `9763c39`; pet timers on the map update, no spell crit from intellect, the Fire Elemental and Mirror Image from records (`pets.jsonl`), a swing off the physical school on the creature's range; goldens `6395ab7e2`: 14 suites (Destruction −1.19%, Frost mage −0.37%, Enhancement +0.64%, Elemental's fire elemental rows to +21%) |
| EC-CLASS-FIX2 | merged | `01704bc4d` | module `f0ec156`; Blood Tap's rune pick and the death rune talents, Blood Presence's heal, 63514, Mace Specialization, Omen of Clarity from Starfall and Hurricane, Brain Freeze, Torment the Weak's snares, Penance; goldens `5692dd49d`: 35 suites (Disc hps −22.1%, FrostUH −5.5%, Holy hps +1.9%) |
| EC-CLASS-FIX2's rotations | merged | `5e8bb7157` | five death knight rotations retuned for the server's Blood Tap; goldens `e2a5736b4`: FrostUH +5.0% (−0.8% against the wave base), Frost +1.3%, Blood +0.7%, Unholy +0.2% |
| EC-THREAT-FIX4 | merged | `84a576750` | module `97ca11a` (one rebuild by the user); Replenishment as 57669's ticks with their threat, Silent Resolve by school, the aura casts' level bonus; `.simval threat`'s energize field, `threat.jsonl` re-recorded (175 records, 611 checks pass); goldens `8be984c35`: 27 suites (Elemental −0.52%, Frost mage TPS +0.33%) |
| Z5's live records | merged | `45ad0031e` | module `bcd70f7`, `bb2a21d`; the spell-mod sweep re-recorded on the regenerated list (34 new lines, 17 probes not compared), the Shadowfiend's swing and Fire Shield's misses recorded: both source-only fixes of this wave hold; goldens unchanged; `db.json` regenerated, unchanged |
| wave Z5 cross-review | direct | `a11b52bd7`, `78f24ac36` | module `1413cdb`; healing taken counts the highest bonus and the lowest penalty only, Fire Shield rolls spell hit, `TestSimvalFight` runs a pull or low-health cycle; a pet's Replenishment tick before its regen, uncontrollable guardians take no Replenishment, no tick event for a pet that isn't out; goldens `9e0b1d46c` (3 suites), `c840f5ae3` (9 suites, under 0.3% a row) |
| PAR-FU-8 | merged | `91e81e0bb` | module `43ac347`; Spirit Wolves re-read the shaman's haste every 2 s (`Pet.OwnerHasteTicksOnGuardian`); live: 1500 ms to 1162 ms at the 2 s mark after Bloodlust; goldens `71c772dc8`: Enhancement +1.93% (139.8 swings a wolf from 97.9) |
| PAR-FU-9 | merged | `74eb5e100` | module `91889e0`; Pin's ticks meet armor and Savage Rend's skip it, `glyph_of_backstab_ticks`, the seal DoT from strikes only with `SpellTweaks.Enable`, the stock Omen roll on Faerie Fire (Feral), Improved Devouring Plague's hasted recast, Titan's Grip's −10% with a shield; the review: Lasherweave's 2-piece proc came on every Faerie Fire (Feral); goldens `4ed7bc69b`: that set's row in the three feral suites (−0.1% to +0.9%) |
| PAR-FU-10 | merged | `c6f7cf096` | module `b40e659`; Pyroblast's DoT with Empowered Fire, Curse of Doom with Demonic Pact, Arcane Blast's stack cost, the arcane crit refund, Arcane Blast's buff (6 s, ended by an Arcane Barrage or Explosion cast); at the merge: MageFire's spell-mod lines and the MageArcane and WarlockDemonology fights re-recorded, the optimizer's pact test without `FullRaidBuffs`' own 500 pact, which hid the warlock's; goldens `97c31624a`: Arcane +3.72%, Fire +6.40%, FrostFire +7.60%, Demonology +2.49% |
| RI-5 | merged | `a762eabd7` | `GET /acoreRoster` on the sim server (`sim/web/acroster`) and the Raid tab's "Import from server"; live: 0.81 s, then 0.09 s, the JSON equal to acraid's but `exportedAt`; goldens unchanged; its prod steps wait for the user |
| wave Z6 cross-review | direct | `b8686583a` | module `8a6f13f` (needs a rebuild by the user); `--pprof` served the command line, `--acoreDsn` and its password included; Improved Devouring Plague's burst only when the dot lands; Ignite from a fire tick's crit without Living Bomb; Rupture's glyph code in `rupture.go`; the two new scripts in `TICK_PERIOD_SCRIPTS`; left open: a dot whose haste adds ticks can tick once past the server's count (EC-CORE-FIX4); goldens `c61cbfb77`: Shadow −0.008%, 48 rows, down to −0.5% |
| EC-CORE-FIX4 | merged | `18a41a330` | auras expire in time order, a player's counting from the world tick before its cast; dots stop at their tick total and tick in spell id order; whole weapon strikes, `PowerBonus(coefficient, power)`, `GainHealing`; the bleed bonus by `FlagBleed`; meta gems across an item swap; the review: Clearcasting spent by the cast that procced it (Balance −13 to −20% in places), three auras losing their last tick; `sim/optimizer`'s gap test on a pair that really differs (`ef4aa6953`); goldens `7bd973ac5`: all 37, Fire and FrostFire −0.45%, Arms −0.39%, Disc hps −1.0% |
| EC-PET-FIX3 | merged | `e5d38d932` | module `514ef31`; the Fire Elemental's and Mirror Images' AI event timers (live: 9.7 Novas started and 17.5 Blasts a life), focus, energy and MP5 on the pets' ticks, Improved Demonic Tactics every 10 s, Replenishment's ten lowest, guardians without a pet bar, no Bloodlust on guardians, the pets' health; goldens `d721a1ce9`: 32 suites, Enhancement +0.38%, Elemental's multi-target Fire Elemental rows −10 to −18%, mages −0.06 to −0.28%, BM +0.17% |
| EC-CLASS-FIX3 | merged | `45e118126` | module `17d703a`; item damage procs as server spells (Omen of Clarity rolls on them), Nature's Grace at a crit Wrath's launch (live 171 of 171), Blood Presence's heal, the death knight rotations, Chimera Shot - Serpent's sting percents, Hunting Party off Explosive Shot's ticks, `Target.mechanic_immune_mask`, an APL value for Curse of Doom's length; MageFire's sweep re-recorded; at the merge: `chimera_shot.go` whole at each step, a Nature's Grace test re-timed (`3c8423d2f`); goldens `36e0c387d`: 35 suites, Balance +1.2%, Frost DK +0.49% |
| EC-TOOLS | merged | `99a1e046a` | module `ceb154c`; `tools/apldbg`, `simval threat` (the fixture cutter), `PseudoStatBonusDefenseSkill` on the sheet, fights on the hub's outer floor in sight of the dummy's centre (DruidBalance re-recorded, Starfall compared); serverdata and `db.json` regenerated in `837f53c95`; goldens unchanged |
| wave Z7 cross-review | direct | `e84c1ee9b` | module `bcc58cf` (needs a rebuild by the user); the clock went back to an overdue aura's expiry on a returning pet; Replenishment lost a tick on Hunting Party's refresh; explosives as their use spells (Saronite Bomb always lands and never crits, the others 1.5× crits); Feral's Clearcasting check; `tools/apldbg` shares the DK suites' configs; the five untraced golden moves traced, none a bug; left open: a cast landing on an aura's last tick, the live 102.7 ms map update (Ignite's race), both EC-CORE-FIX5's; goldens `a88b63b7c`: Feral tank −0.34%, Retribution dtps −11.6%, three more within 0.3% |
| EC-CORE-FIX5 | merged | `ab4244fe6` | landings and held swings around a player's aura expiry, `ServerSettings.world_loop_ms` (10.27 ms a world tick, a 102.7 ms map update), periodic actions owned by a unit, time-based execute phases exact, whole rolls (rune weapon, Steady Shot, Sweeping Strikes' copy), meta gem crit multipliers across a swap; all 37 suites move (`0ce3fab71`). The period opened a channel deadlock (`Dot.TickOnce`), fixed after the merges |
| EC-PET-FIX4 | merged | `649f0d86b` | module `c013609`; the Fire Elemental takes Wrath of Air and Fire Nova follows cast speed (live 1904 ms), full-pool summons rank last for Replenishment, `Pet.Disable` drops the inherited stats of every pet, Bloodworm health; live: 12 Fire Elemental lives and 15 Mirror Image summons as `pets_casts.jsonl`, the silent image was the e2e spot; Elemental and Enhancement move (`6832ea6ac`). Its live stage ran twice: the first agent ended its turn under the 24 min run |
| EC-CLASS-FIX4 | merged | `fff0b3742` | module `1bc3f02`; multi-target Starfall, Omen of Clarity on Barkskin, Innervate and Rebirth, Shard of the Gods by the server's script table, Bryntroll crit capable, `Target.no_xp`, Death Strike's and Death Pact's heals, `blood_pesti_aoe`; live: Curse of Doom agrees, the warrior sweeps and the Balance fight re-recorded; six suites move (`498b84440`) |
| BIS-TANK-MAGIC | merged | `955ed07f1` | the optimizer's tank boss casts (`OptimizerTankBossID`), Kel'Thuzad 25 at phase 1, healing pinned to the worn gear, survival in thirds with chance of death, a 262 melee-hit floor for taunts; no golden moves |
| channel hand-off | direct | `32ca3596c` | the 10.27 ms tick let a GCD end between a hasted channel's last tick and its aura's end, and the rotation never woke again (TestArcane's Ephemeral Snowflake row -31.7%, TestDisc's Regalia of Faith row -29.6%); the hand-off is the channel dot's `OnExpire` now; goldens `7c3c0ac78` |
| wave Z8 cross-review | direct | `7c5f16c23` | module `0c4d80f`; the optimizer's boss restarts its swing on five casts (`resetsSwing`), Algalon without the dual wield miss, `noParryHaste` per boss; Flame Shock's ticks under the Frost Witch 4-piece (`Dot.AddRemaining`); a creature's swing an update short after its hardcast lands; the Shiny Shard's proc used up by heals; Envenom's float32 order; taunts found to roll spell hit, the floor renamed "hit"; goldens `0359396ba` |
| EC-CORE-FIX6 | merged | `d8c728fa1` | module `0096c2f`; map updates vary in length (`ServerSettings.map_update_jitter_ms`, 10.46 ms a world tick and 6 ms of jitter, a 104.6 ms update on average), Ignite off an instant cast, the server's order of swings, landings and aura ticks on a shared update, damage-based execute phases on the target's update, `Aura.AddDuration`, healing taken as its own term, the AoE cap as `Spell.AoECapUnits`, the Retribution replay's cast clocks; live: five more Fire fights, uneven world ticks found; all 37 suites move (`c8edf210c`) |
| EC-PET-FIX5 | merged | `7340812b4` | module `32c9c21`; Wrath of Air on every pet but the haste carriers, a timed guardian unsummoned behind its last update, a Mirror Image's missile lost at the unsummon, the Val'kyr's Smites on its attack timer without Bloodlust; the Rune Weapon's swings found to be copies of the knight's (not fixed); 16 suites move (`842aac3d3`) |
| EC-CLASS-FIX5 | merged | `1bebb6396` | module `6091c89`; Omen of Clarity on heals, item heals under their server spells, Hurricane's attack slow (a boss half the time), Bryntroll's heal without crits, Hamstring and Slow, `blood_pesti_aoe`'s Blood Tap condition, Shard of the Gods' 50 s cooldown; item and rotation rows of 35 suites move (`2f308cb20`); `db.json` gains Hamstring's icon (`8576bb383`) |
| update-grid fixes | direct | `dc16890dc`, `5342e4b5d` | two places built on the fixed grid that the varying one broke after the merges: the Val'kyr's Smite test (pinned with `core.OnRegularGrid`) and Hurricane's `nextStormPass` (now the first map update 500 ms or more after the last pass); no golden moves |
| wave Z9 cross-review | direct | `f5ace1d3e` | module `037d006`; the pets' timers follow updates of varying length, `Aura.Activate` refuses a temporary aura on a pet that isn't out (Cobra Strikes and Prayer of Mending's bounce skip it), `Encounter.AOECapMultiplier`, `SpellResult.FromInstantCast` and `SlowAttackAuraTag` removed; 21 suites move under 0.02% on average (`a0d44a6e4`); guides `248c8e0f6` |
| BIS-TANK-PICKS | merged | `02ab825c4` | a warning for a tank without its taunt glyph, chance of death paired per iteration (`UnitMetrics.iteration_deaths`), Halion's Twilight Precision (`Target.enemy_dodge_multiplier`), Algalon's Quantum Strike, Soul Reaper's tick and haste as a follow-up of the cast, the measurement tests on the requests the page posts (the old harness simmed a tank that only auto-attacked); the picks for phases 1 to 5. Merged with one Verify point unmet, the user's call: four runs drop the death term (both tanks never die on Kel'Thuzad and always on the Lich King, where no loadout survives), and on Halion its weight is noise; no golden moves |
| tank boss on the varying update | direct | `749264975`, `3f054f011` | after the merge: a cast with a cast time takes the update that ended off the restarted swing (`castEnd - ServerTickBefore(castEnd)`, the cross-review's note), and `TestTankBossFollowUpTicksOnceAndHastesTheBoss` counts against the swing gap the log shows (the raid's 20% attack slow; it had passed by 30 ms); no golden moves |
| EC-CORE-FIX7 | merged | `b1084dacb` | module `4a1880c`; the long world tick (`ServerSettings.world_long_tick_ms`, 40 ms, with 10.44 ms a tick and 5 ms of jitter, a 104.4 ms update on average), the grid's lookups as a table, a missile's flight less the caster's 1.5 yd, a heal's taken term with the target's own spell mods and on more heals, a boss's instant cast after the ticks on it; the Ignite amount lead isn't a sim gap; live: the swing after a hardcast agrees (20.4 ms for the sim's 21.6), nine Fire recordings; all 37 suites move (`017cd8db4`) |
| EC-CLASS-FIX6 | merged | `f720f9a7c` | module `86f62a3` (C++: needs a rebuild by the user); a miss costs `irand(0, cost / 4)` of rage or energy (live: 12.43 tenths a Hamstring for 12.5, Quick Recovery 20.07 for 20), area spells keep the full cost, Shattering Throw and Shiv refund, the ghoul's Claw pays in full, `blood_pesti_aoe`'s Blood Tap in the last minute only, the spell-mod sweep with Slow, Hamstring and Bloodrage; no `SPELL_ATTR2_CANT_CRIT` gap in 26 spells, no persistent area aura gap beyond Hurricane; 11 suites move (`fde54242e`) |
| EC-TOOLS2 | merged | `62de6d370` | module `80d864c`; a bag weapon applies only the enchants that follow a swap, icon rows for the explosives' spells, the fight trim without other creatures' deaths, critters cleared before a fight, DruidBalancePhase3 recorded again with Starfall (73 checks); `db.json` and serverdata regenerated after the merges, unchanged; no golden moves |
| BIS-TANK-SWAP | merged | `b0f8b67b8` | the tank boss leaves the modelled tank between Soul Reaper casts, a boss's rolled spells miss 1%, death chance in two passes behind a 10 se bar; the death term drops only where the first pick dies in 0 or 100% (both tanks at P1, Bulwark at P4), a second search on three runs; the Lich King still kills (Bulwark 99.94%, Felesta 79%); the follow-up tick test's bound for the long tick `92b1b1aa4`; no golden moves |
| wave Z10 cross-review | direct | `5098e3521` | Infest is cast on the boss itself, so it reaches the tank he has left (`Raidwide`; the swap skipped 7 of 13 in 300 s); a bag weapon with Deathfrost or Razorice lost the enchant; `TotalSims` counted the first pass twice; two tests for the grid's table; the module's C++ compiles and its hooks are thread safe; `TestEcClass6RageMissCost` passes live; no golden moves; guides `c062df2b6` (the live-server checks moved to `server-validation.md`) |
| BIS-TANK-SWAP's phase 4 picks | direct | `51f26ca4b` | rerun on `5098e3521`, Infest on every cast: Bulwark's first pick dies in 99.75% at 2.6 se, so the term stays out; Felesta's in 87% at 12 se, a second search, 79%. Half the fights are survived at about 79,000 and 66,000 health, for 50,831 and 53,368 on the picks |
| EC-CORE-FIX8 | merged | `28f3641e9` | module `b80fd2f`; Empowered Renew takes the target's healing taken twice (Strength of Wrynn's once), a pet target's owner mods, a guardian's 1.88 coefficient, Ancestral Awakening a truncated 30% without caster modifiers (6 of 6 live), the long tick's spread (`world_long_tick_jitter_ms`, 39.5 ± 6.5 ms), a caster's reach 1.95 under Bloodlust and Heroism (the Pyroblast lead), dots re-arm their tick action; Ignite's 1 isn't a gap (39 of 39); the period still unsettled (loaded host); all 37 suites move, no average dps or hps 0.1% (`f45dcfb8d`) |
| EC-PET-FIX6 | merged | `54ebe668f` | module `8ad24da`; the Rune Weapon copies the knight's landed white swings, Mirror Image's chase stop and Fire Blast range (the dummy's reach is 2.5), the Val'kyr's attack time under melee haste (live 17 Smites under 8515), Abacus and Chain Heal skip an away pet; TestEcClass6SummonTrace unsettled on server stalls; TestBlood -2.0%, TestBloodTank -3.5%, the mage suites to -0.2% (`c9e05c544`) |
| EC-CLASS-FIX7 | merged | `25b8ce09b` | module `f235e68`; Swipe (Cat) refunds on a miss (live 17 misses, mean 5.59), Shard of the Gods on any landed cast, static enchant effects follow an item swap, the spelldump with `critCapable` (109 CANT_CRIT spells) read by `critcap.go`; Wrynn's Death Strike test retries dodges; Omen off a Rebirth, Bryntroll and Nature's Grace per target match live; no golden moves |
| EC-TOOLS3 | merged | `2d6894c17` | module `07f6538`; fights against XT-005s that swing back; a Lacerate tick before the swing on every shared update, Execute only after the update under 20%, both as the sim has them; no C++ (the packets place the crossing); the tests' dummies on the fight floor (all pass but `TestParfu10ArcaneMana`, kept at the entrance); DruidBalance re-trimmed; serverdata regenerated after the merges, unchanged; no golden moves |
| wave Z11 cross-review | direct | `64dd56964` | module `3d0c771`; the glyphed Water Elemental keeps the pet's heal coefficient (`isGuardian` reads `SummonedAsPet`), Strength of Wrynn off heals that ignore caster modifiers, the Rune Weapon's attack power and crit follow the knight (TestBlood -0.2%, promoted in the commit), the follow-up tick test's bound for a 59 ms longest tick, `fakeEvaluator` thread safe, `.additem` by the bot's name at seven sites, `TestParfu10ArcaneMana` waits for its `.aura`s and stands on the floor; Rune Weapon threat left to Z12; guides `7e398cbe2` (items split from server-parity into `items.md`) |
| EC-CORE-FIX9 | merged | `38b99df19` | a hot's healing done percents (aura 136) per tick after its whole amount, item hots too; Earth Shield's charge takes Purification; a target's combat reach (`Target.combat_reach`, 2.5) that Mirror Image reads; the instant missile lead isn't a gap; live: 51 Fire fights, period 104.35 ms (the default stands), the races agree at each fight's own period, the long tick's defaults stand; TestDisc +0.1%, Healing Grace +0.34% (`2109b629c`) |
| EC-PET-FIX7 | merged | `66c1b0ed4` | module `771b8e8`; the Rune Weapon strikes with the knight's weapon and live percents, its threat redirect never runs (live: the knight's threat 2267.2 against 2267.2), the knight's reach 0.01 after a copy; the Imp, Water Elemental and Gargoyle cast from their spots; Bloodlust's scale on the haste carriers; TestEcClass6SummonTrace passes; TestBlood -0.3%, BloodAggro -0.4%, Frost and Destruction under 0.06% (`4de18a0c1`) |
| EC-CLASS-FIX8 | merged | `6dadd9b4f` | Chain Heal jumps only to hurt units (Healing Grace -53%: no one is hurt in the suite), Echoes of Light on the lowest health, Shard of the Gods' landings, racial expertise follows a swap, hunter shots need a ranged weapon; Ardent Defender as the server's absorb, bonus health off on expiry, Improved Death Strike 25/50%, Last Stand's cooldown, Judgement of Light's heal, Lay on Hands at 25% in the Prot Paladin APL, the Feral Tank's real rotation; BloodTank tps -0.09% (`14e0e0569`) |
| BIS-TANK-HEALTH | merged | `d64bd03fc` | the health margin (half the survival share), time to live as the tiebreak, the gem-swap check on every run, resistance worth nothing to a tank, defensives at 35%, a NaN guard; no golden moves |
| wave Z12 cross-review | direct | `f75c3a14a` | Improved Water Shield's roll (Healing Grace -6.6% more), the knight's 67 threat a dodge or parry (56817) and a school-0 spell without threat auras (BloodTank tps +0.15%), the T10 hot a third, gnome Mirror Images at 1.5, bonus health running out in the margin, Judgement of Light one row per attacker, Arcane Torrent and the Rune Weapon's cast land for the Shard (`8a9fd80e8`); guides `aad372117` |
| BIS-TANK-HEALTH's picks | direct | `dc36c48f2` | both tanks P1 to P5, defensives at 0.35: surviving picks gem far more Stamina (Bulwark P3 20 of 21, Felesta P5 22 of 23), P1 still 3 (the gem check never tries it), the Lich King kills Bulwark every time |
| BIS-GEM-SIM | merged | `87d1d8acd` | the gem check sims a socket of each gem stat at the pick and regems at those prices, again after each socketed adoption; a twin needs accepts; twins deduped; a NaN curve knot dropped; captures keep warm starts; P1 Stamina: Bulwark 10 of 13, Felesta 11 of 11; Angry P3 +2.6% DPS; no golden moves |
| EC-CORE-FIX10 | merged | `0a1546aaa` | a player's missile lands on his world tick, a tick later when launched in his update or off a landing; Earth Shield's charge whole at each step; Glyph of Prayer of Healing's hot off the heal; 25 suites move, Average-Default at most +0.14% (Fire, Ignite's rollover) (`d6a5d601b`) |
| EC-PET-FIX8 | merged | `0d26ed4fa` | module `f44aae2`; the Rune Weapon copies only landed hits, once per target, no area spells; strike copies take Rage of Rivendare, Tundra Stalker and Impurity, magic copies none of the knight's percents; a hunter pet spits from R + 1.5; caster pets' spots and Death Coil's flight agree live; Blood -0.57% (`blood_pesti_aoe` to -8%), BloodTank -0.29% (`f0263c70a`) |
| EC-CLASS-FIX9 | merged | `f0c3fab1a` | Rune Strike's 10 s window, kept on a miss; Divinity; Chain Heal and the Abacus skip the dead; Icebound Fortitude at 100% or more zeroes hits; the paladin talent and spell-mod paths re-recorded live, PaladinRetribution's drop gone; BloodTank +0.19% (`e6449a2d6`) |
| EC-TOOLS4 | merged | `ad72aed38` | int-check lints uncommitted, untracked and renamed files; a Combat Reach uitest; the `.additem` audit (live) found no record taken without its item; no golden moves |
| wave Z13 cross-review | direct | `12cb185d0` | a hardcast completes ahead of a landing on its tick (13 suites, at most -0.023%), Penance's damage ticks fly, the Gargoyle's 0.2 yd nudge, `drw_pesti_apply` deprecated and unused, the `replayUncut` guard; goldens `90ca43251`, module `96b433f` |
| EC-UPSTREAM | merged | `9aa9cbfb6` | the spelldump recaptured on [ac] `62fb09c68` and serverdata regenerated (nothing moved); Threat of Thassarian doubles a DK's off-hand fixed bonus, the off-hand Plague Strike is 66216; the exclusive-aura tie keeps the longer full duration; Combustion stacks next tick, cap 10; Elune's Wrath goes with its Starfire; Frost DK logs re-recorded live; Frost +2.35%, FrostUH +2.18% (`f6f3b6ccd`) |
| EC-CORE-FIX11 | merged | `7e4de5a8a` | module `edffa4d`; pet and totem missiles land on the map update, one caster's same-update landings by go + flight; Penance a tick after the press, heal bolts fly (live agrees); Earth Shield crits; Disc hps -0.22%, 9 suites within 0.01% (`0211df612`) |
| EC-PET-FIX9 | merged | `bb5ae713a` | module `9ffc352`; the Rune Weapon skips a killing blow, copies Obliterate and Mind Freeze, magic copies skip the versus bonus; a hunter pet's reach is 1.5 × its family's scale (live agrees); no golden moves |
| EC-CLASS-FIX10 | merged | `7c776fbce` | Rune Strike's queue cleared at the swing and on reset; Heart Strike takes RoR and Tundra Stalker, which count the weapon's diseases; heals skip the dead, Prayer of Mending jumps to the most missing health; BloodTank -0.009% (`4a46774ef`; `d4f566c45` removed a helper both DK items added) |
| wave Z14 cross-review | direct | `b4a7f73de` | the haste ceiling a hard rule (`RuleCeiling`); Obliterate takes its diseases and rolls Annihilation only on a hit, before RoR and TS read them; extra attacks never take a queued strike; Combustion's stack after a same-tick hardcast; Rune Strike's 20 runic power, Mind Freeze's hit roll, the weapon's copies without glyph or T8, Poison Spit's tick on apply; Blood -0.20%, Fury SwordSpec +0.58% (`098d90ece`) |
| EC-CORE-FIX12 | merged | `47c137b92` | extra attacks swing on the next update behind the server's proc gate; Ancestral Awakening heals the lowest health percent, 10% a rank; helpful casts skip the dead; a creature's landings ahead of its own swing; Penance's cost and cooldown on the press's tick; Fury SwordSpec +0.33%, Restoration HealingGrace tps -1.66% (`b60239201`) |
| EC-PET-FIX10 | merged | `9bf80abc7` | the Rune Weapon copies Mark of Blood, replacing the knight's and gone with the weapon; the mark heals 4% and books its self-heal threat; heals reach pets by the server's target checks; the hunter pet's stop spot has no rule (navmesh); BloodTank one row tps +0.03% (`41bfa8211`) |
| EC-CLASS-FIX11 | merged | `b36186739` | module `a131385`; Threat of Thassarian's off-hand strike after Rime and Blood Plague; Tundra Stalker 2/3 skip Blood Plague and count the raid's Frost Fever; Elune's Wrath agrees live; Frost -0.12%, FrostUH -0.21% (`1cebe702f`) |
| EC-TOOLS5 | merged | `bb1e339a8` | module `0dca206` (C++, live from the 2026-10-19 16:23 image another session built); the Combat Reach picker out of the threat section; spell-mod fixtures regenerated and re-swept; `.simval damage` doubles a DK's off-hand fixed bonus, two 66974 records; no golden moves |
| wave Z15 cross-review | direct | `28e0a197d` | Hack and Slash and Reckoning queue their extras (no ICD; 4 charges); Ancestral Awakening skips uncontrollable guardians; Mark of Blood's charges only on damage; Obliterate's consume takes the Frost Fever slow; the 66216 alias, the 66974 keys; Protection dtps +0.85% (`d136c8d0f`), module `13586b3` |
| CAP-TAB | merged | `0874270cc` | the Caps & Priority tab: caps as gear rating per hand (`sim/statcaps`, which the optimizer's caps now run), shipped stat values per phase (`assets/statweights/`, published by the BiS chain), reforge suggestions, live values at the player's gear (`sim/statslopes`, which `tools/statweights` now runs); no golden moves |
| CAP-ROSTER | merged | `1a0e86a8a` | the spec pages' AzerothCore importer fetches the roster on open, preselects and remembers the raider, sets Heroic Presence from the raider's party; no golden moves |
| wave Z16 cross-review | direct | `3ac4089c5` | Arms' ArP cap counts Battle Stance (1064); a healer test that couldn't fail; the RPCs side by side under `-race`; no golden moves |
| CAP-FLOORS | merged | `f09e25c0d`, `22822103e` | reforge suggestions never drop a met hit, spell hit or expertise cap nor deepen a short one, and skip swaps under 5% of what they give up; no golden moves |
| CAP-SERVER | merged | `d7df90071`; mod-reforging `c092fd3` | "Apply reforges on server…" sends `.reforge apply` over SOAP (on `192.168.49.35` and `127.0.0.1` only) for core-raid characters; live round trip on offline Angry; no golden moves |
| wave Z17 cross-review | direct | `5745376cf`; mod-reforging `c9b887a` | the online path writes its row at once instead of two async writes; the dialog never strips a reforge the sim can't read; single Apply disabled where only Apply all keeps a cap; dev servers send no GM commands unless `WOTLK_DEV_SOAP_URL` is set; no golden moves |
| EC-UPSTREAM2 | merged | `91645f9e0` | the server's upstream merge `ea83cc94b`: no 200 ms swing push, the off hand sits out the main hand's update, the stagger on a new attack only; Meteorite Crystal's stacks, Borrowed Time's chained ranks, a trap laid before the pull arms at once; spelldump and the eight dual-wield fight logs recaptured live; Assassination +3.95%, Combat +3.28%, Subtlety +1.60%, Fury -1.29%, Enhancement, the DKs and Disc within 0.1%, four suites' AllItems rows up to +2.24% (`9fbe5c9a4`) |
| wave Z17b cross-review | direct | `dc9cb2af1` | Borrowed Time's charge before the effects (Hymn of Hope unhasted, Inner Focus takes it), Meteorite on casts outside `OnCastComplete`, the trap arming at its first update; TestDisc one row (`1269d7464`) |
| BIS-TANK-ICC | direct | `37677896d`, presets on `e7aca8432` | Icecrown's +30% buff in the P4 tank fight (`TankBoss.icecrownBuff`, heals ×1.3), the three two-hand runes gated; the five tanks' presets P1 to P5 (Blood on a two-hander, Frost on Nerubian Carapace); every P4 pick still dies mostly (Blood 72%); no golden moves |
| BIS-TANK-RESCALE | direct | `d9e44f7dd`, presets `259fd5feb` | a tank run measures its objective again at the first search's pick and searches again, scored on the pick's scale, when death chance comes back or the balance between terms moves over 15% (`scaleShift`); DPS, HPS and raid runs unchanged; downstream the five tanks' presets and stat values, Bulwark's and Felesta's tooltip data; no golden moves |
| EC-UPSTREAM3 | merged | `4e325b36d` | the server's upstream merge `b116692d3` (727721cf8): boss crit suppression 4.8% (0.12% a defense point, +3% from 15), 2.1% off harmful spells' crit at +3, glancing 24% from the creature's level with its own 20 to 30% roll per glance; spelldump, spell groups, the simval records and two fight logs recaptured live; 33 of 37 suites lose 1.0 to 4.6% (ProtectionWarrior -4.58%, Fury -3.75%, Smite -1.00%), healing suites unchanged (`6409aab80`) |
| wave Z17c cross-review | direct | `ebc796343` | the spell crit cut follows the spell that deals the damage (Explosive Trap, Penance), the glance checks fail a sim that never glances at the creature's level, the UI's melee crit cap at 4.8% and 24%; the hunter suites within 0.011% (`f9a2a4105`) |
| EC-UPSTREAM4 | merged | `e33520bfc` | the server's upstream merge `e98ba65bc`: Sword Specialization and Sudden Death proc only off main-hand weapon abilities, Pestilence's refresh re-takes the disease tick's attack power, the Raise Dead guardian lost its owner stats and haste copy while the Master of Ghouls pet takes direct haste, Life Tap and Seal of Righteousness round, Retribution Aura can't miss; spelldump, simval records, strikes and three DK fight logs recaptured live; 12 of 37 suites move (Blood -4.15%, BloodTank -2.33%, Unholy +0.95%, Frost -0.58%, the rest within 0.6%) (`5e80cb0fb`) |
| wave Z17d cross-review | direct | `608e5b3f3` | Pestilence's refresh puts the disease's max duration back to the base (Glyph of Scourge Strike's extensions lost) and re-reads haste for the tick interval; the Seal of Righteousness test pins the spell power floor; TestBlood -3.12%, TestFrostUH -5.20% (`163ec2338`) |
| EC-CLASS-FIX13 | merged | `f0f7f0526` | the warrior T10 4pc rolls its 20% on every Sudden Death or Bloodsurge proc and gives the 1 s GCD for two casts in 15 s (71069, 71072), as `spell_warr_extra_proc`; only the two Ymirjar item-set rows move (Fury +0.18%, Arms -0.01%) (`8fbc80014`) |


Later WIs are added as their wave starts.

## User actions

- Worth a click-through when convenient: the optimizer tab's tank controls on a tank spec (the
  survival/threat slider, the crit-immunity box, the racial select). No agent can judge those, and
  BIS-ui-tab's own click-through found three real bugs.
