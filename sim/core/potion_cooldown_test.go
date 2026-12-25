package core

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core/proto"
)

// item_template gives every potion the 1 min of category 4, Indestructible Potion (40093) too.
func TestPrepullPotionCooldown(t *testing.T) {
	for id, potion := range map[int32]proto.Potions{40093: proto.Potions_IndestructiblePotion, 40211: proto.Potions_PotionOfSpeed} {
		raid := playerbotTestRaid(false)
		raid.Parties[0].Players[0].Consumes = &proto.Consumes{PrepopPotion: potion}
		sim := NewSim(&proto.RaidSimRequest{Raid: raid, Encounter: playerbotTestEncounter(), SimOptions: &proto.SimOptions{RandomSeed: 1, IsTest: true, Iterations: 1}})
		sim.Reset()
		spell := sim.Raid.Parties[0].Players[0].GetCharacter().GetSpell(ActionID{ItemID: id})
		if spell == nil {
			t.Fatalf("no spell for potion %d", id)
		}
		sim.CurrentTime = -time.Second
		if !spell.Cast(sim, nil) {
			t.Fatalf("potion %d didn't cast", id)
		}
		if got := spell.ReadyAt(); got != 59*time.Second {
			t.Errorf("potion %d taken at -1 s is ready at %v, want 59 s", id, got)
		}
	}
}

// The second potion is ready while the prepull one still has a minute to run.
func TestIndestructiblePotionWaitsForTheRunningOne(t *testing.T) {
	raid := playerbotTestRaid(false)
	raid.Parties[0].Players[0].Consumes = &proto.Consumes{
		PrepopPotion:  proto.Potions_IndestructiblePotion,
		DefaultPotion: proto.Potions_IndestructiblePotion,
	}
	encounter := playerbotTestEncounter()
	encounter.Duration = 300
	sim := NewSim(&proto.RaidSimRequest{Raid: raid, Encounter: encounter, SimOptions: &proto.SimOptions{RandomSeed: 1, IsTest: true, Iterations: 1}})
	sim.Reset()
	character := sim.Raid.Parties[0].Players[0].GetCharacter()
	potion := character.GetSpell(ActionID{ItemID: 40093})
	aura := character.GetAura("Indestructible Potion")
	sim.CurrentTime = -time.Second
	potion.Cast(sim, nil)
	sim.PrePull()
	var again time.Duration
	for !sim.Step() {
		if expires := aura.ExpiresAt(); again == 0 && aura.IsActive() && expires > 125*time.Second {
			again = expires - aura.Duration
		}
	}
	if again < 119*time.Second || again > 121*time.Second {
		t.Errorf("drunk again at %v, want about 119 s, as the first one runs out", again)
	}
}
