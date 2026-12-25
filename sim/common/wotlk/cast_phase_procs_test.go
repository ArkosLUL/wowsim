package wotlk_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/druid/feral"
)

func init() {
	feral.RegisterFeralDruid()
}

const castPhaseFireTalents = "23000503110003-0055030012303331053120301351"

// castPhaseMage is a mage wearing only item against three bosses, so a hit is missed about one time in six.
func castPhaseMage(t *testing.T, slot proto.ItemSlot, item *proto.ItemSpec) (*core.Simulation, *core.Character) {
	t.Helper()
	return castPhaseSim(t, &proto.Player{
		Race:          proto.Race_RaceTroll,
		Class:         proto.Class_ClassMage,
		TalentsString: castPhaseFireTalents,
		Spec:          &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{}}},
	}, slot, item)
}

func castPhaseSim(t *testing.T, player *proto.Player, slot proto.ItemSlot, item *proto.ItemSpec) (*core.Simulation, *core.Character) {
	t.Helper()
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[slot] = item
	player.Equipment = &proto.EquipmentSpec{Items: items}
	player.Consumes = &proto.Consumes{}
	player.Rotation = core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": []}`)
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Targets = []*proto.Target{core.NewDefaultTarget(), core.NewDefaultTarget(), core.NewDefaultTarget()}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101},
	})
	sim.Reset()
	return sim, sim.Raid.Parties[0].Players[0].GetCharacter()
}

// An aura whose spell_proc entry takes only the cast phase rolls once a cast, whatever the cast hits, and with
// SPELL_ATTR3_CAN_PROC_FROM_PROCS or PROC_ATTR_TRIGGERED_CAN_PROC a triggered cast (a Blizzard tick) too. A dot's
// tick is a hit phase event, so it gives nothing.
func TestCastPhaseProcsRollPerCast(t *testing.T) {
	const casts = 4000
	for _, c := range []struct {
		name   string
		slot   proto.ItemSlot
		item   *proto.ItemSpec
		buff   int32
		chance float64
	}{
		{"Abyssal Rune", proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 47213}, 67669, 0.25},
		{"Charred Twilight Scale", proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 54572}, 75466, 0.1},
		{"Charred Twilight Scale H", proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 54588}, 75473, 0.1},
		{"Black Magic", proto.ItemSlot_ItemSlotMainHand, &proto.ItemSpec{Id: 40396, Enchant: 3790}, 59626, 0.35},
	} {
		sim, character := castPhaseMage(t, c.slot, c.item)
		target := sim.GetTargetUnit(0)
		buff := character.GetAuraByID(core.ActionID{SpellID: c.buff})
		if buff == nil {
			t.Fatalf("%s: no aura %d", c.name, c.buff)
		}
		procs := func(do func()) (n int) {
			for range casts {
				buff.Deactivate(sim)
				buff.Icd.Reset()
				do()
				if buff.IsActive() {
					n++
				}
			}
			return n
		}

		tick := character.GetSpell(core.ActionID{SpellID: 42938})
		if got := float64(procs(func() { tick.Cast(sim, target) })) / casts; math.Abs(got-c.chance) > 0.04 {
			t.Errorf("%s: %.3f procs per Blizzard tick on three targets, want %.2f", c.name, got, c.chance)
		}

		dot := character.GetSpell(core.ActionID{SpellID: 55360}).Dot(target)
		dot.Apply(sim)
		if got := procs(func() { dot.TickOnce(sim) }); got != 0 {
			t.Errorf("%s: %d procs in %d Living Bomb ticks, want none", c.name, got, casts)
		}
	}
}

// Without SPELL_ATTR3_CAN_PROC_FROM_PROCS a cast-phase aura takes only what the player casts, so Living Bomb's
// explosion gives Elemental Focus Stone (65005) nothing.
func TestElementalFocusStoneIgnoresTriggeredCasts(t *testing.T) {
	const casts = 4000
	sim, character := castPhaseMage(t, proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 45866})
	buff := character.GetAuraByID(core.ActionID{SpellID: 65004})
	procs := func(id int32) (n int) {
		spell := character.GetSpell(core.ActionID{SpellID: id})
		for range casts {
			buff.Deactivate(sim)
			buff.Icd.Reset()
			character.OnCastComplete(sim, spell)
			if buff.IsActive() {
				n++
			}
		}
		return n
	}
	if got := procs(55362); got != 0 {
		t.Errorf("Living Bomb's explosion procced it %d times, want none", got)
	}
	if got := float64(procs(55360)) / casts; math.Abs(got-0.1) > 0.03 {
		t.Errorf("%.3f procs per Living Bomb cast, want 0.10", got)
	}
}

// 65007 is cast phase only: a stack a cast, none for a tick or a triggered cast.
func TestEyeOfTheBroodmotherStacksPerCast(t *testing.T) {
	sim, character := castPhaseMage(t, proto.ItemSlot_ItemSlotTrinket1, &proto.ItemSpec{Id: 45308})
	target := sim.GetTargetUnit(0)
	buff := character.GetAuraByID(core.ActionID{SpellID: 65006})
	stacks := func(do func()) int32 {
		buff.Deactivate(sim)
		do()
		return buff.GetStacks()
	}
	bomb := character.GetSpell(core.ActionID{SpellID: 55360})
	if got := stacks(func() { character.OnCastComplete(sim, bomb) }); got != 1 {
		t.Errorf("%d stacks from a Living Bomb cast, want 1", got)
	}
	bomb.Dot(target).Apply(sim)
	if got := stacks(func() { bomb.Dot(target).TickOnce(sim) }); got != 0 {
		t.Errorf("%d stacks from its tick, want none", got)
	}
	if got := stacks(func() { character.GetSpell(core.ActionID{SpellID: 55362}).Cast(sim, target) }); got != 0 {
		t.Errorf("%d stacks from its explosion, want none", got)
	}
}

// spell_gen_black_magic_enchant lets Shred and Mangle (Cat) through, and no other strike.
func TestBlackMagicTakesShredAndMangle(t *testing.T) {
	const casts = 2000
	sim, character := castPhaseSim(t, &proto.Player{
		Race:          proto.Race_RaceTauren,
		Class:         proto.Class_ClassDruid,
		TalentsString: "-503202132322010053120230310511-205503012",
		Spec:          &proto.Player_FeralDruid{FeralDruid: &proto.FeralDruid{Options: &proto.FeralDruid_Options{}}},
	}, proto.ItemSlot_ItemSlotMainHand, &proto.ItemSpec{Id: 40388, Enchant: 3790})
	buff := character.GetAuraByID(core.ActionID{SpellID: 59626})
	for _, c := range []struct {
		name string
		id   int32
		want float64
	}{{"Shred", 48572, 0.35}, {"Mangle (Cat)", 48566, 0.35}, {"Rake", 48574, 0}} {
		spell := character.GetSpell(core.ActionID{SpellID: c.id})
		procs := 0
		for range casts {
			buff.Deactivate(sim)
			buff.Icd.Reset()
			character.OnCastComplete(sim, spell)
			if buff.IsActive() {
				procs++
			}
		}
		if got := float64(procs) / casts; math.Abs(got-c.want) > 0.05 {
			t.Errorf("%s: %.3f procs a cast, want %.2f", c.name, got, c.want)
		}
	}
}
