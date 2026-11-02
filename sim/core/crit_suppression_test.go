package core

import (
	"math"
	"testing"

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

// A +1 creature glances 12% of the time, and a lower
// one never does.
func TestGlancingStopsAboveTheAttackersLevel(t *testing.T) {
	player := newSuppressionCaster(PlayerUnit, false)
	if got := GlanceBP(NewAttackTable(player, newSuppressionTarget(79, false)).meleeTableInput()); got != 0 {
		t.Errorf("glance vs a lower level creature = %d, want 0", got)
	}
	if got := GlanceBP(NewAttackTable(player, newSuppressionTarget(81, false)).meleeTableInput()); got != 1200 {
		t.Errorf("glance vs a +1 creature = %d, want 1200", got)
	}
}
