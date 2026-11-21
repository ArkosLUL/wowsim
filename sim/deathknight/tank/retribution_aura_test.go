package tank

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// 54043 has SPELL_ATTR7_NO_ATTACK_MISS, so the damage shield never misses, whatever the target's spell
// resistance chance.
func TestRetributionAuraNeverMisses(t *testing.T) {
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassDeathknight,
			Equipment:     &proto.EquipmentSpec{},
			Consumes:      &proto.Consumes{},
			Spec:          PlayerOptionsBloodTank,
			TalentsString: BloodTankTalents,
			Rotation:      core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": []}`),
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{RetributionAura: true}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101},
	})
	sim.Reset()
	sim.PrePull()
	dk := sim.Raid.Parties[0].Players[0].(*TankDeathknight)
	boss := sim.GetTargetUnit(0)
	swing := &core.Spell{Unit: boss, SpellSchool: core.SpellSchoolPhysical}
	aura := dk.GetAura("Retribution Aura")
	shield := dk.GetSpell(core.ActionID{SpellID: 54043})
	if aura == nil || shield == nil || swing == nil {
		t.Fatalf("aura %v, damage shield %v, boss swing %v", aura, shield, swing)
	}

	for range 300 {
		aura.OnSpellHitTaken(aura, sim, swing, &core.SpellResult{Target: &dk.Unit, Outcome: core.OutcomeHit})
	}
	m := shield.SpellMetrics[boss.UnitIndex]
	if m.Hits != 300 || m.Misses != 0 {
		t.Errorf("%d hits and %d misses of 300", m.Hits, m.Misses)
	}
}
