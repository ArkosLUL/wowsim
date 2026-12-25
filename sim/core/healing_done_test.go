package core

import (
	"slices"
	"testing"
	"time"
)

// Unit::SpellHealingBonusDone multiplies a hot's base by the caster's healing done percents in float32, then by its
// SPELLMOD_DOT percents, as the hot goes on. A percent that comes mid-hot counts from the next application.
func TestAHotKeepsTheHealingDonePercentsItWentOnWith(t *testing.T) {
	var hot *Spell
	base, multiplier := 1000., 1.2999
	var ticks []float64
	sim, a := newTickTestSim(t, 0, 0, func(a *timingTestAgent) {
		hot = a.RegisterSpell(SpellConfig{
			ActionID:         ActionID{SpellID: testSpellNoServerData},
			SpellSchool:      SpellSchoolHoly,
			ProcMask:         ProcMaskSpellHealing,
			Flags:            SpellFlagHelpful,
			DamageMultiplier: 1,
			Hot: DotConfig{
				Aura:          Aura{Label: "hot"},
				NumberOfTicks: 3,
				TickLength:    time.Second,
				TicksCanCrit:  false,
				OnSnapshot: func(_ *Simulation, _ *Unit, dot *Dot, _ bool) {
					dot.SnapshotHot(base, multiplier, 0)
				},
				OnTick: func(sim *Simulation, target *Unit, dot *Dot) {
					ticks = append(ticks, dot.CalcSnapshotHealing(sim, target, dot.OutcomeTick).Damage)
				},
			},
		})
		a.AddHealingDonePct(3)
	})
	sim.PrePull()

	// 1000 × 1.03 × 1.2999 = 1338.9, and 1000 × 1.236 × 1.2999 = 1606.7 for the one Avenging Wrath's 20% is up for
	at(sim, ms(10), func(sim *Simulation) { hot.Hot(&a.Unit).Apply(sim) })
	at(sim, ms(1500), func(*Simulation) { a.AddHealingDonePct(20) })
	at(sim, ms(3200), func(sim *Simulation) { hot.Hot(&a.Unit).Apply(sim) })
	at(sim, ms(4500), func(*Simulation) { a.RemoveHealingDonePct(20) })
	runUntil(sim, ms(6300))
	if want := []float64{1338, 1338, 1338, 1606, 1606, 1606}; !slices.Equal(ticks, want) {
		t.Errorf("ticks %v, want %v", ticks, want)
	}

	// 225 × 1.04f is 233.99998 in float32, so 233
	a.RemoveHealingDonePct(3)
	a.AddHealingDonePct(4)
	base, multiplier, ticks = 225, 1, nil
	at(sim, ms(7000), func(sim *Simulation) { hot.Hot(&a.Unit).Apply(sim) })
	runUntil(sim, ms(8100))
	if len(ticks) != 1 || ticks[0] != 233 {
		t.Errorf("ticks %v of an amount of 225 under 4%%, want 233 (float64 would give 234)", ticks)
	}
}

// Unit::GetTotalAuraMultiplier adds each aura's percent with AddPct in float32: 3% then 4% is 1.0712.
func TestHealingDoneMultiplierIsTheServersFloat32(t *testing.T) {
	unit := &Unit{}
	if got := unit.HealingDonePctMultiplier(); got != 1 {
		t.Errorf("no aura: %v, want 1", got)
	}
	unit.AddHealingDonePct(3)
	unit.AddHealingDonePct(4)
	unit.AddHealingDonePct(0)
	if got := unit.HealingDonePctMultiplier(); got != float32(1.0712) {
		t.Errorf("3%% and 4%%: %v, want 1.0712", got)
	}
	unit.RemoveHealingDonePct(3)
	if got := unit.HealingDonePctMultiplier(); got != float32(1.04) {
		t.Errorf("4%% left: %v, want 1.04", got)
	}
}
