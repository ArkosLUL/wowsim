package deathknight

import (
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

const bossCombatPulse = 5 * time.Second

func (dk *Deathknight) registerArmyOfTheDeadCD() {
	var ghoulIndex = 0

	engageArmy := func(sim *core.Simulation) {
		for _, ghoul := range dk.ArmyGhoul {
			if ghoul.IsEnabled() && ghoul.AutoAttacks.NotEngaged {
				ghoul.engage(sim)
			}
		}
	}
	var aotdAura *core.Aura
	var bossPulse *core.PendingAction
	armyWaits := dk.RegisterAura(core.Aura{
		Label:    "Army of the Dead waits",
		Duration: core.NeverExpires,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			if !slices.ContainsFunc(sim.Encounter.Targets, func(target *core.Target) bool { return target.IsWorldBoss }) {
				return
			}
			bossPulse = &core.PendingAction{
				NextActionAt: max(0, (sim.CurrentTime+bossCombatPulse-1)/bossCombatPulse*bossCombatPulse),
				Priority:     core.ActionPriorityLow,
			}
			bossPulse.OnAction = func(sim *core.Simulation) {
				engageArmy(sim)
				bossPulse.NextActionAt = sim.CurrentTime + bossCombatPulse
				sim.AddPendingAction(bossPulse)
			}
			sim.AddPendingAction(bossPulse)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			if bossPulse != nil {
				bossPulse.Cancel(sim)
				bossPulse = nil
			}
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			if !aotdAura.IsActive() {
				engageArmy(sim)
				aura.Deactivate(sim)
			}
		},
		OnSpellHitTaken: func(_ *core.Aura, sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			if result.Landed() && result.Target == &dk.Unit {
				engageArmy(sim)
			}
		},
	})

	aotdAura = dk.RegisterAura(core.Aura{
		Label:    "Army of the Dead",
		ActionID: core.ActionID{SpellID: 42650},
		Duration: time.Millisecond * 500 * 8,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			// The channel holds melee (UNIT_STATE_CASTING, Player::Update) without resetting it: interrupt
			// flags 0.
			if sim.CurrentTime >= 0 {
				dk.ArmyOfTheDead.HoldMeleeUntil(sim, sim.CurrentTime+aura.Duration)
			}
			dk.CancelGCDTimer(sim)

			ghoulIndex = 0
			armyWaits.Activate(sim)
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				NumTicks: 8,
				Period:   time.Millisecond * 500,
				OnAction: func(sim *core.Simulation) {
					dk.ArmyGhoul[ghoulIndex].riseDefensive(sim)
					ghoulIndex++
				},
				CleanUp: func(sim *core.Simulation) {
					aura.Deactivate(sim)
				},
			})
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			if sim.CurrentTime >= 0 {
				dk.ArmyOfTheDead.ReleaseMeleeHold(sim)
			}
			dk.SetGCDTimer(sim, sim.CurrentTime)
		},
	})

	dk.ArmyOfTheDead = dk.RegisterSpell(core.SpellConfig{
		ActionID: core.ActionID{SpellID: 42650},
		Flags:    core.SpellFlagAPL,

		RuneCost: core.RuneCostOptions{
			BloodRuneCost:  1,
			FrostRuneCost:  1,
			UnholyRuneCost: 1,
			RunicPowerGain: 15,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			CD: core.Cooldown{
				Timer:    dk.NewTimer(),
				Duration: time.Minute*10 - time.Minute*2*time.Duration(dk.Talents.NightOfTheDead),
			},
		},

		ApplyEffects: func(sim *core.Simulation, unit *core.Unit, spell *core.Spell) {
			aotdAura.Activate(sim)
		},
	})
}
