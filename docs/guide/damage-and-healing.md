# Damage and healing amounts

How the server works out the amount of a hit or a heal, where the Classic sim did it differently: percents,
rounding, caps and crit damage. Everything else the server does differently is in
[server parity](server-parity.md); declaring a spell's base values and coefficients is in
[spell data and timing](spell-data-and-timing.md#server-data).

## Damage

- **Damage mods:** percent `SPELLMOD_DAMAGE` and `SPELLMOD_DOT` mods from talents, glyphs, set pieces and
  procs multiply (`Player::ApplySpellMod`; other ops' percents add). Class spells stack them through
  `spellModDamage`. A holy spell dealing weapon damage (seal procs, judgements)
  skips physical percent mods such as Two-Handed Weapon Specialization: `Spell::EffectWeaponDmg` and
  `Unit::MeleeDamageBonusDone` match auras by school.
- **Damage rounding** (`doneDamage`, `ApplyPostOutcomeDamageModifiers`): every step is whole.
  `SpellDamageBonusDone` and `MeleeDamageBonusDone` (a dot's amount at application) and the `…Taken` steps
  truncate, `CalcArmorReducedDamage` rounds up, a partial resist takes `damage × i / 10` in integers; crit,
  glancing and absorbs stay whole. Each SP or AP bonus is its own `int32` off two float32s
  (`core.PowerBonus(coefficient, power)`; `Spell.SpellPower()` is whole), a base roll a whole step
  (`SpellEffect.Roll`, or `Simulation.RollWhole` inline), a stacked dot one stack truncated, then × stacks
  (`Dot.SnapshotStacks`); a magic crit comes before the resist.
  - A weapon strike or white swing rolls whole between the truncated ends, with the AP at speed, the flat
    bonuses and the hand's TOTAL_PCT inside (`Spell.StrikeDamage` in `sim/core/weapon_strike.go`;
    `Unit::CalculateDamage`), so `doneDamage` leaves that percent out. `StrikeFixed` scales a fixed bonus,
    `core.ApplyPct` is each percent step (`Spell::EffectWeaponDmg`). Off the physical school there's no
    TOTAL_PCT but the off hand's 0.5 × aura 122, on the roll and the fixed bonus alike (Frost Strike, Lava Lash).
  - A hit whose multipliers come after the roll takes `Weapon.WholeDamage` (Sweeping Strikes' copy); a
    script adding its own weapon roll, `Weapon.WholeBaseDamage` (Steady Shot's `irand(int32(min),
    int32(max))`). Manifest Anger is `ApplyPct` 50% of a whole strike.
  - A script's AP share keeps the server's float32 order: Eviscerate `int32(ap × combo × 0.07f)`, Envenom
    `int32(ap × 0.09f × combo)`.
- **Armor:** `SPELLMOD_IGNORE_ARMOR` percents add up and scale the target's armor before armor pen, whose
  cap then comes off what's left (`Unit::CalcArmorReducedDamage`; `Spell.IgnoreArmorPct`). A white melee
  swing has no spell, so no mod reaches it; Auto Shot is spell 75 and does. A bleed effect frees its whole spell from
  armor, hit and ticks (`SPELL_ATTR0_CU_IGNORE_ARMOR`; `skipsArmor`): Rake, Lacerate, Savage Rend. Pin and Gormok's
  Impale are no bleeds.
- **Crit damage:** spells and specials add up the aura 163 bonuses (meta gem, Predatory Instincts, Prey on the
  Weak, Poleaxe) before `SPELLMOD_CRIT_DAMAGE_BONUS` scales the part over 1; white swings multiply them
  (`Character.WhiteCritMultiplier`). Magic-class spells crit from 1.5, the DK's Icy Touch, Death Coil, Blood Boil,
  Howling Blast and Death and Decay too.
- **AoE cap:** past 10 units the server cuts each hit of a player's area effect to `damage × 10 / units` in
  whole numbers, after the done and taken percents and before armor and crit
  (`Spell::DoAllEffectOnLaunchTarget`). An area spell sets `Spell.AoECapUnits` at its cast to every unit the
  effect hits: the caster of Thunderstorm and the Thermal Sapper, not the target a script drops (Mind Sear
  tick, Starfall splash). A tick the server casts as a spell of its own is cut too (Volley). Guardians' casts
  and Explosive Decoy's blast are uncapped. `TestSimAOESpells` holds the list
  ([server validation](server-validation.md#offline-cross-checks)).
- **Bleed bonus** (Mangle, Trauma, Stampede; `Unit::SpellDamageBonusTaken`) goes by the spell's mechanic
  (`serverdata.FlagBleed`, set by `gen_serverdata`), hit and ticks alike, and to Shred and Maul on a weapon
  hit, at each victim's own percent: Savage Rend's and the pet Rake's first hit take it, Pin's ticks don't.
- **Creature-type attack power** (Elixir of Demonslaying, Scourgebane) and, on a ranged hit, Hunter's Mark reach
  only weapon damage: a white swing or a spell with a weapon effect adds `int32(sum / 14 × speed)` after its
  weapon percent (`Spell.weaponAttackPowerBonus`).
  - A physical hit's bonus skips the hand's TOTAL_PCT (`weaponBonusMultiplier`): `DamageDealtMultiplier`, the
    physical school's, `Spell.TotalPctMultiplier` (Ranged Weapon Specialization on ranged attacks; the off
    hand's aura 122, Dual Wield Specialization and Nerves of Cold Steel).
  - DONE_VERSUS (aura 168: Troll Beast Slaying, Crusade's second percent, the undead sets' 57943 and 29068) sits
    per target in the attack tables and scales it. So do the DK's DoneTotalMod talents on its strikes (Rage of
    Rivendare, Tundra Stalker; Glacier Rot and Merciless Combat on Frost Strike and Obliterate).
  - The rune weapon's hits add the DK's bonus, halved, with the DK's per-target multipliers.
- **Creature melee** is (weapon damage + AP/14 × variance) × `creature_template.DamageModifier` × attack
  time in seconds (`Creature::CalculateMinMaxDamage`). A target's `MinBaseDamage` scales its AP part too, so
  177.074 × DamageModifier × attack time gives a level 83, class 1 creature (`encounters.GenericBossTarget`).

## Healing

- **Effective healing** (`sim/core/healer_raid.go`): a healer request with `Raid.IncomingDamagePerSecond` > 0
  gives its target dummies health bars and damage; at 0 they keep none and every heal counts in full, and the
  default APLs cast only their tank upkeep and cooldowns: their heals wait on missing health.
  - Dummy 1 is the tank (40000 health at phase 1, +5000 a phase), the rest the raid (20000, +2500;
    `DummyHealthForPhase`, `dummyHealthForPhase` in `ui/core/constants/healer_dummies.ts`). The request carries
    both (`DummyTankHealth`, `DummyRaidHealth`; 0 is phase 1's).
  - The damage is spell `OtherActionIncomingDamage` from the first target, unmitigated and unabsorbed, so a
    dummy sees a hit taken. Half hits the tank every 2 s, the other half four random raid dummies every 4 s. A
    dummy stops at 1 health.
  - A heal counts up to its target's missing health, the rest is overheal (`SpellMetrics.TotalOverheal`), on
    every raid unit: one on the never-hurt healer or a pet (Circle of Healing, Wild Growth, 54968, Healing
    Stream, a helpful item cooldown, which goes on the caster) is all overheal. Unit and raid `hps` are the
    healing that landed plus shielding in full; the healer's `raw_hps`, `overheal` and `unhealed_dps` (damage
    dealt less healing that landed on dummies) are their own metrics, set only with incoming damage. DPS sims
    never see them.
  - A page's default damage is its `incoming_damage.json` (variant `default`, a priest's tree `disc` or `holy`;
    phases 1 to 5): the page request's HPS at that phase's preset when the damage is high enough that nothing
    overheals, with the page's own APL (`HEAL_MEASURE=1 go test -run TestMeasureDefaultIncomingDamage` in each
    healer package). `HEAL_REPORT=1 go test -v -run TestMeasureReport` prints per phase the effective and raw HPS,
    overheal, unhealed damage, time to OOM and the "Measure at my gear" slopes (`HEAL_DAMAGE` and `HEAL_SEED`
    override the damage and seed).
  - APL: `MostHurt` (lowest health percent in the raid, a tie to the first in raid order; the target when there
    is no damage) and `Tank` unit references, the `missingHealth` value, and `multihot`, which casts a hot on the
    most hurt unit missing health that lacks the caster's. `Tank` is fixed when the rotation is built; `MostHurt`
    is looked up at each evaluation, in aura and dot values too (`AuraReference`, `DotReference`). The editor
    offers both in every unit field on healer pages; mana and boss-spell values drop them with a warning.
- **Whole heals:** a heal is whole after the caster's multiplier, the target's and the crit, one dealt outside
  a spell through `GainHealing`.
- A heal's target search skips a unit at 0 health (`SpellInfo::CheckTarget`): Chain Heal's jumps
  ([caster mechanics](caster-mechanics.md#shaman)), Althor's Abacus, Prayer of Healing's party, Healing Stream
  Totem's tick (58761) and the picks below. A unit without a health bar counts as alive and full, and so does
  health above max, which the sim doesn't cap when max health drops, where the server does. Which pets each
  search takes: [pets](pets.md#buffs-and-casts).
  - An APL's helpful cast, channel, multidot or multishield pick skips a dead unit with a health bar
    (`Spell::CheckCast`; `helpfulAtTheDead` in `sim/core/apl_actions_casting.go`), never the caster: the sim
    plays a unit on at 0 health.
  - Ancestral Awakening (52759) heals the living raid unit lowest in health percent
    (`spell_sha_ancestral_awakening_proc`, `HealthPctOrderPred`; `procAncestralAwakening`), a tie to the first
    in raid order.
  - Prayer of Mending's jump (`prayerOfMendingJump`; `Acore::MostHPMissingGroupInRange`) takes the unit missing
    the most whole health, not the holder, a tie to the first in raid order.
  - Effects waiting on a hit taken (Prayer of Mending, Sacred Shield, Earth Shield, Living Seed) see the dummies' hits when the raid has
    incoming damage (`Raid.HasIncomingDamage`), and use a `core.HitTakenStandIn` timer only without it.
  - Glyph of Healing Wave's 55533 is base points `int32(heal × 20%)` and crits on the shaman's own chance. Class
    mask 0 and no coefficient: no spell power or spell mod; `SPELL_ATTR6_IGNORE_HEALTH_MODIFIERS`: no healing
    done percent (`SpellPctHealingModsDone` returns 1; `SpellFlagIgnoreAttackerModifiers`).
  - Circle of Healing, past its 5 or 6 targets, keeps the lowest health percents (`circleOfHealingTargets`;
    `HealthPctOrderPred`), a stable sort, so a tie keeps raid order.
- **Healing done percents** (aura 136: Focused Power, Blessed Resilience, Purification, Avenging Wrath,
  Divinity; `Unit.AddHealingDonePct`) go into a hot's amount as it goes on or refreshes, before a flat
  `SPELLMOD_DOT`, the stacks and the scripts (`Dot.SnapshotHot` in `sim/core/healing_done.go`;
  `AuraEffect::CalculatePeriodicData`): a later change waits for the refresh. Every unit-aura hot takes them, an
  item's too; Ghoul Frenzy (`OBS_MOD_HEALTH`) doesn't.
  - A class's direct heal carries its talents in its own multiplier, so Avenging Wrath's reaches hots only. A
    direct heal with no damage class takes them and nothing else (`SpellHealingBonusDone`). A heal with
    `SPELL_ATTR6_IGNORE_HEALTH_MODIFIERS` or `SPELL_ATTR3_IGNORE_CASTER_MODIFIERS` takes none.
  - Earth Shield's charge is whole at each step (`spell_sha_earth_shield`; `sim/shaman/heals.go`): 49284's
    healing bonus with Purification in float32, truncated, then the glyph's 20% of it, then Improved Shields'
    percent of what the bonuses added over the base, each truncated. 379 ignores caster modifiers but crits off
    the shaman, its original caster; Tidal Mastery's crit reaches it only at ranks 4 and 5, whose
    class mask lists it.
  - The priest T10 2-piece's 70772 ticks `int32(Flash Heal × 33%) / 3` three times
    (`spell_pri_t10_heal_2p_bonus`; `blessedHealingTick`), aura 136 in the amount, then the target's healing taken.
- **Healing taken** percents (aura 118) don't stack: only the highest bonus and the lowest penalty count,
  multiplied (`Unit.AddHealingTakenPct`), so Divinity's 1% a point adds nothing under three points of Improved
  Devotion Aura (6%). Strength of Wrynn is healing done, which multiplies; a heal that ignores caster modifiers
  (`SpellFlagIgnoreAttackerModifiers`: `Unit::SpellPctHealingModsDone` returns 1) takes none of that, only
  `Unit.HealingTakenPctMultiplier`.
- **Flat healing taken** (`BonusHealingTaken`: Talisman of Troll Divinity) is a term of its own:
  `int32(taken × coefficient)` for each target and tick, added after the caster's percent and ahead of the
  target's (`Unit::SpellHealingBonusTaken`; `flatHealingTaken`). `Spell.HealingPower` is the caster's alone.
  - The coefficient (`healTakenCoefficient`) is the declared one where the sim's spell is the server's heal, with
    the `SPELLMOD_BONUS_MULTIPLIER` mods of the target's spell-mod owner, not the caster's (`Unit.spellModOwner`:
    a pet's or guardian's owner): the caster's modded one when that's the caster, else the owner's own copy of
    the spell, else the declaration without mods.
  - A sim spell that isn't the server's heal sets `SpellConfig.HealingTakenCoefficient` to the server heal's
    (Prayer of Mending heals as 33110; Penance; Earthliving's hot 52000) or, where that has no
    `spell_bonus_data` row, to `core.DefaultHealingTakenCoefficient` (Empowered Renew's 63544, Ancestral
    Awakening's 52752, Earth Shield's 379, `itemHealSpell`'s item heals).
  - On a guardian, an instant heal's default is 1 × 1.88, not 1.5 / 3.5 × 1.88: `Unit::GetCastingTimeForBonus`
    gives a creature that isn't `IsPet()` 3500 ms (`Unit.isGuardian`; the summon flags:
    [pets](pets.md#buffs-and-casts)).
  - An absorb takes none, nor does a heal with neither.
- A heal whose server spell has `SPELL_ATTR6_IGNORE_HEALTH_MODIFIERS` or `SPELL_ATTR0_CU_NO_POSITIVE_TAKEN_BONUS`
  loses the flat term and the taken percent when that percent is over 1 (`noPositiveHealingTaken`). The sim's
  heals with one: Ancestral Awakening (52752), Glyph of Healing Wave (55533), T10's Chained Heal (70809); Earth
  Shield's 49284 has one, but heals as 379.
- **Heals off another heal:** Empowered Renew's 63544 is 5% a rank of every Renew tick as the target takes it
  (`Dot.TickHealingTaken`: flat term and percents), so it takes the healing done talents and the taken terms twice
  (`sim/priest/renew.go`). Glyph of Prayer of Healing's 56161 ticks `int32(heal × 20%) / 2` off the
  Prayer of Healing heal on that target, crit and healing taken in, none off a heal of 0; its class mask is 0,
  so its amount takes only aura 136 and each tick the target's taken terms again (`sim/priest/prayer_of_healing.go`).
  Ancestral Awakening is `int32(crit × 10% a rank)` and ignores caster modifiers, Purification included
  (`sim/shaman/heals.go`).
- **Paladin direct heals** carry Divinity and Healing Light in their multiplier, a libram's `SPELLMOD_DAMAGE` flat
  comes after them (`flatHealing`); Avenging Wrath's 20% and Divine
  Plea's -50% (`SPELLMOD_DAMAGE` on Holy Light, Flash of Light and Holy Shock's heal) are read at the heal.
- **Glyph of Holy Light**'s 54968 is `int32(heal × 10%)` on up to five other units
  (`spell_pal_glyph_of_holy_light_dummy`): heal is the Holy Light's effective heal when that's at least 5444
  (48782's base points plus die sides), else its final heal (crit and taken terms in, overheal too). Class mask 0, ignores caster modifiers and no coefficient: no done terms, no crit, only the target's
  taken terms. Its flat term's default coefficient is an area heal's: `GetCastingTimeForBonus` halves the 1.5 s,
  0.75 / 3.5 × 1.88. **Holy Mending** 64891 (T8) takes only aura 136, once in the amount, and the target's taken terms per tick.
- **Infusion of Light**'s 66922: `CalculatePct(heal / 12, 50% a point)` a tick for 12 1 s ticks, heal being the
  Flash of Light's whole heal, taken terms and crit in. Family 0 and no damage class: it takes only the
  healing done percents, in the amount, and the target's taken percents a tick.
- **Beacon of Light** (`spell_pal_light_s_beacon`): Holy Light, Flash of Light or Holy Shock on anyone but the
  beacon target copies its heal before the healed unit's taken terms, crit included
  (`HealInfo::GetHealBeforeTakenMods`), as 53652 / 53653 / 53654; Lay on Hands copies the paladin's max health. The
  copy takes no caster modifier and can't crit, only the beacon target's taken terms (default instant coefficient).
- **Sacred Shield**'s 58597 absorbs int32(500 × e) + int32(int32(75% of healing power) × e), e = 1 + Divine
  Guardian's 10% a point, then +30% under Strength of Wrynn; no healing done percent (`spell_pal_sacred_shield`).
- **Druid heal scripts** ([caster mechanics](caster-mechanics.md#druid)):
  - Direct heals carry SPELLMOD_DAMAGE and Master Shapeshifter's aura 136 in `DamageMultiplier`; a hot's amount
    takes its SPELLMOD_DOT percents and aura 136 (`hotSnapshot`). A flat SPELLMOD_DOT or
    SPELLMOD_DAMAGE (Idols of Pure Thoughts, Lush Moss, the Flourishing Life) comes after the percents
    (`Player::ApplySpellMod`: base × percents + flat).
  - With T9's 4-piece a Rejuvenation tick rolls the crit chance the hot took as it went on or refreshed
    (`AuraEffect::CalculatePeriodicData`, `tickRejuvenation`).
    Nourish's glyph adds its percent to the finished heal, truncated in float32, before the crit.
  - Living Seed's 48503: base points `uint32(float32(crit heal) × 30 / 100)`, the overheal in; it never crits
    (`SPELL_ATTR2_CANT_CRIT`), ignores caster modifiers and makes no threat, so only the target's taken terms
    apply.
  - Lifebloom's bloom 33778: `776 × stacks + int32(power × 0.655 × stacks)` through a direct heal's done and
    taken terms, then the druid's crit (`Spell::EffectHeal` skips the terms again). The ticks' and
    bloom's flat healing taken term is multiplied by the stacks (`factorMod`; `scaleFlatTaken`).
  - Wild Growth's tick n: `int32(b + b × (6 − 2(n−1)) / 100)` in float32, b the aura's amount
    (`spell_dru_wild_growth_aura`).
  - Nourish: × 1.2f in the taken terms on a target with the druid's own Rejuvenation, Regrowth, Lifebloom or
    Wild Growth (`Unit::SpellHealingBonusTaken`).
  - Swiftmend (`Spell::EffectHeal`): 1 plus 4 ticks of a Rejuvenation or 6 of a Regrowth, whichever has less
    time left (a tie to the older), the druid's own first, else another druid's (`AURA_STATE_SWIFTMEND` isn't
    per caster); each tick `int32(amount × its caster's healing done)`, Strength of Wrynn's stand-in included and
    so counted twice, as the amount already has it (a server bug), through the target's taken terms
    (`Dot.HotTickHealing`, `TickHealingTaken`), then `SPELLMOD_DAMAGE` and the crit; no done or taken of its
    own. It eats the hot, and needs one up.
- **Mark of Blood**'s 61607 heals the unit the marked target hits for 4% of that unit's max health, Vampiric
  Blood's included, through the healing done and taken percents, never a dead unit (`core.MarkOfBloodAura`). Its
  charges: [class mechanics](class-mechanics.md#death-knight).
