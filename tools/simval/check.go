package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/serverdata"
)

// Tolerances: a computed chance has to land on the server's basis point, a rolled
// rate within 5 standard errors of the threshold it was rolled against, and a
// multiplier within a tenth of a percent.
const (
	maxBPDiff     = 1
	maxZ          = 5.0
	maxMultiplier = 0.001
)

func itoa(v int32) string { return strconv.Itoa(int(v)) }

// Check is one comparison between the sim and the server, ready to print.
type Check struct {
	Name   string
	Detail string
	Passed bool
}

func pass(name, detail string) Check { return Check{Name: name, Detail: detail, Passed: true} }
func fail(name, detail string) Check { return Check{Name: name, Detail: detail} }

func checkBP(name string, got, want int32) Check {
	detail := fmt.Sprintf("%d bp, server %d", got, want)
	if diff := got - want; diff <= maxBPDiff && diff >= -maxBPDiff {
		return pass(name, detail)
	}
	return fail(name, detail)
}

func checkMultiplier(name string, got, want float64) Check {
	detail := fmt.Sprintf("%.6f, server %.6f", got, want)
	if math.Abs(got-want) <= maxMultiplier {
		return pass(name, detail)
	}
	return fail(name, detail)
}

func checkSame(name, got, want string) Check {
	detail := fmt.Sprintf("%s, server %s", got, want)
	if got == want {
		return pass(name, detail)
	}
	return fail(name, detail)
}

// checkRate is a two-sided binomial test of a rolled count against the threshold
// the server rolled it with.
func checkRate(name string, count, iterations float64, chanceBP int32) Check {
	p := float64(chanceBP) / core.MaxRollBP
	observed := count / iterations
	stderr := math.Sqrt(max(p*(1-p), 1e-12) / iterations)
	z := (observed - p) / stderr

	detail := fmt.Sprintf("%.4f%% over %.0f rolls, expected %.4f%% (z %+.2f)", observed*100, iterations, p*100, z)
	if math.Abs(z) <= maxZ {
		return pass(name, detail)
	}
	return fail(name, detail)
}

// meleeInput rebuilds what the server fed its own table out of the two snapshots.
func meleeInput(rec record, attack attackSnapshot) core.MeleeTableInput {
	attacker, target := rec.Attacker, rec.Target

	return core.MeleeTableInput{
		AttackerLevel:    attacker.Level,
		AttackerSkill:    attack.WeaponSkillVsOther,
		AttackerMaxSkill: attacker.MaxSkillForOther,
		DefenderLevel:    target.LevelForOther,
		DefenderSkill:    target.DefenseSkill,
		DefenderMaxSkill: target.MaxSkillForOther,

		AttackerIsPlayerOrPet: attacker.IsPlayer || attacker.IsPet,
		DefenderIsPlayerOrPet: target.IsPlayer || target.IsPet,
		// The snapshot has no IsControlledByPlayer. A guardian attacker would need
		// it, but no guardian is four levels above the dummies, so none can crush.
		AttackerControlledByPlayer: attacker.IsPlayer || attacker.IsPet,
		DefenderIsPlayer:           target.IsPlayer,

		MissPct:  float32(target.attack(attack.Type).MissChanceTaken),
		DodgePct: float32(target.Defense.Dodge),
		ParryPct: float32(target.Defense.Parry),
		BlockPct: float32(target.Defense.Block),
		CritPct:  float32(attack.CritVsOther),

		HitPct:       float32(hitMod(attacker, attack.Type)),
		ExpertisePct: float32(attack.ExpertiseReduction),

		InFront:  target.OtherInFront,
		CanDodge: target.canDodge(),
		CanParry: target.canParry(),
		CanBlock: target.canBlock(),

		EnemyDodgeMultiplier: 1,
	}
}

func hitMod(unit unitSnapshot, attackType string) float64 {
	if attackType == "ranged" {
		return unit.HitMods.Ranged
	}
	return unit.HitMods.Melee
}

// CheckRecord runs every comparison a record supports.
func CheckRecord(rec record) []Check {
	switch rec.Command {
	case "taken":
		return checkWhite(rec)
	case "yellow", "spell":
		return checkSpell(rec)
	case "armor":
		return checkArmor(rec)
	case "procs":
		return checkProcs(rec)
	case "info":
		return checkInfo(rec)
	case "melee":
		return append(checkWhite(rec), checkWhiteDamage(rec)...)
	default:
		return nil
	}
}

func checkWhite(rec record) []Check {
	var server whiteTable
	if err := json.Unmarshal(rec.Derived, &server); err != nil {
		return []Check{fail("white table", err.Error())}
	}

	in := meleeInput(rec, rec.Attacker.attack(rec.attackType()))
	table := core.WhiteMeleeTableBP(in)

	// The module still derives glancingBp with the pre-727721cf8 formula, so the rolled rate is what
	// speaks for the server's real chance.
	glance := table.Glance
	glanceCheck := checkBP("white glancing", table.Glance, server.GlancingBp)
	if predatesGlancing(in, server.GlancingBp) {
		glanceCheck = pass("white glancing", fmt.Sprintf("%d bp, server derives %d with the old formula (the rolled rate checks it)",
			table.Glance, server.GlancingBp))
	}

	checks := []Check{
		checkBP("skill bonus", in.SkillBonusBP(), server.SkillBonus),
		checkBP("white miss", table.Miss, server.MissBp),
		checkBP("white dodge", table.Dodge, server.DodgeBp),
		checkBP("white parry", table.Parry, server.ParryBp),
		checkBP("white block", table.Block, server.BlockBp),
		glanceCheck,
		checkBP("white crushing", table.Crush, server.CrushingBp),
		checkBP("white crit", table.Crit, server.CritBp),
	}

	for _, rolled := range []struct {
		outcome  string
		chanceBP int32
	}{
		{"miss", table.Miss},
		{"dodge", table.Dodge},
		{"parry", table.Parry},
		{"block", table.Block},
		{"glancing", glance},
		{"crushing", table.Crush},
		{"crit", table.Crit},
	} {
		counts, ok := rec.Outcomes[rolled.outcome]
		if !ok {
			continue
		}
		// the derived glancing check can't see a sim that never glances (the module derives 0 at the
		// creature's level too), so any glance the server rolled is held against the sim's chance
		if rolled.chanceBP <= 0 && (rolled.outcome != "glancing" || counts.Count == 0) {
			continue
		}
		checks = append(checks, checkRate("rolled "+rolled.outcome, counts.Count, rec.Iterations, rolled.chanceBP))
	}

	return checks
}

// oldGlanceBP is the glancing chance the module's snapshot still derives (SimValidationSnapshot.cpp): only
// against a higher level creature, 10% plus 1% a skill point. The server rolls the 727721cf8 table.
func oldGlanceBP(in core.MeleeTableInput) int32 {
	if !in.AttackerIsPlayerOrPet || in.DefenderIsPlayerOrPet || in.AttackerLevel >= in.DefenderLevel {
		return 0
	}
	return min((10+in.DefenderSkill-min(in.AttackerSkill, in.AttackerMaxSkill))*100, 4000)
}

// predatesGlancing says whether a record's derived glancing chance is the module's old formula, not the sim's.
func predatesGlancing(in core.MeleeTableInput, serverBP int32) bool {
	table := core.WhiteMeleeTableBP(in).Glance
	return table != serverBP && oldGlanceBP(in) == serverBP
}

func checkSpell(rec record) []Check {
	var server spellDerived
	if err := json.Unmarshal(rec.Derived, &server); err != nil {
		return []Check{fail("spell table", err.Error())}
	}

	var checks []Check

	if server.Yellow != nil {
		attack := rec.Attacker.attack(rec.tableAttackType())
		// A ranged class spell that isn't a ranged weapon spell (a judgement) rolls with level*5 skill
		// whatever's equipped (Unit::MeleeSpellHitResult), which is also what the sim gives every player.
		if rec.Spell.DmgClass == dmgClassRanged && !rangedWeaponSpell(rec.Spell.ID) {
			attack.WeaponSkillVsOther = core.MaxSkill(rec.Attacker.Level)
		}
		in := meleeInput(rec, attack)
		opts := core.YellowOptions{
			Ranged:          rec.tableAttackType() == "ranged",
			NoActiveDefense: server.Yellow.NoActiveDefense,
			BlockedInTable:  server.Yellow.CanBlock,
			NoDodge:         !server.Yellow.CanDodge,
			NoParry:         !server.Yellow.CanParry,
		}

		// ALWAYS_HIT returns before the server picks an attack type, so its main hand is just a default
		if !server.Yellow.AlwaysHit {
			checks = append(checks, checkSame("table attack type", rec.tableAttackType(), server.Yellow.AttackType))
		}

		table := core.YellowMeleeTableBP(in, opts)
		if server.Yellow.AlwaysHit {
			// ALWAYS_HIT returns before the yellow table is rolled at all, so every threshold the
			// server derives, partial block included, stays 0.
			table = core.MeleeTableBP{}
		}
		checks = append(checks,
			checkBP("yellow miss", table.Miss, server.Yellow.MissBp),
			checkBP("yellow dodge", table.Dodge, server.Yellow.DodgeBp),
			checkBP("yellow parry", table.Parry, server.Yellow.ParryBp),
			checkBP("yellow block", table.Block, server.Yellow.BlockBp),
		)

		// The server derives the chance for every weapon class spell that can be actively defended
		// against, whatever its school, and only from the front. Physical ones are the only ones it
		// rolls (see the rolled partial block check below).
		var partial int32
		if rec.Target.OtherInFront && rec.Target.canBlock() && !server.Yellow.AlwaysHit && !server.Yellow.NoActiveDefense {
			partial = core.PartialBlockBP(
				float32(rec.Target.Defense.Block),
				core.MaxSkill(rec.Attacker.Level),
				core.MaxSkill(rec.Target.Level))
		}
		checks = append(checks, checkBP("partial block", partial, int32(server.Yellow.PartialBlockChance*100)))
		if rec.PartialBlock.Rolled && partial > 0 {
			checks = append(checks, checkRate("rolled partial block", rec.PartialBlock.Count, rec.Iterations, partial))
		}

		// critDone is the sheet crit, critTaken what the skill difference leaves
		// of it (GetCritChanceFromSkillDiff). Magic class spells have their own cut
		// in the magic branch. A spell that can't crit has neither.
		suppression := core.MeleeCritSuppressionPct(rec.Attacker.MaxSkillForOther, rec.Target.DefenseSkill, rec.Target.IsPlayer)
		if capable, _ := critCapable(rec.Spell.ID); !capable {
			suppression = 0
		}
		serverCut := server.CritDone - server.CritTaken
		cut := checkMultiplier("crit suppression", suppression, serverCut)
		checks = append(checks, cut)
	}

	if server.Magic != nil {
		var miss int32
		if !server.Magic.AutoHit {
			levelDiff := rec.Target.LevelForOther - rec.Attacker.LevelForOther
			miss = core.SpellMissBP(levelDiff, float32(rec.Attacker.HitMods.Spell), rec.Target.IsPlayer)
		}
		checks = append(checks, checkBP("spell miss threshold", miss, server.Magic.MissThreshold))

		// SpellTakenCritChance cuts a harmful magic class spell on a creature by how many levels it
		// reads above the caster. A spell that can't crit has neither crit chance.
		if rec.Spell.DmgClass == dmgClassMagic {
			suppression := 0.0
			if capable, _ := critCapable(rec.Spell.ID); capable && !rec.Target.IsPlayer && !rec.Spell.Positive {
				suppression = core.SpellCritSuppressionPct(rec.Target.LevelForOther - rec.Attacker.Level)
			}
			cut := checkMultiplier("spell crit suppression", suppression, server.CritDone-server.CritTaken)
			checks = append(checks, cut)
		}

		// A positive spell never rolls the table against a target that isn't hostile, which the dummies
		// (faction 7) aren't, so nothing was rolled to count.
		if counts, ok := rec.HitResults["miss"]; ok && miss > 0 && !rec.positiveAtDummy() {
			checks = append(checks, checkRate("rolled spell miss", counts.Count, rec.Iterations, miss))
		}
	}

	// Physical spells never resist; the server still reports a number for them,
	// but it is the 75% cap read off armor.
	if !rec.physical() {
		checks = append(checks, checkResists(rec, server)...)
	}

	return checks
}

func checkResists(rec record, server spellDerived) []Check {
	// The server reports the chance both ways: without the spell, which is what
	// the partial resist buckets are built from, and with it, which is what a
	// binary spell folds into its hit roll instead.
	partial := core.EffectiveResistChance(0, 0, rec.Attacker.Level, rec.Target.Level, false)
	checks := []Check{checkMultiplier("average resist", partial, server.EffectiveResist)}

	if rec.Spell.Binary {
		binary := core.EffectiveResistChance(0, 0, rec.Attacker.Level, rec.Target.Level, true)
		checks = append(checks, checkMultiplier("binary resist", binary, server.EffectiveResistWithSpell))
	}

	if rec.Resists == nil {
		return checks
	}

	// A binary spell folds its resist into the hit roll, so whatever lands takes full damage: one
	// bucket, no distribution to compare.
	if !server.PartialResistsApply {
		if len(rec.Resists.Buckets) > 0 {
			checks = append(checks, checkRate("no partial resists", rec.Resists.Buckets[0], rec.Iterations, core.MaxRollBP))
		}
		return checks
	}

	buckets := core.ResistBuckets(partial)
	for i, count := range rec.Resists.Buckets {
		if i >= len(buckets) || (count == 0 && buckets[i] == 0) {
			continue
		}
		checks = append(checks, checkRate(
			fmt.Sprintf("rolled %d%% resist", i*10), count, rec.Iterations, int32(buckets[i]*core.MaxRollBP)))
	}

	checks = append(checks, checkMultiplier("mean resisted", partial, rec.Resists.MeanResistedFraction))
	return checks
}

func checkArmor(rec record) []Check {
	var checks []Check
	for i, scenario := range rec.Scenarios {
		checks = append(checks, checkMultiplier(
			fmt.Sprintf("armor scenario %d (%.0f armor)", i+1, scenario.Armor),
			armorMultiplier(rec, scenario.Armor), scenario.Multiplier))
	}
	return checks
}

// armorMultiplier is what the target's armor leaves of the attacker's physical damage
// (Unit::CalcArmorReducedDamage). Battle Stance and the like add to what the rating gives, all of it
// capped by the victim's level rather than the attacker's.
func armorMultiplier(rec record, armor float64) float64 {
	var attacker core.Unit
	attacker.PseudoStats.BonusArmorPenPct = rec.Attacker.ArmorPenAuraPct
	attacker.PseudoStats.ArmorPenRatingPerPercent = core.CombatRatingBase[core.CRArmorPenetration]
	if class, ok := classes[rec.Attacker.Class]; ok && rec.Attacker.IsPlayer {
		attacker.PseudoStats.ArmorPenRatingPerPercent = core.RatingPerPercent(class.class, core.CRArmorPenetration)
	}
	armorPen, _ := rec.Attacker.rating("armorPenetration")

	reducible := core.ArmorPenetrationCap(armor, rec.Target.Level)
	return core.ArmorMultiplier(armor-reducible*attacker.ArmorPenetrationPercentage(armorPen), rec.Attacker.Level)
}

const (
	spellFamilyHunter = 9
	// FamilyFlags[1] bit of the hunter pets' own abilities (Growl, Claw, Cower)
	hunterFlagPetAbility = 0x10000000
)

// rangedWeaponSpell is SpellInfo::IsRangedWeaponSpell without its equipped item mask, which serverdata
// lacks and which never decides it alone for a ranged class spell in the spelldump. An id serverdata
// lacks counts as one, so it keeps the weapon's own skill.
func rangedWeaponSpell(spellID int32) bool {
	spell := serverdata.SpellByID(spellID)
	if spell == nil {
		return true
	}
	return spell.Family == spellFamilyHunter && spell.FamilyFlags[1]&hunterFlagPetAbility == 0 ||
		spell.Flags&serverdata.FlagUsesRangedSlot != 0
}
