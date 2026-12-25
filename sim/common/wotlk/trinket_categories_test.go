package wotlk_test

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Hyperspeed Accelerators (54758) and the on-use offensive trinkets share the item cooldown category 1141, 10 s of it
// for the gloves and a trinket's own effect time for the trinket.
func TestHyperspeedAcceleratorsShareTheTrinketsCategory(t *testing.T) {
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[proto.ItemSlot_ItemSlotHands] = &proto.ItemSpec{Id: 50391, Enchant: 3604}
	items[proto.ItemSlot_ItemSlotTrinket1] = &proto.ItemSpec{Id: 37844}
	player := healingPriest("")
	player.Equipment = &proto.EquipmentSpec{Items: items}
	player.Rotation = core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": []}`)
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101},
	})
	character := sim.Raid.Parties[0].Players[0].GetCharacter()
	gloves, trinket := character.GetSpell(core.ActionID{SpellID: 54758}), character.GetSpell(core.ActionID{ItemID: 37844})
	for _, c := range []struct {
		used, other *core.Spell
		blocked     time.Duration
	}{{trinket, gloves, 20 * time.Second}, {gloves, trinket, 10 * time.Second}} {
		sim.Reset()
		if !gloves.IsReady(sim) || !trinket.IsReady(sim) {
			t.Fatal("not ready at the start")
		}
		if !c.used.Cast(sim, nil) {
			t.Fatalf("%s didn't cast", c.used.ActionID)
		}
		if got := c.other.TimeToReady(sim); got != c.blocked {
			t.Errorf("%s is ready %v after %s, want %v", c.other.ActionID, got, c.used.ActionID, c.blocked)
		}
		sim.Cleanup()
	}
}

// Only the use spells whose item gives them a cooldown category hold another trinket back: 1141 for the item's own
// category time, 1190 (the health trinkets) for 3 min. SpellHistory::CategoryKey keeps spell families apart.
func TestTrinketsShareTheirItemsCategory(t *testing.T) {
	const second = time.Second
	for _, c := range []struct {
		used, other int32
		blocked     time.Duration
	}{
		{36993, 40257, 0},               // Seal of the Pantheon, Defender's Code: none
		{40372, 45158, 0},               // Rune of Repulsion, Heart of Iron: none
		{46051, 47727, 0},               // Meteorite Crystal, Fervor of the Frostborn: none
		{29387, 36993, 0},               // Gnomeregan Auto-Blocker 600: none
		{45313, 37166, 20 * second},     // Furnace Stone, Sphere of Red Dragon's Blood: 1141
		{37872, 37166, 20 * second},     // Lavanthor's Talisman, 40 s of block value
		{44014, 37166, 20 * second},     // Fezzik's Pocketwatch, 15 s of attack power
		{54573, 37844, 0},               // Glowing Twilight Scale: 1141, but 75490 is a paladin spell
		{37844, 54573, 0},               // and the other way round
		{54589, 37844, 0},               // Glowing Twilight Scale H: none
		{47080, 42133, 3 * time.Minute}, // Satrina's Impeding Scarab, Battlemaster's Fury: 1190
		{37638, 42133, 0},               // Offering of Sacrifice: none
		{47080, 37166, 0},               // 1190 and 1141
	} {
		items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
		for i := range items {
			items[i] = &proto.ItemSpec{}
		}
		items[proto.ItemSlot_ItemSlotTrinket1] = &proto.ItemSpec{Id: c.used}
		items[proto.ItemSlot_ItemSlotTrinket2] = &proto.ItemSpec{Id: c.other}
		player := healingPriest("")
		player.Equipment = &proto.EquipmentSpec{Items: items}
		player.Rotation = core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": []}`)
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101},
		})
		sim.Reset()
		character := sim.Raid.Parties[0].Players[0].GetCharacter()
		used, other := character.GetSpell(core.ActionID{ItemID: c.used}), character.GetSpell(core.ActionID{ItemID: c.other})
		if used == nil || other == nil {
			t.Fatalf("%d or %d has no use spell", c.used, c.other)
		}
		if !used.Cast(sim, nil) {
			t.Fatalf("%d didn't cast", c.used)
		}
		if got := other.TimeToReady(sim); got != c.blocked {
			t.Errorf("%d is ready %v after %d, want %v", c.other, got, c.used, c.blocked)
		}
	}
}
