package dps

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

func TestOffHandFrostStrikeShare(t *testing.T) {
	for _, tc := range []struct {
		nerves byte
		want   float64
	}{{'0', 0.5}, {'3', 0.625}} {
		player := parityPlayer(talentsWith(FrostTalents, 1, 5, tc.nerves), "p3_frost", noRotation)
		items := player.Equipment.Items
		items[proto.ItemSlot_ItemSlotOffHand] = googleProto.Clone(items[proto.ItemSlot_ItemSlotMainHand]).(*proto.ItemSpec)
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, nil),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 7},
		})
		dk := sim.Raid.Parties[0].Players[0].(*DpsDeathknight)
		if dk.Talents.NervesOfColdSteel != int32(tc.nerves-'0') {
			t.Fatalf("%d points of Nerves of Cold Steel, want %c", dk.Talents.NervesOfColdSteel, tc.nerves)
		}
		target := sim.GetTargetUnit(0)
		mean := map[*core.Spell]float64{}
		hits := map[*core.Spell]float64{}
		dk.RegisterAura(core.Aura{
			Label:    "plain hits",
			Duration: core.NeverExpires,
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				aura.Activate(sim)
			},
			OnSpellHitDealt: func(_ *core.Aura, _ *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if result.Outcome.Matches(core.OutcomeHit) && result.Damage > 0 {
					mean[spell] += result.Damage
					hits[spell]++
				}
			},
		})
		sim.Reset()
		metrics := dk.NewRunicPowerMetrics(core.ActionID{SpellID: 1})
		for range 8000 {
			dk.AddRunicPower(sim, 100, metrics)
			dk.GCD.Reset()
			dk.FrostStrike.Cast(sim, target)
		}
		mh, oh := mean[dk.FrostStrikeMhHit]/hits[dk.FrostStrikeMhHit], mean[dk.FrostStrikeOhHit]/hits[dk.FrostStrikeOhHit]
		if got := oh / mh; math.Abs(got-tc.want) > 0.02 {
			t.Errorf("%c points of Nerves of Cold Steel: the off hand's Frost Strike does %.3f of the main hand's %.0f, want %.3f",
				tc.nerves, got, mh, tc.want)
		}
	}
}
