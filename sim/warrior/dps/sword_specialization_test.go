package dps

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// spell_warr_weapon_required_proc: Sword Specialization and Sudden Death take a white swing or a spell with
// SPELL_ATTR3_REQUIRES_MAIN_HAND_WEAPON (0x400), which Bloodthirst, Devastate and Shield Slam lack.
func TestWeaponRequiredProcs(t *testing.T) {
	for _, tc := range []struct {
		name    string
		aura    string
		spellID int32 // 0: the main hand's white swing
		procs   bool
	}{
		{"Sword Specialization, white swing", "Sword Specialization", 0, true},
		{"Sword Specialization, Heroic Strike", "Sword Specialization", 47450, true},
		{"Sword Specialization, Execute", "Sword Specialization", 47471, true},
		{"Sword Specialization, Bloodthirst", "Sword Specialization", 23881, false},
		{"Sudden Death, white swing", "Sudden Death", 0, true},
		{"Sudden Death, Whirlwind", "Sudden Death", 1680, true},
		{"Sudden Death, Bloodthirst", "Sudden Death", 23881, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rsr := swordSpecializationTalentsRequest()
			rsr.SimOptions = &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101}
			if tc.aura == "Sudden Death" {
				// Sudden Death and Bloodthirst, over the point budget
				rsr.Raid.Parties[0].Players[0].TalentsString = "3022032023335100102012213231251-305052000520310053120500351"
			}
			sim := core.NewSim(rsr)
			sim.Reset()
			war := sim.Raid.Parties[0].Players[0].(*DpsWarrior)
			sim.PrePull()
			for range 20 {
				sim.Step()
			}

			spell := war.AutoAttacks.MHAuto()
			if tc.spellID != 0 {
				spell = nil
				for _, s := range war.Spellbook {
					if s.ActionID.SpellID == tc.spellID {
						spell = s
					}
				}
			}
			if spell == nil {
				t.Fatalf("no spell %d", tc.spellID)
			}
			aura := war.GetAura(tc.aura)
			if aura == nil || !aura.IsActive() {
				t.Fatalf("no active %s", tc.aura)
			}
			target := war.CurrentTarget
			procs := func() bool {
				if tc.aura == "Sudden Death" {
					return war.SuddenDeathAura.IsActive()
				}
				return !war.AutoAttacks.CanProcExtraAttack(war.GetSpell(core.ActionID{SpellID: 12281}))
			}
			// a 10% roll (3% for Sudden Death's 1 rank here), repeated on one spell until it hits
			for range 2000 {
				result := spell.NewResult(target)
				result.Outcome, result.Damage = core.OutcomeHit, 100
				aura.OnSpellHitDealt(aura, sim, spell, result)
			}
			if got := procs(); got != tc.procs {
				t.Errorf("%s procs = %v, want %v", tc.name, got, tc.procs)
			}
		})
	}
}

// 16459 only queues an extra attack, which the warrior's next update swings: never on the melee hit that
// procced it, and on the first world tick after the last one.
func TestSwordSpecializationSwingsOnTheNextUpdate(t *testing.T) {
	rsr := swordSpecializationTalentsRequest()
	rsr.SimOptions = &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101}
	sim := core.NewSim(rsr)
	sim.Reset()
	war := sim.Raid.Parties[0].Players[0].(*DpsWarrior)
	extra := war.GetSpell(core.ActionID{SpellID: 12281})
	if extra == nil {
		t.Fatal("no Sword Specialization extra attack")
	}

	lastHit := core.NeverExpires
	hitting := false
	for _, spell := range war.Spellbook {
		if spell == extra || !spell.ProcMask.Matches(core.ProcMaskMelee) {
			continue
		}
		effects := spell.ApplyEffects
		spell.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			lastHit, hitting = sim.CurrentTime, true
			effects(sim, target, spell)
			hitting = false
		}
	}
	var extras []time.Duration
	effects := extra.ApplyEffects
	extra.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		now := sim.CurrentTime
		extras = append(extras, now)
		// a hit ahead of the warrior's turn on a tick (a Slam landing, a session cast) procs one for that tick
		if hitting || sim.NextWorldTick(now) != now || lastHit > now || now > sim.NextWorldTick(lastHit+1) {
			t.Errorf("an extra attack at %v, inside a hit %v, the last melee hit at %v", now, hitting, lastHit)
		}
		effects(sim, target, spell)
	}

	sim.PrePull()
	for !sim.Step() {
	}
	if len(extras) < 5 {
		t.Fatalf("%d extra attacks in a fight", len(extras))
	}
}
