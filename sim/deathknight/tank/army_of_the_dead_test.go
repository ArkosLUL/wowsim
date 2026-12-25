package tank

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// CreatureAI::OwnerAttackedBy: a hit on the death knight sets the army ghouls that are out on the attacker, while he
// still channels the rest.
func TestArmyOfTheDeadDefendsItsOwner(t *testing.T) {
	checked := 0
	for seed := int64(1); seed <= 10; seed++ {
		rsr := frostPresenceTalentsRequest()
		rsr.Raid.Parties[0].Players[0].Rotation = core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": [
			{"action": {"condition": {"cmp": {"op": "OpGe", "lhs": {"currentTime": {}}, "rhs": {"const": {"val": "5s"}}}}, "castSpell": {"spellId": {"spellId": 42650}}}}]}`)
		rsr.SimOptions = &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: seed}
		sim := core.NewSim(rsr)
		dk := sim.Raid.Parties[0].Players[0].(*TankDeathknight)
		army := dk.GetAura("Army of the Dead")
		dk.RegisterAura(core.Aura{
			Label:    "army test log",
			Duration: core.NeverExpires,
			OnReset: func(aura *core.Aura, sim *core.Simulation) {
				aura.Activate(sim)
			},
			OnSpellHitTaken: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if spell.Unit.Type != core.EnemyUnit || !result.Landed() || !army.IsActive() {
					return
				}
				var out []int
				for i, ghoul := range dk.ArmyGhoul {
					if ghoul.IsEnabled() {
						out = append(out, i)
					}
				}
				// this aura may come before the one that sends them
				sim.AddPendingAction(&core.PendingAction{
					NextActionAt: sim.CurrentTime,
					Priority:     core.ActionPriorityLow,
					OnAction: func(sim *core.Simulation) {
						for _, i := range out {
							checked++
							if dk.ArmyGhoul[i].AutoAttacks.NotEngaged {
								t.Errorf("seed %d: ghoul %d stands there after a hit on its owner", seed, i)
							}
						}
					},
				})
			},
		})
		sim.Reset()
		sim.PrePull()
		for !sim.Step() && sim.CurrentTime < 10*time.Second {
		}
		sim.Cleanup()
	}
	if checked == 0 {
		t.Fatal("nothing hit the death knight while he channelled")
	}
}
