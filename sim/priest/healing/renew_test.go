package healing

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Renew's aura amount takes Blessed Resilience's healing done percent, then its SPELLMOD_DOT talents and glyph, and
// is whole only at the end (Unit::SpellHealingBonusDone): 478, where a tick of 464 × 1.03f would be 477. A percent
// that comes mid-hot, Divine Hymn's or a trinket's, leaves the ticks alone.
func TestRenewsAmountTakesTheHealingDoneTalents(t *testing.T) {
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Race:          proto.Race_RaceUndead,
			Class:         proto.Class_ClassPriest,
			Equipment:     &proto.EquipmentSpec{},
			Consumes:      &proto.Consumes{},
			Spec:          PlayerOptionsHoly,
			Rotation:      core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": []}`),
			TalentsString: BlessedResilienceTalents,
			Glyphs:        HolyGlyphs,
		}, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101},
	})
	sim.Reset()
	priest := sim.Raid.Parties[0].Players[0].(*HealingPriest)
	talents := priest.Talents
	if talents.BlessedResilience != 3 || talents.FocusedPower != 0 {
		t.Fatalf("Blessed Resilience %d, Focused Power %d", talents.BlessedResilience, talents.FocusedPower)
	}
	priest.AddStatDynamic(sim, stats.SpellPower, -priest.Renew.SpellPower())

	target := &priest.Unit
	hot := priest.Renew.Hot(target)
	hot.Apply(sim)
	metrics := &priest.Renew.SpellMetrics[target.UnitIndex]
	before := metrics.TotalHealing
	hot.TickOnce(sim)

	dotMods := (1 + .02*float64(talents.SpiritualHealing)) * (1 + .01*float64(talents.TwinDisciplines)) *
		(1 + .05*float64(talents.ImprovedRenew)) * 1.25
	want := math.Trunc(280 * 1.03 * dotMods)
	if got := metrics.TotalHealing - before; got != want || want != 478 {
		t.Errorf("Renew ticked %v, want %v", got, want)
	}

	priest.AddHealingDonePct(20)
	before = metrics.TotalHealing
	hot.TickOnce(sim)
	if got := metrics.TotalHealing - before; got != want {
		t.Errorf("Renew ticked %v once 20%% healing done came, want its %v still", got, want)
	}
	hot.Apply(sim)
	want = math.Trunc(280 * 1.03 * 1.2 * dotMods)
	before = metrics.TotalHealing
	hot.TickOnce(sim)
	if got := metrics.TotalHealing - before; got != want {
		t.Errorf("Renew ticked %v once it went on again under 20%% healing done, want %v", got, want)
	}
}
