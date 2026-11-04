# simval

Compares this sim with the live AzerothCore server: the `.simval` recordings
[mod-sim-validation](../../docs/guide/azerothcore-server.md) writes, and the raw combat logs
mod-chronicle writes for a real fight.

```bash
tools/acore/dock.sh run ./tools/simval                             # replay the live recording
tools/acore/dock.sh run ./tools/simval -records /wotlk/sim/core/testdata/simval/simval.jsonl
tools/acore/dock.sh run ./tools/simval chronicle -v -sim 8123 <log>
DBC_DIR=<live DBC copy> tools/acore/dock.sh run --tags=with_db ./tools/simval rrsim -seconds 300.8 <setup.txt>
```

## Replay (no subcommand)

Rebuilds each record's combat table from the two unit snapshots and compares it with the one the
server derived, so a mismatch points at the sim's formula rather than at noise. Tolerances: ±1 bp on a
computed chance, |z| ≤ 5 on a rolled rate, ±0.1% on a multiplier. It exits non-zero on any failure.

| Flag | Default |
|---|---|
| `-records` | `/ac/env/dist/logs/simval/simval.jsonl`, the live worldserver's |
| `-fixture` | also copy the records to `sim/core/testdata/simval/` |
| `-v` | print passing checks too |

Commands covered: `melee`, `taken`, `yellow`, `spell`, `armor`, `info`, `procs`; `damage`, `timing` and `threat` have their own tests ([Damage probe](#damage-probe), [Timing probe](#timing-probe), [Threat probe](#threat-probe)).

`yellow` and `spell` follow the server's own rules:
- The hit table's attack type comes from the spell's `dmgClass` (ranged, else main hand). It must match the
  server's `derived.yellow.attackType`, except under `ALWAYS_HIT`, where the server never picks one.
- A ranged class spell that isn't a ranged weapon spell (Judgement of Wisdom) rolls with level*5 skill
  whatever's equipped (`Unit::MeleeSpellHitResult`). `rangedWeaponSpell` reads `SpellInfo::IsRangedWeaponSpell`
  off serverdata, minus the equipped item mask serverdata lacks; `TestRangedWeaponSpellMatchesTheSpelldump`
  checks it against the spelldump. An id missing from serverdata counts as a ranged weapon spell.
- Crit suppression is expected only from crit-capable spells (`critcap.go`: the spelldump's `critCapable`,
  false for a `CANT_CRIT` spell too); a spell that can't crit has none. An id missing from the spelldump
  is assumed capable and gets a row in the fixture README. A magic class spell (`dmgClass` 1) is held to the
  level cut instead: none when positive or on a player, else `SpellCritSuppressionPct`.
- Partial block is expected for every weapon class spell without `NO_ACTIVE_DEFENSE` or
  `ALWAYS_HIT`, from the front, whatever its school; only physical spells roll it.
- A positive spell at the dummies (faction 7, not hostile, so `Unit::SpellHitResult` never rolls it) has its
  miss threshold checked, but not a rolled miss rate.
- `SPELL_ATTR3_ALWAYS_HIT` and a binary spell's lack of partial resists are modeled.

`info` only rebuilds a `naked()` player: no weapon, no rating beyond defense, dodge, parry and armor
penetration, and no timed aura besides the base stats test's rating auras and raid buffs. A passive aura
added by hand, such as a talent, isn't detected.

`melee` of a naked player, bare-handed or with only a main-hand weapon, also compares `meanDamage` per outcome
(normal, crit, glancing, block) with the sim's attack power, armor after the attacker's armor penetration
(rating plus auras such as Battle Stance's 10%, as in `armor`), glancing, crit and block value, over the
server's integer rolls (the range truncates, armor rounds up, a glance takes each percent of its range once),
within |z| ≤ 5. The record carries the weapon's range and speed; an armed swing whose attack power differs from
the bare sim character's (a weapon with stats) is skipped. A weapon enchant's flat damage isn't in the record. `taken` isn't compared.

`TestFixtureHasEveryE2ERecord` fails when the fixture lacks a record a full e2e run produces, unless the record
is dropped with a row in the fixture README.

`procs` checks the generated `spell_proc` rows field for field against the live entry, then checks
`core.ServerProcFor` and the PPM basis against the chance the server computed per attack type. Auras
outside `sim/core/serverdata` are skipped — the tables only cover the spells the sim names, so the
committed replay fixture exercises none of them. `testdata/procs.jsonl` is a separate capture that
does: Judgement of Wisdom (15 PPM), Hand of Justice (1 PPM with `REDUCE_PROC_60`), probed for
Frostbolt, Heroic Strike and Steady Shot, which pick a different PPM basis each. Recapture it with
`e2e/run.sh TestSimvalProcPPM` while streaming `simval.jsonl` out of the worldserver.

## Damage probe

`TestDamageRecords` replays `sim/core/testdata/simval/damage.jsonl`, a capture of mod-sim-validation's
`TestSimvalDamage` (`.simval damage`), on every `go test`; it skips without the file.
`TestDamageFixtureHasEveryProbe` fails when a probe's bare or talented record is missing and not in
`droppedDamageRecords`. `CheckRecord` ignores `damage` records, so a `simval.jsonl` recapture holding them still
passes; move them to `damage.jsonl`. Recapture it like `simval.jsonl`
([server validation](../../docs/guide/server-validation.md#live-e2e)), running only `run.sh TestSimvalDamage` and keeping
its `damage` lines.

Per unshaped record (`damage.go`):
- The character is the record's class and race. Talent rank and glyph auras become talents and glyphs (from
  `ui/core/talents/trees` and `db.json`); other auras the sim registers by id (a presence, a stance) are put on.
  The test's power auras are skipped: the record's `spellPower` and `attackPower` are set as the sim's stats,
  attack power first (Sheath of Light adds spell power off it).
- The spec is the class's `spec`, else an `otherSpecs` entry that registers the spell (`basestats.go`), retried
  with the teaching talent for `talentTaughtSpells` (Black Arrow).
- The target takes the dummy's level, creature type and armor.
- Each probed effect matches the sim's `Direct` or dot `Tick` by effect index and spell id (its own or
  `FromSpellID`). The sim's own code runs with that base pinned to the record's: `ApplyEffects` with a forced
  hit, no crit and no resists, read at calculation through the target's damage taken hook; a dot is applied,
  then one snapshot tick computed. A `probedBeforeOwnAura` dot (Serpent Sting) is cancelled before its tick: the
  server works it out before the dot's own aura, and with it Noxious Stings, is on the target.
- Checks: declared base (skipped when it comes from another spell, e.g. Death Coil's), SP coefficient (±5e-4),
  `taken` at both roll ends, and the crit multiplier where both sides crit (server: a crit-capable spell, or a
  tick unless `CANT_CRIT`; sim: dots only with ticks that crit). The sim may sit 0.1% or 1 point from the
  server either way (`amountTolerance`): it truncates where the server does, each SP or AP bonus included. A
  failing amount lists sim-only auras and server auras the sim lacks.

Pets (the strikes replay takes them) and non-80 characters fail. Shaped records give no checks.

`TestStrikesRecords` replays `strikes.jsonl`, `TestSimvalStrikes`' capture (run by name, keep all its lines: the
test log's `RECORD` lines, since the run removes them from `simval.jsonl` at cleanup), plus
`TestEcTools5OffHandObliterate`'s two 66974 records, which a re-record must keep (`strikesOtherProbes`);
`TestStrikesFixtureHasEveryProbe` fails when a probe is missing and not in `droppedStrikesRecords`. A failing
check in `knownStrikesMismatches` is let through; an entry nothing fails is stale. Per record (`damage.go`):
- Strike (`weapon` part, unshaped): the character as above, wearing the record's weapons, retried with the
  teaching talent (`strikeTaughtSpells`) and the tank specs; a spec whose weapons can't swing is skipped. The
  sim spell is the one whose `Direct` sits on a weapon effect, by id or `FromSpellID`. Each weapon is pinned
  to one end of its range, `Direct`'s fixed bonus and `WeaponPct` to the record's, the hand's attack power to
  `weapon.attackPower`, then `ApplyEffects` with a forced hit and no crit, read at calculation. `strikeProbeStates` sets
  what the probe assumes (Seal of Vengeance at 5 stacks). Checks: `fixed`, `percent` (`percent max` when the
  ends differ), `min` and `max` (`taken` at each end, within `amountTolerance`: the sim truncates weapon
  damage, fixed bonus, percent, done and taken as the server does), `crit` when the spell is crit capable.
- Pet or guardian (`owner`): the owner's class in `simPets`' spec (with the talent or options giving the pet),
  its stats and hit pinned to the `owner` snapshot, then the pet summoned and its auras put on. `damage` compares
  as above with the pet's power pinned, or as a strike; a direct effect the sim deals from its aura's ticks (the
  Infernal's Immolation) is one forced tick. `info`: base stats vs `createStats`, stats, attack and spell
  power, armor, spell crit vs `baseSpellCrit` (a sim pet with mana), melee and spell hit, expertise, the main
  hand's weapon range and attack time (`not compared` for `petsThatNeverSwing`), one regen tick (focus, and the
  energy the sim keeps as focus, by amount and interval; mana at the record's intellect and spirit).
- Buffed pet `info` (its owner carries the pet's `strikesPetBuffs`; the Infernal's: Strength of Earth, Devotion Aura,
  Flametongue Totem, Battle Shout): what they added since the pet's last bare `info` against what the same raid buffs
  add to the sim pet, within 2 per stat. Both sim pets scale off the bare record's owner: the Infernal's scaling auras
  take the owner's stats once, at the summon. `strikesUnrecorded` lists probes the fixture predates;
  `TestStrikesFixtureHasEveryProbe` lets them be missing and fails once one is recorded.
- `timing` (Ghoul Frenzy): the timing replay, with `strikesTimingTaught`'s talent.

`TestPetsRecords` replays `pets.jsonl`, `TestPetfixRecords`' capture (run by name, streamed like the others): the
Greater Fire Elemental, a Mirror Image, an Imp, a Water Elemental and a Shadowfiend. `TestPetsFixtureHasEveryProbe` lists the
probes (`petsProbes`), each keyed by the `petsProbeAuras` aura on the pet too (a second `melee` under
Shadowcrawl). Per record (`pets.go`), on the pet built as for strikes:
- `info`: the strikes checks, plus max health (without the sim's Blood Pact when the record's Imp has none) and
  max mana.
- `damage`: as a strikes pet's. The sim deals every Mirror Image's hit as one, each image's whole on its own,
  so the record's amounts compare with one image's.
- `spell`: the sim spell's crit chance and miss against the dummy vs the derived table, and the server's rolled
  crits vs the sim's chance.
- `melee`: the pet's white table vs the derived one (with the record's facing), rolled crits, the mean plain swing
  before block and resists (weapon pinned to each end, within 5 standard errors + 2), and the resisted share.
- `timing`: cast speed, cast time, cost, GCD. A creature's record has no cooldown.

`TestPetsCastsRecords` replays `pets_casts.jsonl` (`pets_casts.go`): the `PETFIX_CASTS` lines of
`TestPetfixFireElementalCasts` and the `PETFIX_IMAGES` lines of `TestPetfixMirrorImageCasts`,
`TestPetfixFarMirrorImageCasts` and `TestPetfixMirrorImageLastFrostbolt`, cut from the run's log
with `grep -o 'PETFIX_CASTS {.*'` and `'PETFIX_IMAGES {.*'`, the prefix dropped. Times are packet arrivals, so every
bound has 250 ms of jitter, a 110 ms update and 0.5% of drift on it (`petsCastsSlack`).
- Elemental lives against 600 of the sim's: landed Novas, Blasts and swings a life within 5 standard errors of the
  recorded mean; the first Blast, Blast gaps and landed Nova gaps inside the sim's span; each landed Nova the sim's
  cast time after a start, each broken one on a Blast, each swing one attack time after the swing or cast before it.
- Each image against the sim's images summoned with the record's lead and opener: Frostbolts and Fire Blasts cast
  for cast, timed from the pull (from the summon into a fight). A cast within 0.5 s of the image's death may be
  missing on either side, named in the check's detail: it rides on the update period. Three images a summon.
- Each recorded Frostbolt that went off and wasn't missed against the sim's lost-missile rule (`Pet.MissileLost`),
  for a record with `mageYards`: the sim's flight from the image's own `yards`, the sim's
  corpse going 29988 ms after the summon's update. It has to hit when its flight ends before that and never when
  after; within one 110 ms update of it either is taken.
- Fire Blast openers among the images ahead of the pull against CasterAI's even pick.

`TestPetsCastsReplayCatchesAWrongRecord` moves one recorded thing a case.

## Timing probe

`TestTimingRecords` replays `sim/core/testdata/simval/timing.jsonl`, a capture of mod-sim-validation's
`TestSimvalTiming` (`.simval timing`, plus each bot's two `info` records for regen), on every `go test`; it skips
without the file. `TestTimingFixtureHasEveryProbe` fails when a probe's bare, talent or Bloodlust record (a
`timingFinishers` one's at each of 1 to 5 combo points) is missing and in neither `droppedTimingRecords` nor
`timingRecapture`, or `timingRecapture` lists a finisher the capture has. Capture it by running only
`run.sh TestSimvalTiming`, which the default run leaves out ([server validation](../../docs/guide/server-validation.md#live-e2e)).
`CheckRecord` ignores `timing` records anyway, but the bots' `info` lines look like the base stats bots'.

Per record (`timing.go`):
- The character is `damage.go`'s (class, race, talent and glyph auras), plus Bloodlust registered when the record
  has it: its aura carries a tag, so auras are matched by spell id alone. The spec is found as for `damage`, then
  `timingExtraSpecs`, with `timingTaughtSpells` (Mortal Strike, Aimed Shot, Mind Flay...) teaching the spell.
- Exact, in whole ms: cast time before haste (`DefaultCast.CastTime`) and after (`Spell.CastTime`), GCD (the spell's
  effective time with the cast time zeroed), own cooldown (`CD.Duration`) and category cooldown (`SharedCD`),
  `channelMs` and aura duration, amplitude and tick count of the sim's dot or hot (re-run for the haste on the
  character), cost (`ApplyCostModifiers`; rage and runic power in tenths, truncated), rune costs and runic power gain
  (x10; the server lists runes as blood, unholy, frost). Cast speed and ranged speed within 1e-4.
- A finisher (`SpellInfo::NeedsComboPoints` in the server data) is cast at the dummy first, forced to hit, with the
  record's `aura.comboPoints`, so its dot or aura carries that duration.
- Not compared, passed with the reason: a GCD outside category 133 (the sim has no GCD there), a cooldown the server
  starts on an event, a category cooldown the sim has no shared timer for, a cast made instant, an aura the sim
  has no dot or aura for, an immune or skipped aura, a finisher's aura at no combo points (`Spell::CheckCast`
  refuses that cast).
- Regen, within 0.1%: mana per second with and without the five second rule, energy per second, and each rune's
  cooldown from `baseCooldownMs` (a timing record) and from `1000 / PLAYER_RUNE_REGEN` (an `info` record). Only
  these bots carry the regen fields. Mana regen is read at the server's intellect and spirit: the sim character
  carries its own class's raid buff (Arcane Brilliance, Divine Spirit, Gift of the Wild) and doesn't truncate stats.

Pets and non-80 characters fail. A spell no spec registers fails as `sim character`.

`knownTimingMismatches` (class, spell, pass, check) lets a real sim/server difference through, each with a row in the
fixture README; the check still runs and logs, and an entry no record fails fails the test.

## Threat probe

`TestThreatRecords` replays `sim/core/testdata/simval/threat.jsonl`, a capture of mod-sim-validation's
`TestSimvalThreat` (`.simval threat`), on every `go test`; it skips without the file. `TestThreatFixtureHasEveryProbe`
fails when a probe's record is missing and not in `droppedThreatRecords`, or a dropped one is there.
`TestThreatProbesReplay` builds and casts every probe without the server, so a sim change that breaks one shows
before a recapture; a dropped probe must fail to build unless marked `recapture` (the capture lacks its record,
the next run brings it: then remove the entry). A probe's key includes the creatures fighting the caster when a
positive spell's bonus was shared out (3 for `threatAssistCreatures`, 0 for the dummy alone). Capture by running only
`run.sh TestSimvalThreat`, streamed as for `simval.jsonl` ([server validation](../../docs/guide/server-validation.md#live-e2e));
`CheckRecord` ignores `threat` records. Keep that run's `"command":"threat"` lines, remove the `droppedThreatRecords`
keys, and keep only the last record of a repeated probe (the e2e repeats Envenom until the dummy shows the poison);
the fixture test fails on a key twice.

Per record (`threat.go`):
- The character is `damage.go`'s, in the record's stance, form, presence or Righteous Fury (`threatForms`, which
  also names the spec tried first; a spec without that aura is skipped), plus `threatExtraSpecs` and
  `threatTaughtSpells`. `threatLoadouts` add what a spell reads (a weapon, a shield, a bow, a pet, a spec option,
  an empty rotation for a power gain or channel to ask), with `threatLoadoutSpecs` tried first. `threatSimSpells`
  maps probes the sim declares under another id, `threatSimActions` under an action (Auto Shot); of that id's
  spells only those taking their threat or a hit from the probe's spell are measured, if any do (Sunder Armor's
  7386 without the 58567 it casts, Bladestorm's two Whirlwinds). A probe with no sim spell that the sim heals with
  through `Unit.HealThreat` (Death Strike's 45470) is compared without a cast: its bonus and `heal threat`. The
  encounter has as many dummies as the server split the bonus over, minus the caster when it was hit, or as many
  as `live.assist` has creatures sharing a positive spell's bonus (not under crowd control), if more.
- The spell is cast at the dummy (`SkipCastAndApplyEffects`, so the cast hands out its threat bonus) with a
  forced hit and no crit, attack power pinned to the server's, missiles landing at once, then the sim runs until
  just before anything later. Every measured tag of the id counts; a tag landing nothing (Rune Strike's queue)
  gives way to the next. One tick of the dot it leaves is then run.
- `damage threat`: the sim's threat per damage point (`ThreatFromDamage`, of the tag dealing most) times `amount`,
  against `damage.threat`. Not compared when neither the sim's cast nor the server spell deals damage.
- `bonus`: the cast's threat on the dummy beyond its damage's and its `SPELL_EFFECT_THREAT`, against
  `bonus.threat`, or the dummy's `live.assist` share when more creatures fought.
- `assist shares` (more creatures fought): the same on the sim's other dummies, against the other sharing creatures'.
- `effect threat`: the sim's `SPELL_EFFECT_THREAT` (Faerie Fire (Feral)'s 638) on the dummy against
  `threatEffect.threat`, when either has one. A capture without `threatEffect` gets none.
- `tick bonus`: the same for one tick, against 0 (aura ticks run no `HandleThreatSpells`), or against the record's
  bonus for a `threatTickSpells` probe, a server spell cast once per tick (Death and Decay's 52212), which gets no
  `bonus` check; that probe casts the spell carrying the dot.
- `heal threat` (records with `heal`): the sim's threat for `heal.amount` healed, through `Unit.HealThreat` of the
  probe's spell, else a measured spell's healing (`ProcMaskSpellHealing`), against `heal.threat`. Not compared
  when the sim doesn't heal with it.
- An aura cast the sim books with a `CastThreat` (`Unit.CastThreatOf` of the probe's spell: Bloodrage's 29131,
  Lifeblood) adds to `bonus` and the shares, evenly. With no sim spell (Invigoration, Replenishment) it's compared
  like the heal-only probe, without a cast.
- `school multipliers` (records with `modifiers.schools`, so every capture): `Unit.ThreatSchoolMultiplier` of all
  seven schools before the cast, within 1e-4, so a school no probed spell has is held too (Silent Resolve's arcane).
- `energize threat` (records with `energize.cast`): what the cast's `EnergizeBySpell` gains under the measured
  spells' actions made (`Unit.EnergizeThreatOf`), a share per dummy, against the dummy's `live.energizeAssist`
  share, else `energize.cast.threat`; `energize shares` for the other creatures. A capture without `energize`
  gets neither.
- `energize tick threat` (records with `energize.tick`): mana is spent to make room, the sim runs 1.5 periods
  (a tick waits for the next server update), and the tick metrics' threat per power gained, times
  `energize.tick.amount`, is held to `energize.tick.threat`. Rage and runic power are tenths on the server. The
  size of the sim's tick isn't compared. Fails when the sim's spell gave no power; not compared without a sim spell.
- A probe's key and encounter count the creatures of `live.assist`, else of `live.energizeAssist` (Bloodrage has no
  bonus).
- Within 0.01 or 1e-4 relative. A cast that panics or deals NaN fails as `sim cast`; one that misses every try (Holy
  Wrath on a giant) is compared with a note.

Pet casters and non-80 characters fail. A spell no spec registers fails as `sim character`.

`knownThreatMismatches` (class, form, spell, target override, creatures, check) lets a real difference through, each
with a row in the fixture README; an entry no record fails fails the test. `TestThreatReplayOnHandCheckedRecords`
tests the comparison without it.

**Fixture cutter.** `simval threat` cuts a `TestSimvalThreat` run's streamed records
([server validation](../../docs/guide/server-validation.md#live-e2e)) down to `threat.jsonl`:

```sh
tools/acore/dock.sh run ./tools/simval threat -records /wotlk/tmp/stream.jsonl -since <the run's start, unix ms>
```

It keeps the threat records from `-since` on, raw, one per `threatRecord.key` (a repeated probe's last, in the order
the probes last ran), a line the stream repeats once, and leaves out `droppedThreatRecords`' probes; one marked
`recapture` is kept, with a note to take its entry and README row out. `-merge` is for a part of a run (one bot): its
probes replace the fixture's in place or go at the end, the rest stay. `-out` names another file; the old file's line
endings are kept. Then run `tools/acore/dock.sh test ./tools/simval -run TestThreat`: `TestThreatFixtureHasEveryProbe` names a probe
without a record.

## Buffs

mod-sim-validation's `TestSimvalBuffs` gives `buffsSetup`'s golden character (RogueAssassination) each switch of
`core.FullRaidBuffs`, `FullPartyBuffs`, `FullIndividualBuffs` and `FullDebuffs` alone, then the pairs, between two
bare states, and logs a `BUFFS` line per state, the fixture `buffs.jsonl`. Capture:

```bash
SIMVAL_GOLDCHAR_SETUPS=<sim>/sim/core/testdata/simval/goldchar_setups.json \
SIMVAL_BUFFS_PAIRS=<sim>/sim/core/testdata/simval/buffs_pairs.json \
  modules/mod-sim-validation/e2e/run.sh TestSimvalBuffs > <sim>/tmp/buffs-e2e.log
grep -o 'BUFFS {.*' <sim>/tmp/buffs-e2e.log | cut -c7- > <sim>/sim/core/testdata/simval/buffs.jsonl
```

A line (`buffs.go`'s `buffLine`): `setup`, `bot`, `state` (`keys` joined by `+`, or `bare`), `keys` such as
`raid.battle_shout` or `debuff.sunder_armor` (message prefix, proto field), the state's wanted auras not on
(`missing`) and unwanted ones on (`extra`), the `info` record whole, `damage` of each unshaped setup probe (spell,
shaped, spell and attack power, bonus, effects); a debuff or bare state adds `yellow <id> 1`'s derived table per probe
and `armor`'s scenarios.
- `unprobedBuffs` lists each full switch left out, with why. The pairs, two switches of one sim exclusive category
  (ExclusiveEffect, or an either/or branch of `applyBuffEffects`), are `buffPairsFile`
  (`sim/core/testdata/simval/buffs_pairs.json`), which the e2e reads too.
- The sim character is `newBuffSim`: the golden character in a raid with the keys' switches at their full values.
  `buffHeldAuras` (Bloodlust, Sunder Armor, Expose Armor) are kept up at full stacks from the start.

**Replay** (`TestBuffRecords`, skips without the fixture): per bot, each state against its first bare line, the
server's change against the sim's from no switches to the state's. Checks:
- the talent sweep's sheet fields (`compareSweepSheets`), and `mp5` (5 × mana regen while casting);
- the dummy's armor, attack power, melee haste (1 / attack time multiplier), melee hit and resistances, from the info
  record's target; the sim's resistances stop at 0 like the server's field (`Object::SetStatInt32Value`);
- each probed effect's amount as a state/bare ratio (`amountTolerance`), the crit chance taken (within 0.02) and miss
  (1 bp) of each derived table against the sim spell declaring the probe, and `armor`'s first-scenario multiplier;
- `missing` or `extra` fails as `server auras`.

A later bare line is a state with no switches, so drift shows. Each state is logged on a `BUFFSIM` line as `agrees`,
`moves nothing` or `disagrees`. Drops: `droppedBuffs` (setup, state, check), each with a fixture README row; an empty
check drops the state. A dropped failure is logged; a drop failing nothing, a state missing undropped or one not in
`buffStates` fails. Tests: `TestBuffStatesCoverTheFullBuffs`, `TestBuffPairsAreExclusiveInTheSim`,
`TestBuffReplayAgreesWithTheSim` (every state from the sim), `TestBuffReplayCatchesMismatches`, `TestBuffReplayDrops`,
`TestBuffLineShape`.

## Mob types

mod-sim-validation's `TestSimvalMobs` puts four bots (`mobBots`: human warrior, human paladin, troll hunter, night elf
druid in cat form) through states of the creature-type effects the sim implements, on one dummy per type
(999001–999008, the giant the level 80 999003), and logs a `MOBS` line per state and dummy, the fixture
`mobs.jsonl`. Capture:

```bash
modules/mod-sim-validation/e2e/run.sh TestSimvalMobs > <sim>/tmp/mobs-e2e.log
grep -o 'MOBS {.*' <sim>/tmp/mobs-e2e.log | cut -c6- > <sim>/sim/core/testdata/simval/mobs.jsonl
```

A line (`mobs.go`'s `mobLine`): `bot`, `dummy`, `creatureType`, `state`, worn set `items`, `missing` and `extra` auras,
the `info` record whole, each probe's `damage` (spell, shaped, powers, effects, `weapon`), `yellow <id> 1`'s derived
table, `melee`'s white table and outcomes; bare adds `spell`'s derived crit and `threat`'s target selection.

The sim character is `buildMobSim`: the damage replay's (class, race, talent and glyph auras), the line's weapons
(`mobBots`' main hand where a druid form hides it from `info`) and items, an empty rotation (a white swing's rage asks
for one), plus `mobMirrors`' state: Scourgebane as the main hand's enchant 3247, Demon Slaying as +200
`MobTypeAttackPower` on a demon (the sim's Twin Blades bonus needs both glaives in hand), Elixir of Demonslaying as the
battle elixir. Specs and teaching talents are tried as the damage and strike
replays try them; white swings and attack power read the line's first strike's character.

**Replay** (`TestMobRecords`, skips without the fixture): each line against the same bot's line in the same state on
the mechanical dummy (`mobReference`), the server's change against the sim's between targets of those two types.
`mobTypedProbes` take another reference: Holy Wrath's undead line against its demon line, its other types left out.
Checks:
- each probed effect's and each strike's `taken` as a ratio (`amountTolerance`);
- crit chance taken of each `yellow` and `spell` probe: the reference's moved by the sim's change, both capped at 0
  and 100, within 0.02; the sim's is read while the spell's own effects run, so Exorcism's +100% on undead counts;
- main hand and ranged attack power, the sim's unpinned (within 1);
- white parry from the front at the server's expertise (1 bp), and a plain swing's mean after armor as a ratio
  (5 standard errors plus 2 points; a server change inside that is noise, not a move); skipped for a sim character
  that never swings its main hand (the hunter);
- bare: `threat`'s selection against whether the sim lands the spell (`mobSelections`: Holy Wrath's cast, Giant
  Slayer's proc over 200 swings);
- `missing` or `extra` fails as `server auras`.

Each line is logged on a `MOBSIM` line as `agrees`, `moves nothing`, `disagrees` or `reference`. Drops: `droppedMobs`
(bot, state, dummy, check), each with a fixture README row; an empty check drops the line. A dropped failure is logged;
a drop failing nothing, a line missing undropped, twice, or off its dummy's type fails. Tests:
`TestMobReplayAgreesWithTheSim` (every line from the sim), `TestMobReplayCatchesMismatches` (with hand-checked server
arithmetic for versus attack power), `TestMobSelectionsFollowTheServerTypes`, `TestMobWhiteNoiseMovesNothing`,
`TestMobReplayDrops`, `TestMobLineShape`, `TestMobBotsAreTheTestBots` (`mobBots` against the tests' bots).

## Golden characters

`sim/core/testdata/simval/goldchar_setups.json` lists each non-healer golden suite's default player (suites
sharing one share an entry), which mod-sim-validation's `TestSimvalGoldenCharacters` builds on the server
(`goldchar.go`). Per setup:
- From the suites: spec field, server class and race, gear set and its items by server equipment slot, its
  `enchants` and `gems` (below), talent string and its rank spells in learn order (tree file order, a prerequisite first: Dual Wield
  sits after Dual Wield Specialization), glyphs with server slot (majors 0, 3, 5; minors 1, 2, 4), sim item and
  aura spell (`db.json`).
- The list's own: each glyph's GlyphProperties id (from the live GlyphProperties.dbc; 0 for a sim glyph the server
  lacks, allowlisted in `serverlessGlyphs`), `auras`, `imbue` and `probes` (spells for `.simval damage`, with the
  `shaped` reason the server gave).
- `auras`: what the sim starts the spec with, cast on the server before recording: stance, form, presence, seal,
  aspect, Bone Shield, Track Giants for hunters (the sim always counts Improved Tracking; the dummy is a giant),
  and the raid buffs the class gives itself (`AddRaidBuffs`: Horn of Winter, Mark of the Wild, Arcane Intellect, the
  priest buffs, Trueshot Aura), which the sim adds as stats. DKs list Blood Presence, which the server character
  always has and the sim only gets from its rotation (`serverStartingAuras`).
- `imbue`: the temporary enchant the sim always puts on the main hand (Elemental's Flametongue Weapon, 58790).
- `enchants` (slot, SpellItemEnchantment id) and `gems` (slot, socket index in the gear set's list, gem item id), for
  `.simval enchant` and `.simval gem`: only enchants `db.json` knows (the sim drops the rest, like a spell or item id
  in a gear set), and for a gem past an item's sockets the socket-adding enchant (`socketEnchants`:
  belt buckle 3729, socket bracer 3717, socket gloves 3723). Only a geared setup's `goldcharPlayer` wears them
  (below), so buffs.go and the sweeps build without, as their captures' characters went without.

Edit the list by hand. Four tests keep it honest:
- `TestGoldcharSetupsFollowTheSuites` parses every `CharacterSuiteConfig` in a `sim/**` Test function, or in the
  package function it calls that returns one, with `go/ast` and fails, printing the expected entry, when the list
  drifts from the suites.
- `TestGoldcharAurasCoverTheSimsStart` fails on an aura the sim has up after a reset, or a raid buff the class gives
  itself, that isn't in `auras`; passives (serverdata), glyphs and `unlistedStartingAuras` (Thorns) are exempt. It
  also holds `imbue` to the sim's main hand enchant (`imbueSpells`). Bare and geared; an aura only the geared
  character starts with comes with its gear (Razor Frost).
- `TestGoldcharTalentsLearnPrerequisitesFirst` checks the learn order on every tree file.
- `TestTalentTreeRankSpellsAreTheServers` holds every tree file's rank spells to the spelldump's ranks.

`TestGoldenCharacters` replays `sim/core/testdata/simval/goldchar.jsonl`, a capture of that e2e (skips without it;
needs `-tags=with_db`). Records group by bot name; the info record's `character` (class, race, talents, glyphs,
items) picks exactly one setup, and the bot's `damage` records belong to it. `wornBy` then makes the setup geared
when each item's `enchant` and `prismatic`, and `gems`, are exactly its own; a record without those fields replays
bare (logged), anything else fails, except for a setup in `goldcharRerecord` (enchants changed since the
capture), which takes its record's enchants until a rerun; one its record already wears fails. The sim character
is `goldchar.go`'s `goldcharPlayer`: the setup's spec, race, items, talent string and server-known glyphs, empty buffs, consumes and spec options, plus `auras` it registers by
id; geared, also its enchants and gems (`gearItems`, skipping socket-adding enchants: the sim takes a gem past an
item's sockets as one more socket). A hunter whose record carries Sniper Training's buff (64420, a bot
that stood still) also gets `SniperTrainingUptime` 1 and its aura 53304. Per setup:
- `info`, against the sim's stats after a reset:
  - the talent sweep's sheet (`checkGoldcharSheet`): primary stats, max health, max power (only in a record with
    `maxPower`; the test logs those without), armor, resistances, AP, RAP, dodge, parry, block, block value,
    ArP%, and each magic school's spell power and crit. The sim side is `damageSim.sweepSim`, also behind the sweep's
    `talentPath.sweepSim`: the server may sit up to that field's sweepSim bound below the sim (truncations only
    lower it) and 0.001 above. A field the sim leaves out counts as 0 (no parry, block or bar), except block value,
    skipped without a shield. Every school gets the sim's one spell power; its crit is that of the sim's spells of
    the school (lowest `BonusCritRating`), or the stat's without one, so crit the sim gives every spell of a school
    individually (a spell mod on the server) reads above the server's school crit.
  - spell hit: the sheet plus the school hit (`SPELL_AURA_MOD_INCREASES_SPELL_PCT_TO_HIT`, read from
    `assets/db_inputs/acore/spelldump.jsonl`) every magic school gets; the sheet leaves it out.
  - per hand the sim swings (main hand, dual-wield off hand, hunter ranged): unhasted and hasted ms (server
    truncates), the item's weapon damage (also in a feral form, which swings the form's), crit, hit (main hand and
    ranged) and expertise, from the auto attack spell's bonuses.
  - geared (`gearChecks`), per item: `socket bonus`, the sim's call read off `TotalStats` against the record's
    `socketBonus`; `meta gem`, the sim's `HasMetaGemEquipped` against a `condition` in `inactive`; any other
    `inactive` enchantment fails.
  - with `regen`: the timing replay's `checkRegen` (mana, energy, rune cooldowns) on a fresh start.
- `damage`: the record's `shaped` must contain the probe's; unshaped records replay like `TestDamageRecords`
  (`replayDamage`) on this character. A stacking dot is worked out for one stack.

A failing check lists the sim-only auras. Drops: `droppedGoldchar` (setup, spell, check), each with a fixture README
row. Spell 0 is the info record; an empty check drops the whole record (removed from the capture), a named one is
only logged. A stale drop fails.

A full `simval.jsonl` recapture can hold these records: `info` gets only `CheckRecord`'s armor penetration check
(`TestGoldcharInfoRecordInTheReplayFixture`), `damage` none.

## Talent sweep

`sim/core/testdata/simval/talent_paths.json` holds the paths mod-sim-validation's `TestSimvalTalentSweep` walks
(`talentpaths.go`): per path a server class and race, the sim `spec`, `items` by server slot, `auras` (stance, form,
presence, aspect, the class's own raid buffs, buffs its talents improve; recast after every step) and `steps`
(`talent` fieldName, `rank`, rank `spell`, `filler` for a talent the sim doesn't implement, step `auras` the sim puts
up once it's in: Moonkin Form, Shadowform, Bone Shield, Trueshot Aura). The generator, per class:
- Setups are hand-listed in `sweepClasses`: one per tree (two feral: Cat, Bear), the base stats test's race, the golden
  characters' weapons where talents need them, and a stamina and frost resistance chest for the armor-from-items
  talents (DK Toughness, both Thick Hides, Survival of the Fittest). Improved buffs (Battle Shout, Devotion and
  Retribution Aura, Inner Fire, Blood Pact, the Strength of Earth and Flametongue Totem auras) are the character's own
  casts, so the server applies the character's spell mods; the sim gets each through `sweepBuffOptions`' spec option
  (`newPathSim`). A talent shows its sheet change only in setups whose items fit its rank spell's equipped item
  requirement when that spell has a sheet aura (spelldump), and in the setups `needs` names (stance, form, shield,
  dual wield, a melee weapon for parry). `after` puts Furor behind Moonkin Form; `last` puts Dark Pact at the end,
  where the capture has it.
- Each setup gets a path over the uncovered implemented talents at max rank: its own tree first, trimmed to 71
  points from the lowest row up, then other trees' from the lowest row while points last. Then, while any are left,
  the path covering the most. Rows open at 5 points per row in the tree; the gaps take fillers, unimplemented
  talents first; a prerequisite goes first at max rank.

Rewrite it with `tools/acore/dock.sh test ./tools/simval -run TestTalentPathsFile -update`; a changed path's
`talents.jsonl` records then match nothing, so rerun it (`SIMVAL_TALENT_ONLY`) and trim its stream: paths it has no
bot for keep their records from the fixture. Until that rerun, list the path in `sweepRerecord` (`talents_test.go`):
the replay builds it as its records stood (`asRecorded`: their items, the path's auras they had, each step's
talent at the rank they learned), and a listed path whose records stand as the path fails. A path whose steps
themselves changed (a newly implemented talent) goes in `sweepRecut` instead: the talent, spell-mod and cost-aura
replays leave it out until all three sweeps are rerun for it, and fail it once its records fit. Tests: `TestTalentPathsFile` (stale), `TestTalentPathsAreLegal` (points,
rows, prerequisites, ranks, every implemented talent covered in a setup that shows it, on the committed file),
`TestTalentPathsCoverTheSimsStart` (after each step, what the sim has up that isn't passive is in the auras; buff
option raid buffs in `sweepRaidBuffs`), `TestTalentPathsItemClasses`.

`checkInfo` skips a naked record carrying a talent rank's aura, so a `simval.jsonl` recapture with the sweep's records
stays green; a sweep character before its first talent gets the base stats checks
(`TestTalentSweepInfoRecordInTheReplayFixture`).

**Trim** (`talents.go`): `tools/acore/dock.sh run ./tools/simval talents -records /wotlk/tmp/<raw>.jsonl` reads a
`simval.jsonl` streamed during the run (required: the e2e deletes its bots' records from the worldserver's file) or
an e2e log's `RECORD` lines, keeps the `Svtlead…` bots' info records and writes
`sim/core/testdata/simval/talents.jsonl` (`-out` to change): per record its `path`, `step` (talents learned), bot,
character and the compared sheet fields. Bots go by name; a bot's records must all fit one path (class, race, items,
talents a start of its steps). A bot fitting none or several is left out with a note, a path's later bot replaces an
earlier one (a rerun), the old fixture's paths the stream lacks are kept, a step recorded twice or a record without
`maxPower` fails. It prints the steps still missing.

**Replay** (`TestTalentSweepRecords`, skips without the fixture): each record must carry the path's auras and its steps'
so far; per step, the server's change between the records before and after it against the sim's change between
`path.goldcharSetup(n-1)` and `(n)` (stats after a reset, with the path's and steps' auras). Fields: primary stats, max
health, max mana/rage/energy/runic power (the server's power type), armor, fire to arcane resistance, AP, RAP, spell
power and spell crit (lowest magic school, and each school's: the stat plus the lowest bonus among the sim's
crit-capable spells of only that school, skipped without one), armor penetration % from auras and the chance to be
missed per attack (both skipped in a record without them), spell hit (plus every school's school hit, as in Golden
characters), crit, hit and expertise per hand the sim swings (main hand crit and melee hit always), melee, ranged and
spell haste (server: 1 / speed multiplier), dodge and parry after diminishing returns (parry with a weapon), block
chance and value (with a shield).

Tolerance: the server truncates primary stats, health, power, armor, resistances, block value, each stat or AP based
spell power bonus, a rating from a stat, and AP's base and mods before its multiplier; the sim doesn't. Each sim sheet
gets a bound per field: its own truncation (1; spell power 3; a resistance 2; parry one parry rating) plus the sim's
change per truncated unit of each source (+1 of a primary stat, per point of the stat's sheet value; +1 raw AP or
RAP, times 3). A step passes a field when the two changes differ by at most the larger bound of its two sheets plus
1e-3.

Each step is logged on a `SWEEPSIM` line as `agrees`, `moves no field` (nothing past 1e-3 on either side: a proc or
spell mod talent, or one needing gear or a buff the path lacks) or `disagrees`; the end
lists the no-field steps. A sim that can't build the character fails as `sim character`. Drops: `droppedSweep` (path,
talent, field), each with a fixture README row; an empty field drops the step. Records stay, since the next step
starts from them; a dropped step or field is only logged, and one that agrees or matches nothing fails. Hand-built
tests: `TestTalentSweepAgreesWithTheSim` and `TestTalentSweepReplaysAFullRun` (every path, server sheets made from the
sim, through the trim), `TestTalentSweepCatchesMismatches`, `TestTalentTrim`.

## Spell-mod sweep

mod-sim-validation's `TestSimvalSpellModSweep` walks the talent sweep's paths and probes each spell
`spellmod_spells.json` lists for a step's rank spell ([spellmods](../acore/spellmods/README.md)) before and after the
step: `timing`, `damage`, `yellow <id> 1`. Run it streamed as in [server validation](../../docs/guide/server-validation.md#live-e2e):

```bash
SIMVAL_SPELLMOD_SPELLS=<sim>/sim/core/testdata/simval/spellmod_spells.json \
SIMVAL_TALENT_PATHS=<sim>/sim/core/testdata/simval/talent_paths.json E2E_TIMEOUT=60m \
  modules/mod-sim-validation/e2e/run.sh TestSimvalSpellModSweep > <sim>/tmp/spellmod-e2e.log
grep -o 'SPELLMOD {.*' <sim>/tmp/spellmod-e2e.log | cut -c10- > <sim>/sim/core/testdata/simval/spellmods.jsonl
```

`SIMVAL_SPELLMOD_ONLY` reruns some paths; concatenate the lines, and `latestSpellModLines` keeps each path's last
bot. A line (`spellmods.go`'s `spellModLine`) is one spell after `steps` steps, `cast` set for a cast talent's after
probes (its aura up): `timing`'s cast, gcd, cooldown, cost, channelMs and aura; `damage`'s shaped, comboPoints,
spellPower, attackPower, bonus, effects and `attacker.attacks` attack power; `yellow`'s derived table. A health
cost's power type (Bloodrage, -2) is written unsigned, 4294967294, so `timingRecord` reads it as `uint32`.

**Replay** (`TestSpellModRecords`, skips without the fixture): per listed spell of each step, the server's change from
the line before (`steps` k-1, no cast) to after (k, the talent's cast if not passive) against the sim's between
`goldcharSetup(k-1)` and `(k)` (`newPathSim`), the cast aura mirrored. The sim's spell comes from the path's spec, else
the class's other specs, else with a point in the talent whose rank spell is its first rank, or its triggering
cast's (Mortal Strike, Living Bomb; Holy Shock's heal and damage through `spellModCastBy`); none (a pet's or Mirror Image's spell, an off-hand strike) is `not compared`, as is a cast talent the sim has no
aura for (Presence of Mind). A probed spell the sim deals under another id compares as the sim spell whose
`ThreatSpellID` is it (`spellModSimSpells`: Penance's ticks, Sunder Armor's 7386 and 58567, Windfury Attack, Seal
of Righteousness' and Scourge Strike's second spells), without cast time, GCD, cost and cooldown unless it's the
same cast (7386). Checks, on numbers all four sides have:
- Exact: cast time before haste (`DefaultCast.CastTime` × `CastTimeMultiplier`) and after, GCD (category 133), own
  and category cooldown, cost (or rune costs, runic power gain and cost), channel, aura duration, each periodic
  effect's amplitude and ticks; per probed effect its declared base (when the declaration is the spell's own).
- Coefficient within 5e-4, crit multiplier within 0.001 (both sides crit), crit chance within 0.02, miss (magic
  threshold, or yellow miss against the sim's hit chance) within 1 bp. Crit chance is `critDone` (skipped when 0 on
  both sides; 0 on one is a real 0, a death knight's Icy Touch before Rime) against the crit stat plus
  `BonusCritRating` of the sim spell that hits: the one declaring the first probed effect, else the spell, else its
  lowest tag with a direct effect (Fan of Knives, Rune Strike). Both sides cap at
  100: `Player::ApplySpellMod` stops adding flat crit mods there (Cold Blood with Puncturing Wounds).
- Amounts as after/before ratios, within the sum of each state's `amountTolerance` relative to its amount.
- Skipped, with the reason on the line: a shaped damage record, an effect the sim declares nothing for, or whose
  amount it can't work out or rolls (weapon damage); cast time, GCD, cost and cooldowns of a sim spell with none of
  them, one the sim only procs or triggers (Slam's hit 50783, Seal of Righteousness' 20154); a finisher's
  combo-point-scaled duration and ticks, since the probe has no combo points and the sim's aura holds its own; a
  number the server moved that the sim lacks (a category cooldown it keeps as its own, an aura under another id:
  Demoralizing Shout's 47437) or has on one side only; a crit multiplier one side never crits.

Each spell step is logged on a `SPELLMODSIM` line as `agrees`, `moves nothing`, `disagrees` or `not compared`, with
the sim's spec or taught talent when not the path's own; the end lists the counts and the spells moving nothing.
Drops: `droppedSpellMods` (path, talent, spell, check), each with a fixture README row; spell 0 drops the step, an
empty check the spell. Lines stay, a dropped failure is logged, and a drop failing nothing or matching no step fails.
Hand-built tests: `TestSpellModAgreesWithTheSim` (every path, lines made from the sim), `TestSpellModCatchesMismatches`,
`TestSpellModReplay`, `TestSpellModLineShape` (live Frostbolt records), `TestSpellModLatestLines`.

## Cost-aura sweep

The spell-mod sweep for school cost auras (72 pct, 73 flat), which `SpellInfo::CalcPowerCost` applies by the spell's
first school, not a class mask. `costaura_spells.json` (`costauras.go`) has `spellmod_spells.json`'s shape: per
implemented talent whose rank spells carry one (Arcane Focus, Precision, Frost Channeling, Power Infusion), the spells
the sim names for its class (tools/acore/spellmods' rule), of its family, with a cost, first school in the aura's
mask. `TestCostAuraSpellsFile` fails when it's stale; rewrite it with
`tools/acore/dock.sh test ./tools/simval -run TestCostAuraSpellsFile -update`.

mod-sim-validation's `TestSimvalCostAuraSweep` walks the paths over it, streamed and trimmed as above:

```bash
SIMVAL_COSTAURA_SPELLS=<sim>/sim/core/testdata/simval/costaura_spells.json \
SIMVAL_TALENT_PATHS=<sim>/sim/core/testdata/simval/talent_paths.json \
  modules/mod-sim-validation/e2e/run.sh TestSimvalCostAuraSweep > <sim>/tmp/costaura-e2e.log
grep -o 'SPELLMOD {.*' <sim>/tmp/costaura-e2e.log | cut -c10- > <sim>/sim/core/testdata/simval/costauras.jsonl
```

**Replay** (`TestCostAuraRecords`, skips without the fixture): `replaySpellMods` over these lines and steps, drops in
`droppedCostAuras`. Power Infusion's after state gets the sim priest's own Power Infusion (`sweepBuffOptions[10060]`,
set in `costauras.go`). Hand-built: `TestCostAuraAgreesWithTheSim` (each talent's cost moves on some spell),
`TestCostAuraCatchesMismatches`.

## Fights

`fight.go` replays a golden setup's whole-character fight on the boss dummy (mod-sim-validation's fight e2e)
against the sim; cycles, committed fights and drops are in
[`sim/core/testdata/fights/`](../../sim/core/testdata/fights/README.md).

```bash
tools/acore/dock.sh run --tags=with_db ./tools/simval fight -trim /wotlk/sim/core/testdata/fights <setup>_<player>_<unix>.log
tools/acore/dock.sh run --tags=with_db ./tools/simval fight [-v] [-iterations 1000] sim/core/testdata/fights/<setup>.log.gz
```

The setup comes from the file name, the player from it or the log's only damaging player (`-source`). The e2e
(`TestSimvalFight`, module README) writes `<unix>` as the fight's first second on the log's clock; the player's casts
and swings before it (the golden build's, e.g. Horn of Winter) are left out, and the trim drops them.

**The log** (`fightLog`): the player's `SPELL_CAST_SUCCESS` of the cycle's spells (not triggered casts, not
Auto Shot), first and last swing or Auto Shot, Sniper Training. The fight runs from the first swing, shot or
cast (a hardcast's start taken as its base cast time before it lands) to the last damage or miss by the player
or its minions on the dummy, the unit they hit most; what they do to anything else (Shadow Word: Death's
backlash, a critter in Thunder Clap) is left out. A self aura that last went on before the fight starts its
proc's internal cooldown in the sim then (the golden build procs Lightweave).

**Ids**, matched both ways, minion names through `fightMinionNames`:
- `fightSimActions`: a server id the sim books under another (talent buffs, Life Tap's 31818, an item's proc
  under the item, Sunder Armor's 7386).
- `fightLogIDs`: a tagged sim action, or a second sim aura, under the server's id (off-hand strikes, Lightning
  Overload, Insect Swarm's hit debuff).
- `fightAurasByCast`: a sim aura several casts share, under the cycle's (Faerie Fire (Feral), Mangle (Bear));
  `fightSimAurasOn` moves one to where the server has it (Consecration's, to the target; Starfall's, to the druid).
- `fightLogTicks`: a dot's ticks the log has as direct damage (Explosive Shot's 53352, Devouring Plague's leech).

**The sim** (`fightSim`): `goldcharPlayer`, geared, with the setup's `auras`, an empty APL, the cycle's
distance and facing, a hunter's ammo, Sniper Training and Hunter's Mark when the log has them, the target
starting at the cycle's `dummyHealthPct`, against `bossDummy` (held to
`goldchar.jsonl`'s), for the fight's length, 1000 iterations. The dummy's max health goes on the encounter after
each reset, so the target's health percent (Rend's +35% above 75%) follows damage dealt, as on the barely scratched
dummy, not time left. At the pull it disables pets the log has no minion for and holds the autos until the first
logged swing or shot; they stop after the last.
- Each logged cast starts at its landing minus the sim's own `CastTime()`, planned from its base cast time
  before; an instant, a channel or a proc-made instant goes at the landing.
- A cast that put a ticking aura on the player goes at that aura's clock, not its stamp (`castClocks`): Chronicle
  stamps a cast 10 to 47 ms past the update its aura counts from, and the earliest of each tick's stamp less its
  count of periods says which. A refresh a whole number of periods later lands on either side of the tick due
  with it (Judgement every 9 s under Replenishment's 1 s ticks), which only the clocks tell. Such a cast isn't
  held for the GCD of the cast before, whose stamp trails the same way.
- A block (cast, GCD, cooldown) ending within a map update holds it once; one within 2 s holds it and it lands
  late. Anything else the sim refuses (cost, a condition) is a miss, never retried. On time: within a map
  update of the log, two after a hold.
- The empty APL re-polls every 50 ms and holds the GCD timer that long; `cast` clears that once the last cast's
  own GCD is over. Casts run after a same-time hardcast landing, which would otherwise lose its effects.
- An event every map update makes auras expire on it, as on the server.
- Spells that skip the damage callbacks are read from their metrics each map update: a dot's damage as one tick
  (Unholy Blight), anything else as hits at their mean (Necrosis). So are a cast spell's misses its outcomes
  never showed (Corruption's).
- Per ability, direct and periodic apart: attempts, crits, avoidance counts, hit, crit and glance means, tick
  times. Both hands' swings are Melee (Chronicle has no hand flag). A missed tick counts as the spell's miss,
  except a persistent area aura's, which Chronicle doesn't log.
- Auras by spell and where (self, target, minion), all of one id as one aura: applications are the updates the
  server sends the client, each a `SPELL_AURA_APPLIED`: a first gain, a later expiry, another stack or charge
  count, at most one per update of the unit (the player every 10 ms world tick, others every map update).
  Uptime is the union. A permanent trigger sharing its proc's id is skipped; an aura up all fight that never
  changed is the setup's state, left out on both sides, as is a logged removal with no logged gain before it.
- Power gains from the units' resource metrics, positive only (a cost shares the id), rage and runic power in
  whole points. The first 100 iterations also read the metrics at every hit or miss, noting each gain that came
  alone (nonzero) as one gain's size.

**Checks** (`compareFight`), each against the sim's iterations (`checkRange`): inside their range widened by two
standard deviations, taken as at least a floor. That's about |z| 5, and a rare event the iterations saw passes.
A value on one side only is 0 on the other.
- `casts` per spell: misses (refused or off time) at most half the logged casts, or 2, per iteration. The
  sim's procs and power go their own way, so a proc-sped or power-gated cast isn't always the sim's; a GCD,
  cooldown or cost the sim gets wrong misses them all. Casts after the sim's fight ended aren't counted. The
  start follows the sim's own cast time, so a wrong cast time shows only through what it blocks.
- Per ability: `count` (floor 0.5), `crits`, each avoidance count, `hit`/`crit`/`glance mean`. A mean isn't
  ranged (`checkMean`): within 4 deviations of the sim's mean over every iteration, plus a point or 0.1%; a
  fight's deviation is what its hits share, measured between the iterations, plus each hit's own over the log's
  count. The sim's own fights stay within 2.4, the committed ones within 3.4. Per dot: `ticks`, tick crits and
  means, `tick spacing` (median, floor 50 ms), and for the
  cycle's own dots `ticks per application` (floor one tick over all applications).
- Per aura: `applications` (floor 0.5), `uptime` (floor half a map update per time it came up in the log, plus
  one; a refresh only moves the end). Per power gain: `amount` (floor 1, or 0.5% plus half the log's largest
  single gain: the server truncates each, and one ticking on can land either side of the end), and `gain sizes`:
  each logged gain within the sim's smallest to largest single gain, give or take a point or 1%. The amount
  spreads with proc counts, which hides a kind of gain the sim never gives.
- Left out with the reason the replay prints (fights README): `fightAurasLeftOut`, `fightSimAurasLeftOut`,
  `fightMissesLeftOut`, `fightRefreshesLeftOut`, `fightEnergizeLeftOut`, runic power.

Tests: `TestFightCycles`; `TestFightReplays` (one committed fight per setup; a drop must fail something and have
its README row); `TestFightReplaysTheBotsOwnFight` (each cycle run by a sim bot the way the e2e runs it, written as
a Chronicle log and replayed: all agree and the bot lands every cycle spell; over seeds 2 to 9, 256 such fights
had no false check failure, but twice the bot never landed a finisher cast once a cycle: Feral APL's Savage Roar,
Subtlety's Eviscerate);
`TestFightCatchesMismatches` (Shadow Bolts 40% harder, casts moved into a GCD, an aura never applied, doubled mana,
swings that never crit); hand-built logs for the window, the tally and the trim.

The three slow ones run in parallel, a subtest per setup or fight (`TestFightCatchesMismatches`: per setup, then
per edit). A `-run` or `-skip` leaving fights out skips `TestFightReplays`' check that every setup has one.
They read `fightMinionNames` and `fightSimActions` (behind `fightSimActionsMu`: `botSpell` writes it). Parallel tests
start once every serial one is done, so a test swapping package state stays serial: `handMinions`' callers
(`fightMinionNames`), `TestThreatKnownMismatchPasses` (`knownThreatMismatches`),
`TestThreatFixtureCutLeavesDroppedProbesOut` (`droppedThreatRecords`).

## chronicle

Reads a mod-chronicle raw log (`<unix_ms>  EVENT,field,…`, gzipped or not) and reports one player's
run: DPS, ability breakdown, swing and tick intervals, and aura uptimes. Damage adds up across
targets; tick timelines and aura windows are per target, since a DoT on two mobs ticks on two of
them. Damage by the pets and guardians the player owns counts for the player. With `-sim` it checks
the DPS gap against the plan's ±2% and exits non-zero outside it.

| Flag | Default |
|---|---|
| `-source` | the log's only damaging player; needed when there are several |
| `-target` | count only damage to this unit |
| `-sim` | the sim's DPS for the same gear, talents and rotation; 0 skips the check |
| `-gap` | 5 s; a longer pause is left out of the active duration |
| `-top` | 20 ability rows |
| `-v` | also print per-outcome averages (see [rrsim](#rrsim)), swing intervals, tick intervals and aura uptimes |
| `-refreshAura` | a dot/buff spell id: measure the delay from each `-refreshFeeders` crit to its refresh (`core.DelayedPeriodicApplier`'s landing) |
| `-refreshFeeders` | comma-separated spell ids whose crits (direct hits or ticks) can feed `-refreshAura` |
| `-refreshWindow` | 500 ms; a crit further back than this can't be the one that fed a refresh |

Interval histograms bucket at 100 ms, the server's map update. They show the lattice only roughly:
Chronicle timestamps the packet send, which adds a few ms of jitter.

`-refreshAura`/`-refreshFeeders` pairs each of that spell's `SPELL_AURA_APPLIED` events with the most recent
still-unclaimed listed crit within `-refreshWindow`, oldest crit first: a crit's own refresh doesn't always land
in crit order (each draws its own 0-400 ms delay), so a later crit can't simply displace an earlier one still
waiting to fire. Prints each feeder's count, mean and median delay and a 50 ms histogram, then the same pooled
across feeders; with `-v`, also every individual pair (feeder id, crit damage, crit ms, refresh ms, delay ms), for
replaying a formula like `procIgnite`'s against the actual tick damage by hand. An application chronicle can't
pair, or a crit no application claims, means the feeder list or window is incomplete, not that the aura applied
with no cause: the proc this measures (Ignite, Righteous Vengeance, Deep Wounds, ...) is unconditional on a
qualifying crit.

Chronicle gaps to keep in mind:
- `SWING_DAMAGE` carries no main/off hand flag, so a dual wielder's two hands interleave in one swing timeline.
- An aura refresh re-emits `SPELL_AURA_APPLIED`, so applications count refreshes, and there are no stack counts.
- A spell's dodge or parry comes only as `CHRONICLE_SPELL_TARGET_RESULT`: `SPELL_MISSED` covers only immunity
  and damage shields. `chronicle` counts both.
- A persistent area aura's missed tick isn't logged, only a longer gap between its ticks (Consecration).

## rrsim

Sims a recorded run from its `.setup.txt`: gear, talents and glyphs as recorded, plus ammo, quiver and
pet for a hunter (`TestRecordedRunHunter`'s rotation). A Retribution Paladin (`TestRecordedRun`,
`SIMVAL_RECORD_TALENT_SPELLS` set) runs `ui/retribution_paladin/apls/default.apl.json`'s priority list
cut to what the recorded cycle casts (Divine Plea, Judgement of Wisdom, Crusader Strike, Divine Storm,
Consecration; no Avenging Wrath), with the aura its `started:` spells name (none by default), swinging
from the dummy's front as the run does. A Protection Paladin (the setup's `spec label` is `prot`) runs
`ui/protection_paladin/apls/default.apl.json`'s priority list the same way: Shield of Righteousness or
Hammer of the Righteous (whichever's cooldown favors the other), Holy Shield, Consecration, then Judgement;
Hammer of Wrath is left out; the dummy's health never drops far enough to make it castable either side. An
Affliction Warlock (same env vars, `SIMVAL_RECORD_CLASS=warlock`) runs a priority list keeping Corruption,
Curse of Agony, Unstable Affliction and Haunt up, Life Tap under 60% mana, else Shadow Bolt; no pet. All
three spend their own mana. It prints the DPS, pet included, to pass to `chronicle -sim`. Needs
`--tags=with_db` and the live DBCs. Other classes have no rotation here.

Every fixed-cycle capture (Ret, Protection, Affliction) has no APL equivalent for its 1.5 s round-robin (a
refused spell waits for its next turn), so the priority list casts more often and DPS compares rotations,
not formulas. Compare per ability instead: `-v` here and on `chronicle` prints each ability's non-crit,
crit and glance averages and its crit rate over landed hits, each ± one standard error.

| Flag | Default |
|---|---|
| `-seconds` | the setup's; pass the active duration `chronicle` reports |
| `-notracking` | off; drops Improved Tracking for a run that tracked nothing, like the two SV captures |
| `-iterations` | 3000 |
| `-dbc` | `/dbc`, the live DBC copy |
| `-out` | also write the sim request here as JSON |
| `-v` | also print final stats, pet talents, glyphs, an ability breakdown and per-outcome averages |

## botdps

The two ends of mod-sim-validation's `TestBotDps`, where a playerbot fights the boss dummy in a build's gear
(module README):

```bash
python tools/statweights/capture.py --out tmp/p2/capture --phases 3 --builds <keys> --base <sim server>
tools/acore/dock.sh run --tags=with_db ./tools/simval botdps setups \
  -dbc /dbc/Server -settings tmp/p2/capture/settings -phase 3 -out tmp/p2/botdps_setups.json
tools/acore/dock.sh run --tags=with_db ./tools/simval botdps compare \
  -setups tmp/p2/botdps_setups.json tmp/p2/botdps/*.log
```

`-dbc /dbc/Server` is the live DBCs under dock.sh's default `DBC_DIR`; compare reads none.

**setups** reads captured page settings (`<build>_p<N>.bin`, statweights' capture: the page's
`ComputeStatsRequest`) and writes per build the server's side, as `goldchar.go` works it out for a golden
character (`fill`): items, enchants and gems, talent spells, glyphs with their GlyphProperties ids (`-dbc`). Plus:
the racial traits (`traits`, mod-racial-trait-swap), reforges by ItemModType, the Playerbot switch's potion, a
hunter's ammo (the arrow or bullet of its setting, by the ranged weapon) and pet family (CreatureFamily.dbc
name), the professions' SkillLine ids (`skills`), `caster` (mage, warlock,
Shadow, Balance, Elemental: blessed with Wisdom, not Might), and the settings themselves. `-builds` takes keys,
default every one captured at `-phase`.

**compare** sims each capture's build from the settings its `.setup.txt` names: Playerbot switch on, only the
`buffs:` switches the e2e saw on (`buffSetOf`), the boss dummy as target (level 83 giant world boss, no execute
phase: the dummy's health never drops), for the fight's length, `-iterations` (3000), `-seed` (101). The window
runs `seconds:` from the `pull:` (on the log's clock); a log ending before it is refused. The bot's DPS is its and
its minions' damage to the unit they hurt most. Per capture it prints bot and sim DPS (± one iteration's stdev)
and bot/sim, the casts that differ by more than 10% and more than 2 (`SPELL_CAST_SUCCESS` in the window against
the sim's mean; a spell's lowest tag, since a higher one is a part the cast sets off, such as Pyroblast's dot),
and the target auras the bot and its minions put up whose uptime differs by more than 5 points; `-v` lists them
all. A failed capture is reported and skipped; the exit code says so. With several captures it adds a table by bot/sim, flagging
a build more than 5 points below the median (the spec-balance PLAN's trigger for bot fixes).

`-damage` adds each source's DPS, the player and its pets apart, with its landed hits, their mean and crit rate:
melee and auto shot (75, 5019; the sim's Shoot) as their own sources, the sim's item procs as one. Hits count dot
ticks; the sim counts most dots' ticks but not all (Serpent Sting's). `-out <dir>` writes each build's sim request
as `<build>.request.json`, for `tools/apldbg -request`.

Reading it:
- Procs and triggered spells log casts the sim has none of (Hot Streak, Clearcasting).
- Mirror Image's three images each log their casts; the sim's image pet counts one image's.
- The sim's Rend bonus above 75% health follows time left, the dummy's health never drops: Arms' sim is low.
- A buff the bot lost during the fight (`buffs lost:`) stays on in the sim; the report names them.
- Mind Flay's row (48156) counts channels: the sim's are its tick spell's casts (58381, every tag), and the log's
  per-tick 58381 casts are left out.
- A hunter's pet has playerbots' default talents for its family (`tame family`), the sim's the page's.

## Captures

`sim/core/testdata/chronicle/` holds recorded runs as `<spec>_<player>_<unix>.log.gz`, each with a
`.setup.txt` naming the gear, talents, glyphs and rotation it was fought with, which the sim needs to be
comparable, and the server's pre-fight `.simval info` snapshot to check the sim's stats against. The oldest
captures lack glyphs, and some the snapshot. `TestChronicleCaptures` parses every one of them, so a capture
whose format drifted fails there. Record new ones with mod-sim-validation's `TestRecordedRun`, or for a hunter
`TestRecordedRunHunter` (`SIMVAL_RECORD_HUNTER=<label>`); its README has the run line.
