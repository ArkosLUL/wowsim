package enhancement

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

func TestLavaLashTakesHalfTheOffHand(t *testing.T) {
	gear := &proto.EquipmentSpec{}
	for range proto.ItemSlot_ItemSlotRanged + 1 {
		gear.Items = append(gear.Items, &proto.ItemSpec{})
	}
	gear.Items[proto.ItemSlot_ItemSlotMainHand].Id = 50737 // Havoc's Call
	gear.Items[proto.ItemSlot_ItemSlotOffHand].Id = 50737
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Race:      proto.Race_RaceOrc,
			Class:     proto.Class_ClassShaman,
			Equipment: gear,
			Spec: &proto.Player_EnhancementShaman{EnhancementShaman: &proto.EnhancementShaman{
				Options: &proto.EnhancementShaman_Options{Totems: &proto.ShamanTotems{}},
			}},
			Glyphs:        &proto.Glyphs{},
			TalentsString: StandardTalents,
			Rotation:      core.APLRotationFromJsonString(`{"type":"TypeAPL","priorityList":[]}`),
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101},
	})
	shaman := sim.Raid.Parties[0].Players[0].(*EnhancementShaman)
	oh := shaman.AutoAttacks.OH()
	oh.BaseDamageMax = oh.BaseDamageMin
	whole := oh.BaseDamageMin + shaman.LavaLash.MeleeAttackPower()/core.DefaultAttackPowerPerDPS*oh.SwingSpeed

	var most float64
	shaman.RegisterAura(core.Aura{
		Label:    "plain Lava Lash hits",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(_ *core.Aura, _ *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell == shaman.LavaLash && result.Outcome.Matches(core.OutcomeHit) {
				most = max(most, result.Damage)
			}
		},
	})
	sim.Reset()
	for range 300 {
		shaman.LavaLash.SkipCastAndApplyEffects(sim, sim.GetTargetUnit(0))
	}
	if most < whole*0.5-2 || most > whole*0.5 {
		t.Errorf("an unresisted Lava Lash does %.0f with an off hand worth %.0f, want half of it", most, whole)
	}
}
