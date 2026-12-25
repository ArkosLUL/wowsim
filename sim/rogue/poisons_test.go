package rogue

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// poisonRogue is a started iteration of a two dagger rogue who only swings, with no poison on the daggers.
func poisonRogue(t *testing.T, talents string, debuffs *proto.Debuffs) (*core.Simulation, *Rogue, *core.Unit) {
	t.Helper()
	gear := &proto.EquipmentSpec{}
	for range proto.ItemSlot_ItemSlotRanged + 1 {
		gear.Items = append(gear.Items, &proto.ItemSpec{})
	}
	gear.Items[proto.ItemSlot_ItemSlotMainHand].Id = testDaggerMH
	gear.Items[proto.ItemSlot_ItemSlotOffHand].Id = testDaggerOH
	player := &proto.Player{
		Race:          proto.Race_RaceHuman,
		Class:         proto.Class_ClassRogue,
		TalentsString: talents,
		Equipment:     gear,
		Glyphs:        &proto.Glyphs{},
		Spec:          &proto.Player_Rogue{Rogue: &proto.Rogue{Options: &proto.Rogue_Options{ApplyPoisonsManually: true}}},
		Rotation:      core.APLRotationFromJsonString(`{"type":"TypeAPL","priorityList":[]}`),
	}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 60
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, debuffs),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101},
	})
	sim.Reset()
	sim.PrePull()
	return sim, sim.Raid.Parties[0].Players[0].(*Rogue), sim.Encounter.TargetUnits[0]
}

func land(t *testing.T, sim *core.Simulation, spell *core.Spell, target *core.Unit) {
	t.Helper()
	for range 100 {
		misses := spell.SpellMetrics[target.UnitIndex].Misses
		spell.Cast(sim, target)
		if spell.SpellMetrics[target.UnitIndex].Misses == misses {
			return
		}
	}
	t.Fatalf("%v never landed", spell.ActionID)
}

// spell_bonus_data's attack power share of the level 80 poisons, whole points per dose.
func TestPoisonAttackPowerShares(t *testing.T) {
	sim, rogue, target := poisonRogue(t, AssassinationTalents, &proto.Debuffs{})
	if got := rogue.InstantPoison[NormalProc].Direct.AP; got != 0.09 {
		t.Errorf("Instant Poison takes %v of the attack power, want 0.09", got)
	}
	if got := rogue.WoundPoison[NormalProc].Direct.AP; got != 0.036 {
		t.Errorf("Wound Poison takes %v of the attack power, want 0.036", got)
	}

	rogue.AddStatsDynamic(sim, stats.Stats{stats.AttackPower: 5000})
	land(t, sim, rogue.DeadlyPoison, target)
	dot := rogue.DeadlyPoison.Dot(target)
	if got, want := dot.SnapshotBaseDamage, 74+math.Floor(0.027*rogue.DeadlyPoison.MeleeAttackPower()); got != want {
		t.Errorf("a Deadly Poison dose ticks for %v before the multipliers, want %v", got, want)
	}
}

// 45176 is a debuff on the poison's victim that raises crit taken from every attacker, in the same
// spell_group as Heart of the Crusader and Totem of Wrath. Losing the poison doesn't take it off.
func TestMasterPoisonerCritTaken(t *testing.T) {
	want := 3 * core.CritRatingPerCritChance
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

	for _, name := range []string{"Deadly", "Wound"} {
		sim, rogue, target := poisonRogue(t, AssassinationTalents, &proto.Debuffs{})
		if rogue.Talents.MasterPoisoner != 3 {
			t.Fatalf("AssassinationTalents have %d points of Master Poisoner, want 3", rogue.Talents.MasterPoisoner)
		}
		poison := rogue.DeadlyPoison
		if name == "Wound" {
			poison = rogue.WoundPoison[NormalProc]
		}
		crit := rogue.GetStats()
		land(t, sim, poison, target)
		if got := target.PseudoStats.BonusCritRatingTaken; !near(got, want) {
			t.Errorf("%s Poison: %.2f crit rating taken by the target, want %.2f", name, got, want)
		}
		if got := rogue.GetStats(); !near(got[stats.MeleeCrit], crit[stats.MeleeCrit]) || !near(got[stats.SpellCrit], crit[stats.SpellCrit]) {
			t.Errorf("%s Poison: the rogue's own crit went from %v/%v to %v/%v", name,
				crit[stats.MeleeCrit], crit[stats.SpellCrit], got[stats.MeleeCrit], got[stats.SpellCrit])
		}

		rogue.DeadlyPoison.Dot(target).Cancel(sim)
		if got := target.PseudoStats.BonusCritRatingTaken; !near(got, want) {
			t.Errorf("%s Poison: %.2f crit rating taken after Envenom eats Deadly Poison, want %.2f", name, got, want)
		}
	}

	sim, rogue, target := poisonRogue(t, AssassinationTalents, &proto.Debuffs{HeartOfTheCrusader: true, TotemOfWrath: true})
	if got := target.PseudoStats.BonusCritRatingTaken; !near(got, want) {
		t.Fatalf("%.2f crit rating taken with the raid's debuffs, want %.2f", got, want)
	}
	land(t, sim, rogue.DeadlyPoison, target)
	if got := target.PseudoStats.BonusCritRatingTaken; !near(got, want) {
		t.Errorf("%.2f crit rating taken with Master Poisoner on top of the raid's debuffs, want %.2f", got, want)
	}

	_, _, target = poisonRogue(t, "", &proto.Debuffs{MasterPoisoner: true})
	if got := target.PseudoStats.BonusCritRatingTaken; !near(got, want) {
		t.Errorf("%.2f crit rating taken with the raid's Master Poisoner, want %.2f", got, want)
	}
}

// The debuff lasts 15 s from the last poison that landed, whichever it was.
func TestMasterPoisonerLastsFromTheLastPoison(t *testing.T) {
	sim, rogue, target := poisonRogue(t, AssassinationTalents, &proto.Debuffs{})
	at := func(when time.Duration, do func(*core.Simulation)) {
		sim.AddPendingAction(&core.PendingAction{NextActionAt: when, Priority: core.ActionPriorityLow, OnAction: do})
	}
	taken := map[time.Duration]bool{}
	poison := func(sim *core.Simulation) { land(t, sim, rogue.DeadlyPoison, target) }
	look := func(sim *core.Simulation) { taken[sim.CurrentTime] = target.PseudoStats.BonusCritRatingTaken > 0 }
	at(1*time.Second, poison)
	at(10*time.Second, poison)
	at(24*time.Second, look)
	at(26*time.Second, look)
	for sim.CurrentTime < 30*time.Second && !sim.Step() {
	}
	if !taken[24*time.Second] || taken[26*time.Second] {
		t.Errorf("Deadly Poison at 1 and 10 s: crit taken raised at 24 s %v, at 26 s %v, want true and false", taken[24*time.Second], taken[26*time.Second])
	}
}
