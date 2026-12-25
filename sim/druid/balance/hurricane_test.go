package balance

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Glyph of Hurricane's -20 has a class mask of the channel's own (SpellInfoCorrections.cpp), so it only turns the
// slow on: the ticks deal the same with and without it.
func TestGlyphOfHurricaneKeepsTickDamage(t *testing.T) {
	tickDamage := func(glyphs *proto.Glyphs) (total float64) {
		encounter := core.MakeSingleTargetEncounter(0)
		encounter.Duration = 60
		res := core.RunRaidSim(&proto.RaidSimRequest{
			Raid: core.SinglePlayerRaidProto(&proto.Player{
				Race:          proto.Race_RaceTauren,
				Class:         proto.Class_ClassDruid,
				Spec:          PlayerOptionsAdaptive,
				Consumes:      &proto.Consumes{},
				Glyphs:        glyphs,
				Rotation:      core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": [{"action": {"castSpell": {"spellId": {"spellId": 48467}}}}]}`),
				TalentsString: StandardTalents,
				Equipment:     &proto.EquipmentSpec{},
			}, nil, nil, nil),
			Encounter:  encounter,
			SimOptions: &proto.SimOptions{Iterations: 10, IsTest: true, RandomSeed: 101},
		})
		if res.ErrorResult != "" {
			t.Fatal(res.ErrorResult)
		}
		for _, action := range res.RaidMetrics.Parties[0].Players[0].Actions {
			if action.Id.GetSpellId() == 48466 {
				for _, target := range action.Targets {
					total += target.Damage
				}
			}
		}
		return total
	}
	bare := tickDamage(&proto.Glyphs{})
	glyphed := tickDamage(&proto.Glyphs{Major1: int32(proto.DruidMajorGlyph_GlyphOfHurricane)})
	if bare == 0 || glyphed != bare {
		t.Errorf("Hurricane ticked for %v with the glyph and %v without, want the same", glyphed, bare)
	}
}
