package dps

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// spell_dk_pestilence recomputes each disease's attack power part from the caster's current attack power
// when Glyph of Disease refreshes it on the main target.
func TestGlyphOfDiseaseRefreshTakesCurrentAttackPower(t *testing.T) {
	player := parityPlayer(BloodTalents, "p3_blood", noRotation)
	player.Glyphs = &proto.Glyphs{Major1: int32(proto.DeathknightMajorGlyph_GlyphOfDisease)}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 1200
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 1},
	})
	sim.Reset()
	sim.PrePull()
	dk := sim.Raid.Parties[0].Players[0].(*DpsDeathknight)
	// a sure hit
	dk.AddStatsDynamic(sim, stats.Stats{stats.SpellHit: 50 * core.SpellHitRatingPerHitChance})
	target := sim.GetTargetUnit(0)

	{
		for !dk.Pestilence.CanCast(sim, target) {
			if sim.Step() {
				t.Fatal("the fight ended")
			}
		}
		dk.FrostFeverSpell.Cast(sim, target)
		dk.BloodPlagueSpell.Cast(sim, target)
		ff, bp := dk.FrostFeverSpell.Dot(target), dk.BloodPlagueSpell.Dot(target)
		ffBefore, bpBefore := ff.SnapshotBaseDamage, bp.SnapshotBaseDamage
		crit := ff.SnapshotCritChance

		const extraAP = 1000
		dk.AddStatsDynamic(sim, stats.Stats{stats.AttackPower: extraAP})
		if !dk.Pestilence.Cast(sim, target) {
			t.Fatal("Pestilence didn't cast")
		}
		dk.AddStatsDynamic(sim, stats.Stats{stats.AttackPower: -extraAP})
		// 0.06325 of the attack power, more with Impurity
		if ff.SnapshotBaseDamage < ffBefore+0.06*extraAP || bp.SnapshotBaseDamage < bpBefore+0.06*extraAP {
			t.Fatalf("tick amounts %v and %v after a refresh with %d more attack power, were %v and %v",
				ff.SnapshotBaseDamage, bp.SnapshotBaseDamage, extraAP, ffBefore, bpBefore)
		}
		if ff.SnapshotCritChance != crit {
			t.Errorf("crit %v after the refresh, was %v", ff.SnapshotCritChance, crit)
		}
	}
}
