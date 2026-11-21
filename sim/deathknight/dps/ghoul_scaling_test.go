package dps

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// raisedGhoul casts Raise Dead and steps until the ghoul is out.
func raisedGhoul(t *testing.T, talents, gear string) (*core.Simulation, *DpsDeathknight) {
	t.Helper()
	apl := `{"type": "TypeAPL", "priorityList": [{"action": {"castSpell": {"spellId": {"spellId": 46584}}}}]}`
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 600
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(parityPlayer(talents, gear, apl), &proto.PartyBuffs{}, &proto.RaidBuffs{}, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 1},
	})
	sim.Reset()
	sim.PrePull()
	dk := sim.Raid.Parties[0].Players[0].(*DpsDeathknight)
	for !dk.Ghoul.IsEnabled() {
		if sim.Step() {
			t.Fatal("no ghoul raised")
		}
	}
	return sim, dk
}

// Guardian::InitStatsForLevel (e7bf9cbfc) gives the Death Knight Pet Scaling auras to the permanent ghoul
// only. Raise Dead's guardian keeps its own 331 strength and 361 stamina, copies no owner haste and is not
// immune to Bloodlust, while the permanent one has its owner's share and haste copy and takes Bloodlust too.
func TestGhoulScalingAuras(t *testing.T) {
	for _, tc := range []struct {
		name            string
		talents, gear   string
		permanent       bool
		ownerStrengthPc float64
	}{
		{"Raise Dead guardian", FrostTalents, "p3_frost", false, 0},
		{"Master of Ghouls pet", UnholyTalents, "p3_uh_dw", true, 70},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sim, dk := raisedGhoul(t, tc.talents, tc.gear)
			ghoul := dk.Ghoul.Pet
			if ghoul.SummonedAsPet != tc.permanent {
				t.Fatalf("summoned as a pet %v", ghoul.SummonedAsPet)
			}
			if ghoul.HasteCarrier || (ghoul.OwnerHasteSource != nil) != tc.permanent {
				t.Errorf("haste carrier %v, owner haste copy %v, want no carrier and a copy only for the pet",
					ghoul.HasteCarrier, ghoul.OwnerHasteSource != nil)
			}
			if ghoul.BuffImmunity != 0 {
				t.Errorf("immune to %v", ghoul.BuffImmunity)
			}

			strength := ghoul.GetStat(stats.Strength)
			if !tc.permanent && strength != 331 {
				t.Errorf("strength %v, want its own 331", strength)
			}
			if tc.permanent && strength <= 331 {
				t.Errorf("strength %v, want 331 and the owner's share", strength)
			}

			before := ghoul.PseudoStats.MeleeSpeedMultiplier
			core.BloodlustAura(&ghoul.Character, 1).Activate(sim)
			if got := ghoul.PseudoStats.MeleeSpeedMultiplier / before; math.Abs(got-1.3) > 1e-9 {
				t.Errorf("Bloodlust took the swing speed x%v, want x1.3", got)
			}
		})
	}
}
