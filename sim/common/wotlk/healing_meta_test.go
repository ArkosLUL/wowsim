package wotlk_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Invigorating Earthsiege Diamond's 55341 has no damage class, and Unit::SpellHealingBonusDone still multiplies its
// 2% of max health by the caster's healing done percents (aura 136).
func TestInvigoratingEarthsiegeTakesTheHealingDonePercents(t *testing.T) {
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	const purple = 39933
	items[proto.ItemSlot_ItemSlotHead] = &proto.ItemSpec{Id: 51255, Gems: []int32{41385, purple}}
	items[proto.ItemSlot_ItemSlotChest] = &proto.ItemSpec{Id: 51176, Gems: []int32{purple, purple}}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Race:      proto.Race_RaceUndead,
			Class:     proto.Class_ClassPriest,
			Equipment: &proto.EquipmentSpec{Items: items},
			Consumes:  &proto.Consumes{},
			Spec:      &proto.Player_HealingPriest{HealingPriest: &proto.HealingPriest{Options: &proto.HealingPriest_Options{}}},
			Rotation:  core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": []}`),
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101},
	})
	sim.Reset()
	priest := sim.Raid.Parties[0].Players[0].GetCharacter()
	priest.AddStatDynamic(sim, stats.SpellCrit, -1e6)
	spell := priest.GetSpell(core.ActionID{SpellID: 55341})
	if spell == nil {
		t.Fatal("no Invigorating Earthsiege Diamond")
	}
	metrics := &spell.SpellMetrics[priest.UnitIndex]
	heal := func() float64 {
		before := metrics.TotalHealing
		spell.Cast(sim, &priest.Unit)
		return metrics.TotalHealing - before
	}
	base := priest.CountPctFromMaxHealth(2)
	if got := heal(); got != base || base == 0 {
		t.Errorf("healed %v, want %v", got, base)
	}
	priest.AddHealingDonePct(20)
	if got, want := heal(), math.Floor(base*1.2); got != want {
		t.Errorf("healed %v under 20%% healing done, want %v", got, want)
	}
}
