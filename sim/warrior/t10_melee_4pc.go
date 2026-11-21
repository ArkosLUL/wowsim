package warrior

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// The T10 melee 4pc (70847) is spell_warr_extra_proc: it rides on a Sudden Death or Bloodsurge proc.

const t10GCDAuraDuration = 15 * time.Second

// registerT10GCDAuras makes 71069 (Execute) and 71072 (Slam), the 1 s GCD auras. Both talents call it,
// the first one to run makes the pair. 71069 loses a charge per Execute cast, hit or miss (no spell_proc row,
// so Player::RemoveSpellMods takes it); 71072 has a hit phase row with a spellmod requirement, so only a
// Slam that lands takes a charge.
func (warrior *Warrior) registerT10GCDAuras() {
	if warrior.executeGCDAura != nil {
		return
	}

	warrior.executeGCDAura = warrior.RegisterAura(core.Aura{
		Label:     "Execute GCD Reduced",
		ActionID:  core.ActionID{SpellID: 71069},
		Duration:  t10GCDAuraDuration,
		MaxStacks: 2,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			warrior.Execute.DefaultCast.GCD = core.GCDMin
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			warrior.Execute.DefaultCast.GCD = core.GCDDefault
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if spell == warrior.Execute {
				aura.RemoveStack(sim)
			}
		},
	})

	warrior.slamGCDAura = warrior.RegisterAura(core.Aura{
		Label:     "Slam GCD Reduced",
		ActionID:  core.ActionID{SpellID: 71072},
		Duration:  t10GCDAuraDuration,
		MaxStacks: 2,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			warrior.Slam.DefaultCast.GCD = core.GCDMin
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			warrior.Slam.DefaultCast.GCD = core.GCDDefault
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell == warrior.Slam && result.Landed() {
				aura.RemoveStack(sim)
			}
		},
	})
}

// procWithT10 runs a talent proc's aura the way the server does after the talent's own roll passed.
// proc is 52437 or 46916 and gcd its GCD aura. A 4pc roll that hits recasts everything with the extra charge
// (2 charges, double duration). One that misses leaves the proc alone while its GCD aura is up, else the
// plain aura goes on: 1 charge, base duration, and a leftover aura is reset to that.
func (warrior *Warrior) procWithT10(sim *core.Simulation, proc, gcd *core.Aura, baseDuration time.Duration) {
	if !warrior.t10Melee4pc {
		proc.Duration = baseDuration
		proc.Activate(sim)
		return
	}

	if sim.RandomFloat("Ymirjar 4pc") >= 0.2 {
		if gcd.IsActive() {
			return
		}
		warrior.setProcAura(sim, proc, baseDuration, 1)
		return
	}

	warrior.executeGCDAura.Deactivate(sim)
	warrior.slamGCDAura.Deactivate(sim)
	warrior.setProcAura(sim, proc, 2*baseDuration, 2)
	gcd.Activate(sim)
	gcd.SetStacks(sim, gcd.MaxStacks)
}

func (warrior *Warrior) setProcAura(sim *core.Simulation, aura *core.Aura, duration time.Duration, charges int32) {
	aura.Duration = duration
	aura.Activate(sim)
	aura.SetStacks(sim, charges)
}

// spendProcCharge drops one charge of a Sudden Death or Bloodsurge proc.
func spendProcCharge(sim *core.Simulation, aura *core.Aura) {
	if aura.MaxStacks > 0 {
		aura.RemoveStack(sim)
	} else {
		aura.Deactivate(sim)
	}
}
