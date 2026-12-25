# Class mechanics

Spells, talents and procs of the death knight, warrior, paladin, rogue and hunter where the server differs
from what the Classic sim did, and the sim now follows it. The druid, shaman, mage, priest and warlock are in
[caster mechanics](caster-mechanics.md). Core rules (costs, threat, procs) are in
[server parity](server-parity.md), damage and heal amounts in [damage and healing](damage-and-healing.md),
pets and guardians in [pets](pets.md).

## Miss cost

A player's rage, energy, rune or runic power spell with an explicit unit target takes only irand(0, cost / 4)
when that target's result isn't a hit, block, absorb or reflect (`Spell::TakePower`; `missCostTaken`, rage in
tenths). A sim spell opts in by calling `IssueRefund` on that result, the druid's cat and bear strikes too.

- `SPELLMOD_SPELL_COST_REFUND_ON_FAIL` cuts the cost before the `/ 4`. It's the cost options' `Refund`: Primal
  Precision on Ferocious Bite and Rip, nothing else.
- **Quick Recovery** isn't that mod but a proc (`spell_rog_quick_recovery`): an energize of its own, 40 / 80%
  of the listed cost, truncated, on top (`EnergyCostOptions.ProcRefund`: Eviscerate, Envenom, Expose Armor,
  Rupture).
- Cleave pays by its main target's result. A full block pays in full (Hamstring).
- An area spell pays in full: `Spell::InitExplicitTargets` drops a unit target the spell's explicit mask
  doesn't name (Whirlwind, Thunder Clap, the shouts, Fan of Knives, Swipe (Bear), Shockwave). Swipe (Cat)
  names one (`targetA` 6), so a miss on its own target pays the miss cost, any other target's in full.
- So does a pet, which isn't a player: the ghoul's Claw, a hunter pet's focus.
- Runes and a runic power cost: [server parity](server-parity.md#other-measured-server-behaviour).

## Bonus health

Vampiric Blood (15%), Last Stand (12976, 30%) and Survival Instincts (50322, 30%, 45% glyphed) add that whole
percent of the whole max health (`CountPctFromMaxHealth`) to max and current health (`GainBonusHealth`). On
expiry (`LoseBonusHealth`; `AuraEffect::HandleAuraModIncreaseHealth`) it comes off current health, to 1 if
health isn't above it (0 stays 0), then off max, capping health there (`Unit::SetMaxHealth`; a health percent
aura scales the bonus in max only): no damage taken event, no TMI entry.

## Death knight

- **Frost Vulnerability** (Razorice's 51714) rolls spell hit.
- **Blade Barrier** refreshes on any DK cast that leaves both blood slots on cooldown, checked in the cast phase,
  after the cost and before the effects (`bladeBarrierCastPhase`, run first in `ApplyEffects` by the spells that
  skip `OnCastComplete`).
- **Death runes:** each `spell_dk_death_rune` proc restarts its talent's 30 s periodic, which then reverts every
  rune that talent turned; Blood of the North and Reaping share one. Chances are spell_proc's (30/60/100%,
  33/66/100%). A Threat of Thassarian off-hand strike rerolls a partial rank; the 100 ms cooldown starts only on
  a proc.
- **Blood Tap** readies a rune only for a blood-slot death rune on cooldown, or with both plain blood runes down;
  a death rune talent takes over the tapped slot.
- **Dirge** covers Obliterate.
- **Obliterate** takes the diseases at its launch, which only a hit not missed, dodged or parried gets
  (`Spell::EffectWeaponDmg`; `obliterateOutcome`): unless Annihilation keeps them, it takes every disease of his,
  Crypt Fever or Ebon Plague too (`takeDiseases`), and Frost Fever's slow, the same 55095 aura, unless it's the
  raid's debuff or another knight's Frost Fever is up; only then do Rage of Rivendare and Tundra Stalker read the
  target. The disease count comes before. Rime procs only off a landed hit. The Threat of Thassarian off-hand
  strike goes after the main hand's launch, counts what's left and rolls its own Annihilation.
- **Heart Strike** takes Rage of Rivendare and Tundra Stalker (`RoRTSBonus`) like Blood Strike, its chain hit
  too. Both talents count the Rune Weapon's diseases, as the server takes any caster's: `DrwFrostFever` and
  `DrwBloodPlague` carry the `FrostFever` and `BloodPlague` tags.
- **Glyph of Disease**'s Pestilence refresh on the main target (`spell_dk_pestilence`, `refreshDisease`) is
  `Aura::RefreshTimersWithMods` (`Dot.Rollover`): the duration goes back to the base, so Glyph of Scourge Strike's
  extensions are lost and can be earned again; the tick count and haste on the tick interval restart; the stored
  crit and % mods stay; the tick's attack power part is recomputed from his current attack power.
- **Tundra Stalker** counts the raid's permanent Frost Fever debuff, standing in for another knight's
  (`HasAura(55095)`; `applyTundaStalker`), not the knight's own untagged slow aura. Ranks 2 and 3 (50127, 50128)
  leave Blood Plague out of their class mask, so its snapshot skips `RoRTSBonus` there
  (`tundraStalkerSkipsBloodPlague`).
- **Threat of Thassarian**'s off-hand Plague Strike is always 66216 (fixed bonus 62):
  `spell_dk_threat_of_thassarian` looks its rank up from 66216, which `spell_ranks` doesn't chain (the off-hand
  chain starts at 59133). The other off-hand strikes find their rank.
  - On the server the main hand's damage goes first, then its hit-phase procs in spell id order, the off-hand
    strike cast whole from ToT's place among them, then the target's procs, the weapon enchants and the finish
    phase (Killing Machine's charge). The sim runs a hit's procs in one pass, so `threatOfThassarianProc` casts
    the off hand ahead of the main hand's `DealDamage`, after what resolves first on the server (Rime,
    Plague Strike's Blood Plague). Not modelled: the main hand's damage and its lower-id procs (Mjolnir
    Runestone) come after the off hand.
- **Mark of Blood** (49005) is single target (`SPELL_ATTR5_LIMIT_N`), one a target: another caster's,
  the Rune Weapon's included, replaces it (`Aura::CanStackWith`). A charge goes on each landed hit or dot tick
  of the target's that deals damage (spell_proc SpellTypeMask 1, `DONE_PERIODIC`). Its heal:
  [damage and healing](damage-and-healing.md#healing).
- **Blood Presence**'s heal (63611: 4%, Improved Blood Presence 2% a point in the other presences) comes from
  swings, own casts, dot ticks, `NOT_A_PROC` triggered spells and an on-use item's damage, which
  `Player::CastItemUseSpell` casts untriggered (`onUseItemDamage`: the explosives, Pyro Rocket, Gnomish
  Lightning Generator; the sapper's hit on the DK too).
  - It's int32(int32(damage × percent) × the healing done and taken percents), Strength of Wrynn's included.
  - Only off a target that gives XP or honor (`PROC_ATTR_REQ_EXP_OR_HONOR`; `givesXPOrHonor`): above the gray
    level and without `proto.Target.no_xp`, the creature's `NO_XP` flag.
  - Improved Blood Presence adds 5% healing taken a point, in Blood Presence only.
- **Death Strike**'s heal (45470) is 5% of max health a disease, whole, plus Improved Death Strike's effect 2,
  25% a point (`spell_dk_death_strike`), then the healing done and taken percents, as **Death Pact**'s (48743).
- **Raise Dead**'s cooldown is on hold while its ghoul is out and starts in full as it leaves, by Death Pact too.
- **Improved Unholy Presence** scales the rune cooldown after the grace cut, in whole ms.
- **Death Coil** and **Rune Strike** are refundable ([miss cost](#miss-cost)). Sudden Doom's Death Coil pays
  nothing.
- **Rune Strike**'s window (56817, `RuneStrikeAura`) lasts 10 s with one charge, which only a landed main-hand
  strike takes (spell_proc's default hit mask): a miss keeps the window. Threat of Thassarian's off-hand copy (66217)
  procs neither Necrosis nor Blood-Caked Blade.
  - The press needs the window and 20 runic power (`Spell::prepare`'s CheckCast) and queues the strike for the
    next main-hand swing, which clears the queue (`runeStrikeAtSwing`): a castable strike replaces the swing;
    with the window gone the swing is lost, as CheckCast reads the aura before the power; short of runic power
    it goes white. Combat's end clears it too (`Unit::AttackStop`; `TankDeathknight.Reset`).
- **Killing Machine** rolls off main-hand white swings alone: its proc flags leave out Rune Strike,
  `spell_gen_no_offhand_proc` the off hand.
- **Icebound Fortitude:** 30 + int32((full defense skill − 400) × 0.15) percent, at least 40 with the glyph,
  uncapped. From 467 over 400 it's 100% or more and every hit is 0: aura 87's `AddPct` takes the taken
  multiplier to 0 or below, and `MeleeDamageBonusTaken` and `SpellDamageBonusTaken` clamp at 0. The sim scales
  `DamageTakenMultiplier` by 2^-64 and back by 2^64 at expiry, exact whatever else changed it meanwhile.
- **Rune of the Stoneskin Gargoyle** (3847) is +25 defense skill, not rating.
- **Two-hand runes:** Stoneskin Gargoyle, Swordshattering (3365) and Spellshattering (3367) fit two-handers only
  (Spell.dbc `EquippedItemSubclass` 0x562, no `spell_dbc` override), so they carry `EnchantTypeTwoHand`. The
  one-hand tank rune is Nerubian Carapace (3883, spell 70164). It, Swordbreaking (3594) and Spellbreaking (3595)
  fit one-handers only (mask 0x8091: axe, mace, sword, dagger), but no enchant type gates that.

## Warrior

- **Rend:** `spell_warr_rend` adds the weapon fifth after `SpellDamageBonusDone`, so only the base takes the done
  percents.
- **Flurry**, the shaman's too: charges go on landed white hits only, and the buff lasts 15 s. A shaman's white
  crit spends a charge before the talent refreshes, unless it was the last.
- **Titan's Grip**'s -10% (49152) needs both hands full and a two-hander in either; a shield or held item fills
  the off hand like a weapon.
- **Endless Rage** also ignores armor: mod-spell-tweaks gives 29623 a percent-ArP aura (280,
  `EndlessRageArmorPenPct`), summed like [Battle Stance's](server-parity.md#base-stats-and-ratings).
- **Wrecking Crew**'s Enrage (57518–57522) takes mod-spell-tweaks' sizes, by rank in `WreckingCrewEnragePct`.
- **Sweeping Strikes** copies the hit's damage before armor (`GetUnmitigatedDamage`;
  `SpellResult.ArmorReduced`). Execute's copy outside the execute phase is a whole normalized weapon roll, and
  only a Whirlwind's first hit is copied (0.5 s lockout).
- **Hamstring** (1715) is only its 15 s snare, which a mage's Torment the Weak reads (`core.SnareAuraTag`). A
  snare-immune target is immune to the whole spell: a miss, at the [miss cost](#miss-cost).
- **Last Stand**'s category cooldown is 180 s, 120 s with its glyph (58376).
- **Sword Specialization** and **Sudden Death** (spell_proc -12281, -29723; type mask 0x5, so a landed hit with
  no damage counts) proc off a white swing or a spell with `SPELL_ATTR3_REQUIRES_MAIN_HAND_WEAPON`
  (`spell_warr_weapon_required_proc`, `requiresMainHandWeapon`): Bloodthirst, Devastate, Shield Slam and Victory
  Rush never do. 52437 procs at the hit phase; Execute keeps rage only while it is up.
- **T10 melee 4pc** (70847, 20%) is `spell_warr_extra_proc` on a Sudden Death or Bloodsurge proc, after the
  talent's own roll (`procWithT10`). A hit removes both GCD auras, then recasts the proc aura (52437: 10 s;
  46916: 5 s) with 2 charges and double duration, and its GCD aura (71069 Execute, 71072 Slam: 1 s GCD, 2
  charges, 15 s). A miss does nothing while the proc's GCD aura is up; else the plain aura (1 charge, base
  duration) replaces any leftover. Charges: 52437 per landed Execute, 46916 per Slam, 71069 per Execute cast hit
  or miss (no spell_proc row, `Player::RemoveSpellMods`), 71072 per landed Slam (default spell_proc row, hit phase,
  spellmod required). The 4pc has no aura of its own (70847 is passive).

## Paladin

- **Vindication** procs at 3 PPM (spell_proc -9452) on landed damaging swings, casts and `NOT_A_PROC` triggered
  spells; its 26017 (67 at one point) rolls spell hit.
- **Crusader Strike** refreshes no judgement.
- **Seal of Vengeance**'s DoT stacks off white hits and Hammer of the Righteous; off Crusader Strike and Divine
  Storm only with `SpellTweaks.Enable` (`spell_tweaks_seal_dot_on_strikes` has no switch of its own).
- **Seal of Righteousness**'s 25742 damage is weapon speed × (2.2% AP + 4.4% whole spell power), rounded, not floored
  (`sealOfRighteousnessDamage`). **Retribution Aura**'s 54043 has `SPELL_ATTR7_NO_ATTACK_MISS`: its
  shield never misses.
- **Divine Storm resets** (70769, `registerDivineStormReset`) roll on landed white swings only (spell_proc's
  default done hit mask): the T10 2pc's 70765 at 40%; with mod-spell-tweaks' SQL (no switch), Improved
  Judgements at 20/40%, Divine Storm known or not. A conditions row on 70765 blocks the talent's under the
  2pc. 70769 is triggered and suppresses caster procs, so it raises no cast procs.
- **Swift Retribution** (mod-spell-tweaks SQL) adds 400 a point to Consecration's 113 tick base
  (`SPELLMOD_EFFECT1`), before spell power and attack power.
- **Improved Devotion Aura:** 3 points is the raid buff's improved state; 1–2 give every raider and pet under
  the best paladin's aura +204 / +409 armor (`improveDevotionAura`). Its 63514 adds 2% healing taken a point.
- **Crusade:** its first percent is aura 79 on all damage (`DamageDealtMultiplier`), its second DONE_VERSUS on
  humanoids, demons, undead and elementals, per target.
- **Reckoning**'s 20178 queues 32746's [extra attack](spell-data-and-timing.md#update-timing) on any white
  swing but a special, any outcome, using one of its 4 charges; 32746's own swing can't proc it.
- **Glyph of Reckoning** has a server script (mod-spell-tweaks) but no client data, so no player has it: Hand of
  Reckoning never deals damage (67485), and the sim registers nothing for it.
- **Ardent Defender** is a school absorb (`spell_pal_ardent_defender::Absorb`) on the whole hit as it reaches the
  absorbs:
  - A hit leaving health at or under 0, with 66233 down, is absorbed whole, and 66235 heals
    uint32(talent heal % × min(1, defense skill / 540)) of max health, defense read at the proc. Only the healing
    taken percents reach the heal: no damage class, no crit. 66235 links 66233 (120 s).
  - Otherwise a hit ending under 35% of max health loses the absorb percent (7/13/20) of the part under 35%, or
    of all of it when health was already under.
  - Sim shields absorb nothing, so there's no order to keep against Sacred Shield and Divine Aegis, which the
    server runs first.
- **Lay on Hands** (48788, on himself only) heals his whole max health, through the healing taken percents only,
  no crit, and gives 1950 mana (3900 with Glyph of Divinity). Cooldown 20 min, less 5 with its glyph and 2 a
  point of Improved Lay on Hands, whose 20233 / 20236 cut physical damage 10 / 20% for 15 s.
  - Forbearance or the 30 s Avenging Wrath marker blocks it, and it puts up both, as Divine Protection does; the
    DP/AW shared timer stands in for the marker.
  - The Prot Paladin default APL casts it under 25% health, mod-playerbots' critical health
    (`Playerbots.CriticalHealth`).
- **Holy Shock** (48825) casts 48821's heal on a friend, 48823's damage on anyone else (`spell_pal_holy_shock`).
- **Sacred Shield** (53601), one target at a time: 58597 goes on at the target's first hit taken (damage above 0),
  then at the first hit once a cooldown, starting at the proc, has passed. The cooldown is the aura's
  (`spell_pal_sacred_shield_dummy`): a refresh keeps it, a fresh aura (new target, or a recast after it ran out)
  has none. With no incoming damage the target counts as always hit: 58597 goes on with the aura, then once a
  cooldown (`core.HitTakenStandIn`).
  - The cooldown is 53601's effect 0 in seconds with Divine Guardian's +10% a point, whole: 6, 6, 7 s. Divine
    Guardian also adds 50% a point to both auras' durations.
  - 58597's +50% Flash of Light crit counts only on the paladin healing himself (`Unit::SpellTakenCritChance`
    looks it up cast by the healed unit). Its absorb: [damage and healing](damage-and-healing.md#healing).
- **Divine Favor**: +100% crit on the next Holy Light, Flash of Light or Holy Shock heal or damage that lands;
  its 2 min cooldown starts then (`SPELL_ATTR0_COOLDOWN_ON_EVENT`). **Divine Illumination**: -50% cost in every school but physical for 15 s (aura 72).
- **Holy talents:** Holy Power is 1% crit a point on every holy spell, melee and ranged class ones too. Sanctified
  Light is 2% crit a point on Holy Light and both Holy Shocks; Healing Light 4% a point (`SPELLMOD_DAMAGE`) on those
  and Flash of Light. Holy Guidance: 4% of intellect a point as spell power. Enlightened Judgements: 2% melee and
  spell hit a point. Spiritual Focus (no pushback) and Purifying Power (in no golden build) do nothing.
- **Light's Grace**: a landed Holy Light procs 31834 (33% a point): 0.5 s off the next Holy Light, 15 s. The Holy
  Light it sped up takes its charge as it finishes, unless its own proc refreshed it (`Aura::RefreshSpellMods`).
- **Infusion of Light** (`spell_pal_infusion_of_light`): a Holy Shock crit, heal or damage, gives 53672 / 54149 for
  15 s: 10% crit a point on the next Holy Light or 0.75 s a point off the next Flash of Light, used up by
  whichever it reached. A Flash of Light on a unit with anyone's Sacred Shield puts on 66922 instead
  ([damage and healing](damage-and-healing.md#healing)).
- **Illumination** (`spell_pal_illumination`): a crit of Holy Light, Flash of Light or Holy Shock's heal gives, at
  20% a point, 30% of its base cost (Holy Shock's: 48825's 18%) as 20272, each step whole.
- **Judgements of the Pure**: a landed judgement gives 53655 to 54153, 3% cast and attack haste a point (aura 193)
  for 60 s. Its 5% a point damage and DoT mods reach the seals, their judgements and 54158.
- **Seal of Wisdom / Light**: a judgement also casts 54158 (`spell_pal_judgement`: no effect-2 seal judgement).
  Melee hits, 54158 included (`SPELL_ATTR3_NOT_A_PROC`), roll 12 / 10 PPM off the main hand's speed for 4% of
  max mana / a self heal of 15% AP + 15% SP (no crit). Holy has a main hand for it but never swings.
- **Holy glyphs:** Holy Light's (54937) casts 54968 on the heal's target: 10% of the effective or final heal
  ([damage and healing](damage-and-healing.md#healing)) on the five
  lowest-health other living raid units (raid order among equals), no spell power, mods or crit. Flash of Light
  +5% crit; Holy Shock -1 s cooldown; Beacon of Light 90 s. While the seal is up: Seal of Wisdom's takes 5% off
  Holy Light, Flash of Light, Holy Shock and Beacon; Seal of Light's adds 5% (`SPELLMOD_DAMAGE`) to Holy Light,
  Flash of Light and Holy Shock's heal. Glyph of the Wise halves Seal of Wisdom's cost.
- **Holy sets:** T7 (Redemption Regalia) +10% Holy Shock crit; 5% off Holy Light's cost. T8 (Aegis Regalia): a Holy
  Shock crit puts Holy Mending 64891 on its target, 3 ticks of `int32(int32(heal × 15%) / 3)` with the healing done
  percents; Sacred Shield's absorb comes every 4 s, whatever Divine Guardian says. T9 (Turalyon's / Liadrin's
  Garb): Judgements of Light and Wisdom last 10 s longer; 66922's tick doubles. T10 (Lightsworn Garb): +35%
  healing done under Divine Illumination (71166); a Holy Shock heal gives Holiness 70757, 0.3 s off the next Holy Light's
  cast within 10 s; that Holy Light's hit uses up its one charge.
- **Healing librams:** Renewal takes 113 off Holy Light's cost; Tolerance adds 141 and the Resolute 160 to Holy Light, Mostly Holy
  Deeds 69 to Holy Shock's heal (`SPELLMOD_DAMAGE` flats, after every percent). Veracity: a Holy Light has 70%
  (8 s apart) for 234 spell power, 15 s (67364). Blinding Light: a Holy Shock heal gives a stack of 85 spell
  power, 3 stacks, 15 s (71192). The TBC librams aren't in db.json.
- Holy's rotation casts with no target go to the first target dummy. A judgement there isn't cast (the server
  refuses one on a friend): target the boss. Exorcism and damaging on-use items aren't cast there either.
- **Holy page** (`ui/holy_paladin/apls/default.apl.json`): Seal of Wisdom and Beacon on the tank before the pull,
  then Divine Illumination, Divine Favor, Beacon and Sacred Shield on the tank when gone, Judgement of Wisdom on the
  boss, Holy Shock on a unit missing over 3500, Divine Plea under 60% mana, Holy Light over 7000 missing, Flash of
  Light over 2500, all on the most hurt unit; nobody hurt, it waits. The tank takes the beacon, so heals on it copy
  nothing. Beacon copies the heal whole, so a heal that overhealed still puts its full amount on the beacon.
  - P1 to P4 gear is upstream's, all in the server catalog by tier; P5 swaps in the Ruby Sanctum cloak, bracers,
    belt, boots, one ring and a trinket. Every socket takes an Int gem: Int gains ~3.5 times Spell Power's HPS.
  - Libram of Renewal beats Tolerance and the Resolute at every phase, Veracity and Blinding Light at P2 to P5
    (its 113 mana off Holy Light outweighs the others), so every preset wears it.
  - Glyph of the Wise is the one minor glyph that does anything here (~300 mana off the pre-pull seal).
  - The page's request, 300 s, 3000 iterations, seed 424242, the page's incoming damage:

    | | preraid | P1 | P2 | P3 | P4 | P5 |
    |---|---|---|---|---|---|---|
    | Damage a second | 11000 | 11000 | 15500 | 18300 | 24200 | 25200 |
    | Effective / raw HPS | 8164 / 8605 | 9388 / 10405 | 14667 / 15220 | 17636 / 17979 | 23924 / 24395 | 24011 / 24677 |
    | Overheal | 5.1% | 9.8% | 3.6% | 1.9% | 1.9% | 2.7% |
    | Time to OOM (s out of mana) | 131 (36) | 166 (25) | 199 (12) | 208 (11) | 305 (1) | 231 (6) |

  - "Measure at my gear", effective HPS a point, gain (Int / SP / crit / MP5 / haste): P1 4.11 / 0.90 / 1.09 /
    4.06 / -0.40; P3 9.75 / 3.12 / 3.59 / 8.00 / 0.22; P5 11.54 / 2.83 / 4.30 / 10.35 / -1.12. Spirit gains 0 at
    every phase. Haste is about 0 or below while mana-bound; it gains only at P3 and P4 (+0.22, +0.35).
- **Judgement of Light**'s 20185 procs like Judgement of Wisdom's (15 PPM, landed damaging hits, no triggered
  casts): 20267 heals the attacker for 2% of his max health through his healing taken percents. Its original
  caster, the judging paladin, gets the healing and its threat, so the sim credits nobody.

## Rogue

- **Lightning Reflexes** is 9/16/23% melee speed (stock 4/7/10%), from mod-spell-tweaks' `spell_dbc` rows; the
  sim's table in `sim/rogue/talents.go` holds it, not serverdata.
- **Prey on the Weak:** a 2 s check puts on the 10 s 58670 while the rogue's health percent beats the target's,
  and only once it's gone, so it's down one check in six.
- **Hack and Slash** procs 1% a point with no ICD (spell_proc -13960), queuing an
  [extra attack](spell-data-and-timing.md#update-timing).
- **Hemorrhage**'s debuff goes on solo; its charges go on any landed hit on the target but poisons.
- **Honor Among Thieves** procs at the finish phase (spell_proc 51701), one roll a cast, so crit ticks give no
  combo point. Fan of Knives rolls once per hand; Mutilate's hands, poisons and Killing Spree are triggered
  casts of their own, each rolling (`CAN_PROC_FROM_PROCS`).
- **Master Poisoner** puts 45176 on the target for 15 s at each landed Deadly or Wound Poison: every attacker's crit
  chance on it goes up 1% a point (aura 197), not stacking with Heart of the Crusader or Totem of Wrath (spell_group
  1058; `MasterPoisonerDebuff`).
- **Tricks of the Trade** takes the first melee or ranged hit that deals damage, or Rupture or Garrote going on.
- **Glyph of Backstab:** a landed Backstab adds 2 s to Rupture (`extendRupture`).
  - With `GlyphOfBackstabTicks`: 6 s a Rupture cast, to the max duration too, so the seconds tick, at the
    interval Rupture went on with (haste isn't read again). 5 points: 11 ticks unhasted.
  - Stock: only the time left grows, while the aura would end within 5 s of its apply time plus max duration
    (three Backstabs), and ticks stop at max duration / amplitude. 5 points: 8 ticks, aura off at 22 s.
    Not modelled: a recast over a live Rupture keeps the server aura's first apply time, so it gets fewer or
    no extensions.

## Hunter

- **Ranged Weapon Specialization**, with a bow, gun or crossbow, covers every non-physical school and, of physical,
  only ranged attacks.
- **Hunter's Mark:** a weapon hit's weapon part reads the hunter's own ranged AP; the mark joins the
  creature-type bonus ([damage and healing](damage-and-healing.md#damage)). Kill Shot's 0.4 AP reads no mark,
  and its weapon part the weapon's own speed.
- **Chimera Shot - Serpent** (53353) ignores caster modifiers (no Mortal Shots, no Marked for Death) and deals
  int32(the sting's stored tick × 2, 2.8 with Glyph of Serpent Sting) × the target's damage taken as the
  sting's, truncated (`spell_hun_chimera_shot`). The stored tick is whole and keeps the done percents the
  sting went on with; Chimera Shot's refresh rereads only its AP. 53353's own hit takes a damage taken
  multiplier only below 1 (`SPELL_ATTR0_CU_NO_POSITIVE_TAKEN_BONUS`), so a bonus counts once and a reduction
  twice. Flat damage taken (Gift of Arthas) joins the tick at the sting's dot coefficient, ahead of the taken
  percents (`Spell.PeriodicFlatDamageTaken`).
- **Marked for Death** (mod-spell-tweaks' effect 3, aura 108 `SPELLMOD_IGNORE_ARMOR`) makes Auto, Multi-,
  Aimed, Silencing, Steady and Kill Shot ignore 15% of the armor a rank (`Spell.IgnoreArmorPct`,
  `markedForDeathIgnoreArmorPerRank`; [armor](damage-and-healing.md#damage)). No pet spell is in its mask.
- **Explosive Shot**'s base is doubled, every rank (mod-spell-tweaks): 772–928 a tick at rank 4, 650–782 at 3.
- **Hunting Party** rolls on each crit tick of Explosive Shot (53352, in spell_proc -53290's mask with
  `TRIGGERED_CAN_PROC`), never on its cast, at 33/66/100%.
- **Thrill of the Hunt** returns 40% of the shot's truncated base cost, a free Lock and Load shot's too.
- **Pin** (53548) is a root, so armor cuts its ticks. **Savage Rend** (53582) is a
  [bleed](damage-and-healing.md#damage), so armor cuts neither its first hit nor its ticks.
- **Explosive Trap** arms 1 s after it's laid and goes off on the next update after that (`GameObject::Update`).
  The delay counts only with the hunter in combat at the trap's first update, so one whose first update comes
  before the pull arms at once and waits for it (`sim/hunter/explosive_trap.go`).
- **Explosive Decoy** deals nothing: its creature casts 53273 only on death, and a boss never attacks it.
- **Haste:** mod-individual-progression's aura 89507 never changes the speed, so ranged haste is just the quiver's
  or ammo pouch's, which `Hunter.Options.quiver` picks (×1.15 by default), times Thori'dal's own ×1.15 (44972).
