package core

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core/serverdata"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// newSuppressionCaster is an attacker of the given type and level with a 40% crit sheet.
func newSuppressionCaster(unitType UnitType, asPet bool) *Unit {
	return &Unit{
		Type:          unitType,
		Level:         80,
		SummonedAsPet: asPet,
		stats: stats.Stats{
			stats.MeleeCrit: 40 * CritRatingPerCritChance,
			stats.SpellCrit: 40 * CritRatingPerCritChance,
		},
		PseudoStats: newPseudoStats(),
	}
}

func newSuppressionTarget(level int32, worldBoss bool) *Unit {
	return &Unit{Type: EnemyUnit, Level: level, IsWorldBoss: worldBoss, PseudoStats: newPseudoStats()}
}

// Every attacker the sim has loses 4.8% crit against a +3 boss on a white or melee/ranged class
// hit (GetCritChanceFromSkillDiff), where the old 0.04% a point took 0.6%.
func TestPhysicalCritSuppressionHitsEveryAttacker(t *testing.T) {
	for _, tc := range []struct {
		name     string
		attacker *Unit
	}{
		{"player", newSuppressionCaster(PlayerUnit, false)},
		{"pet", newSuppressionCaster(PetUnit, true)},
		{"guardian", newSuppressionCaster(PetUnit, false)},
	} {
		for _, target := range []struct {
			name string
			unit *Unit
			want float64
		}{
			{"+3 boss", newSuppressionTarget(83, true), 0.352},
			{"+2 creature", newSuppressionTarget(82, false), 0.40 - 0.012},
			{"+1 creature", newSuppressionTarget(81, false), 0.40 - 0.006},
			{"same level", newSuppressionTarget(80, false), 0.40},
		} {
			spell := &Spell{Unit: tc.attacker, SpellMetrics: make([]SpellMetrics, 1)}
			got := spell.PhysicalCritChance(NewAttackTable(tc.attacker, target.unit))
			if math.Abs(got-target.want) > 1e-9 {
				t.Errorf("%s vs %s: crit = %.4f, want %.4f", tc.name, target.name, got, target.want)
			}
		}
	}
}

// SpellTakenCritChance cuts a harmful magic spell on a creature: 0.3% at +2 levels, 2.1% at +3.
// Totems and pets cast at their own level, so they take the same cut.
func TestSpellCritSuppressionOnTheSpellPath(t *testing.T) {
	for _, caster := range []struct {
		name string
		unit *Unit
	}{
		{"player", newSuppressionCaster(PlayerUnit, false)},
		{"totem or pet", newSuppressionCaster(PetUnit, false)},
	} {
		for _, tc := range []struct {
			name   string
			target *Unit
			want   float64
		}{
			{"+3 boss", newSuppressionTarget(83, true), 0.40 - 0.021},
			{"world boss template level 80", newSuppressionTarget(80, true), 0.40 - 0.021},
			{"+2 creature", newSuppressionTarget(82, false), 0.40 - 0.003},
			{"+1 creature", newSuppressionTarget(81, false), 0.40},
			{"same level", newSuppressionTarget(80, false), 0.40},
		} {
			spell := &Spell{Unit: caster.unit, SpellSchool: SpellSchoolFire}
			if got := spell.SpellCritChance(tc.target); math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("%s vs %s: spell crit = %.4f, want %.4f", caster.name, tc.name, got, tc.want)
			}
		}
	}
}

// A positive spell, or one on a player, isn't cut.
func TestSpellCritSuppressionSkipsPositiveSpellsAndPlayers(t *testing.T) {
	caster := newSuppressionCaster(PlayerUnit, false)
	boss := newSuppressionTarget(83, true)

	positive := &Spell{Unit: caster, serverSpell: &serverdata.Spell{Flags: serverdata.FlagPositive}}
	if got := positive.SpellCritChance(boss); math.Abs(got-0.40) > 1e-9 {
		t.Errorf("positive spell crit = %.4f, want 0.40", got)
	}

	harmful := &Spell{Unit: caster}
	player := &Unit{Type: PlayerUnit, Level: 83, PseudoStats: newPseudoStats()}
	if got := harmful.SpellCritChance(player); math.Abs(got-0.40) > 1e-9 {
		t.Errorf("spell crit on a player = %.4f, want 0.40", got)
	}

	// below 0 stays below 0, as the server reports it
	noCrit := newSuppressionCaster(PlayerUnit, false)
	noCrit.stats = stats.Stats{}
	if got := (&Spell{Unit: noCrit}).SpellCritChance(boss); math.Abs(got+0.021) > 1e-9 {
		t.Errorf("spell crit at 0%% rating = %.4f, want -0.021", got)
	}
}

// A glance rolls its own 20 to 30% cut against a +3 boss, so the damage kept spreads over
// 0.70 to 0.80 where it was always 0.70.
func TestGlancingDamageRollsPerGlance(t *testing.T) {
	sim := newOutcomeSim()
	spell, defender, attackTable := newOutcomePair(0)

	seen := map[float64]int{}
	var total float64
	glances := 0
	for i := 0; i < 200_000; i++ {
		result := &SpellResult{Target: defender, Damage: 10000}
		spell.OutcomeMeleeWhite(sim, result, attackTable)
		if result.Outcome != OutcomeGlance {
			continue
		}
		kept := math.Round(result.Damage) / 10000
		if kept < 0.70-1e-9 || kept > 0.80+1e-9 {
			t.Fatalf("glance kept %.4f of the damage, want 0.70 to 0.80", kept)
		}
		seen[kept]++
		total += kept
		glances++
	}

	if len(seen) != 11 {
		t.Errorf("distinct glance multipliers = %d, want 11", len(seen))
	}
	if mean := total / float64(glances); math.Abs(mean-0.75) > 0.002 {
		t.Errorf("mean kept = %.4f, want 0.75", mean)
	}
}

// Same-level creatures glance now (6%), for 1 to 10% off.
func TestGlancingAgainstASameLevelCreature(t *testing.T) {
	sim := newOutcomeSim()
	spell, _, _ := newOutcomePair(0)
	defender := newSuppressionTarget(80, false)
	defender.PseudoStats.CanBlock = true
	attackTable := NewAttackTable(spell.Unit, defender)

	const iterations = 200_000
	glances := 0
	for i := 0; i < iterations; i++ {
		result := &SpellResult{Target: defender, Damage: 10000}
		spell.OutcomeMeleeWhite(sim, result, attackTable)
		if result.Outcome != OutcomeGlance {
			continue
		}
		glances++
		if kept := result.Damage / 10000; kept < 0.90-1e-6 || kept > 0.99+1e-6 {
			t.Fatalf("glance kept %.4f of the damage, want 0.90 to 0.99", kept)
		}
	}
	if got := float64(glances) / iterations; math.Abs(got-0.06) > 0.003 {
		t.Errorf("glance rate = %.4f, want 0.06", got)
	}
}

// A creature below the attacker never gets glanced, a +1 one 12% of the time, and the chance stops at 40%.
func TestGlancingNeedsACreatureAtOrAboveTheAttackersLevel(t *testing.T) {
	player := newSuppressionCaster(PlayerUnit, false)
	for _, tc := range []struct {
		level int32
		want  int32
	}{
		{79, 0},
		{81, 1200},
		{86, 4000},
	} {
		if got := GlanceBP(NewAttackTable(player, newSuppressionTarget(tc.level, false)).meleeTableInput()); got != tc.want {
			t.Errorf("glance vs a level %d creature = %d, want %d", tc.level, got, tc.want)
		}
	}
}

// A cast that is positive on the server can deal the damage as a harmful spell (the trap's 49067 lays 49065,
// Penance's 53007 casts 53000), and the cut follows the damage. A harmful damage spell stays cut when its
// values come from the positive cast (Death Coil's 47632 reads 49895).
func TestSpellCritCutFollowsTheSpellThatDealsTheDamage(t *testing.T) {
	var trap, penance, cast, coil *Spell
	_, a := newTickTestSim(t, 0, 0, func(a *timingTestAgent) {
		trap = a.RegisterSpell(SpellConfig{
			ActionID:    ActionID{SpellID: 49067},
			SpellSchool: SpellSchoolFire,
			ProcMask:    ProcMaskSpellDamage,
			Direct:      SpellEffect{Effect: 0, FromSpellID: 49065, Min: 532, Max: 680, AP: 0.1},
		})
		penance = a.RegisterSpell(SpellConfig{
			ActionID:    ActionID{SpellID: 53007},
			SpellSchool: SpellSchoolHoly,
			ProcMask:    ProcMaskSpellDamage,
			Flags:       SpellFlagChanneled,
			Dot: DotConfig{
				Aura:          Aura{Label: "Penance"},
				NumberOfTicks: 2,
				TickLength:    time.Second,
				TicksCanCrit:  false,
				Tick:          SpellEffect{FromSpellID: 53000, Effect: 0, Min: 375, Max: 375, SP: 0.1905},
			},
		})
		coil = a.RegisterSpell(SpellConfig{
			ActionID:    ActionID{SpellID: 47632},
			SpellSchool: SpellSchoolShadow,
			ProcMask:    ProcMaskSpellDamage,
			Direct:      SpellEffect{Effect: 0, FromSpellID: 49895, Min: 443, Max: 443, AP: 0.15},
		})
		cast = a.RegisterSpell(SpellConfig{
			ActionID:    ActionID{SpellID: 49067}.WithTag(1),
			SpellSchool: SpellSchoolFire,
			ProcMask:    ProcMaskSpellDamage,
		})
	})
	target := a.CurrentTarget

	for name, spell := range map[string]*Spell{"trap explosion": trap, "Penance bolt": penance, "Death Coil": coil} {
		if got := spell.spellCritSuppression(target); math.Abs(got-0.021) > 1e-9 {
			t.Errorf("%s: cut = %.4f, want 0.021", name, got)
		}
	}
	// no damage effect of its own to follow: the cast's own positive data decides
	if sd := cast.ServerSpell(); sd == nil || sd.Flags&serverdata.FlagPositive == 0 {
		t.Fatalf("test setup: 49067 should be positive on the server")
	}
	if got := cast.spellCritSuppression(target); got != 0 {
		t.Errorf("positive cast without a damage spell: cut = %.4f, want 0", got)
	}
}

// A boss's crit against a player keeps the 0.04% a point, whatever the player's defense: 5% less 35 points of
// skill over the boss's 415.
func TestBossCritAgainstAPlayerKeepsTheOldSlope(t *testing.T) {
	boss := newSuppressionTarget(83, true)
	boss.Type = EnemyUnit
	boss.stats = stats.Stats{stats.MeleeCrit: 5 * CritRatingPerCritChance}
	player := &Unit{Type: PlayerUnit, Level: 80, PseudoStats: newPseudoStats()}
	player.PseudoStats.BonusDefenseSkill = 50

	spell := &Spell{Unit: boss}
	got := spell.enemyCritChance(NewAttackTable(boss, player))
	if want := 0.05 - 35*0.0004; math.Abs(got-want) > 1e-9 {
		t.Errorf("boss crit vs a defense 450 player = %.4f, want %.4f", got, want)
	}
}
