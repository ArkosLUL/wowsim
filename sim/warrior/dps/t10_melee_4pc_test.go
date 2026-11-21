package dps

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Sudden Death 3/3 and Bloodsurge 3/3 together
const t10TalentsBoth = "3022032023335100102012213231251-305052000520310053120500351"

type t10Rig struct {
	t     *testing.T
	sim   *core.Simulation
	war   *DpsWarrior
	sd    *core.Aura // the Sudden Death talent's own aura
	bs    *core.Aura // the Bloodsurge talent's own aura
	execG *core.Aura // 71069
	slamG *core.Aura // 71072
}

func newT10Rig(t *testing.T, gear string) *t10Rig {
	t.Helper()
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassWarrior,
			TalentsString: t10TalentsBoth,
			Equipment:     core.GetGearSet("../../../ui/warrior/gear_sets", gear).GearSet,
			Consumes:      &proto.Consumes{},
			Spec:          PlayerOptionsFury,
			Rotation:      core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": []}`),
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{}),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101},
	})
	sim.Reset()
	war := sim.Raid.Parties[0].Players[0].(*DpsWarrior)
	sim.PrePull()
	for range 20 {
		sim.Step()
	}
	if war.Talents.SuddenDeath != 3 || war.Talents.Bloodsurge != 3 {
		t.Fatalf("Sudden Death %d, Bloodsurge %d", war.Talents.SuddenDeath, war.Talents.Bloodsurge)
	}
	r := &t10Rig{
		t: t, sim: sim, war: war,
		sd:    war.GetAura("Sudden Death"),
		bs:    war.GetAura("Bloodsurge"),
		execG: war.GetAuraByID(core.ActionID{SpellID: 71069}),
		slamG: war.GetAuraByID(core.ActionID{SpellID: 71072}),
	}
	if r.execG == nil || r.slamG == nil {
		t.Fatal("no Execute GCD Reduced (71069) or Slam GCD Reduced (71072) aura")
	}
	return r
}

// spell is the id's last spell in the book: Whirlwind's cast comes first, its melee hit after
func (r *t10Rig) spell(id int32) *core.Spell {
	var found *core.Spell
	for _, s := range r.war.Spellbook {
		if s.ActionID.SpellID == id {
			found = s
		}
	}
	if found == nil {
		r.t.Fatalf("no spell %d", id)
	}
	return found
}

func (r *t10Rig) result(spell *core.Spell, outcome core.HitOutcome) *core.SpellResult {
	result := spell.NewResult(r.war.CurrentTarget)
	result.Outcome, result.Damage = outcome, 100
	return result
}

// roll lands a Whirlwind on the talent's aura, which then rolls its own proc chance
func (r *t10Rig) roll(talent *core.Aura) {
	whirlwind := r.spell(1680)
	talent.OnSpellHitDealt(talent, r.sim, whirlwind, r.result(whirlwind, core.OutcomeHit))
}

func (r *t10Rig) clear() {
	for _, a := range []*core.Aura{r.war.SuddenDeathAura, r.war.BloodsurgeAura, r.execG, r.slamG} {
		a.Deactivate(r.sim)
	}
}

// set puts an aura up the way the server would have left it
func (r *t10Rig) set(a *core.Aura, duration time.Duration, charges int32) {
	a.Duration = duration
	a.Activate(r.sim)
	a.SetStacks(r.sim, charges)
}

const t10Rolls = 30000

// the 4pc's proc roll hits (20%): everything is recast, the proc aura with the extra charge and double the
// duration, the GCD aura with its 2 charges, and both GCD auras are removed first
func TestT10MeleeFourPieceRollHit(t *testing.T) {
	for _, tc := range []struct {
		name              string
		talent            func(*t10Rig) *core.Aura
		proc              func(*t10Rig) *core.Aura
		gcd               func(*t10Rig) *core.Aura
		otherGCD          func(*t10Rig) *core.Aura
		spell, otherSpell func(*t10Rig) *core.Spell
		duration          time.Duration
	}{
		{"Sudden Death", func(r *t10Rig) *core.Aura { return r.sd }, func(r *t10Rig) *core.Aura { return r.war.SuddenDeathAura },
			func(r *t10Rig) *core.Aura { return r.execG }, func(r *t10Rig) *core.Aura { return r.slamG },
			func(r *t10Rig) *core.Spell { return r.war.Execute }, func(r *t10Rig) *core.Spell { return r.war.Slam }, 20 * time.Second},
		{"Bloodsurge", func(r *t10Rig) *core.Aura { return r.bs }, func(r *t10Rig) *core.Aura { return r.war.BloodsurgeAura },
			func(r *t10Rig) *core.Aura { return r.slamG }, func(r *t10Rig) *core.Aura { return r.execG },
			func(r *t10Rig) *core.Spell { return r.war.Slam }, func(r *t10Rig) *core.Spell { return r.war.Execute }, 10 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newT10Rig(t, "p4_fury_horde")
			hits := 0
			for range t10Rolls {
				r.clear()
				// the other talent's GCD aura, with a charge spent
				r.set(tc.otherGCD(r), 15*time.Second, 1)
				r.roll(tc.talent(r))
				proc := tc.proc(r)
				if !proc.IsActive() || proc.GetStacks() != 2 {
					continue
				}
				hits++
				if proc.Duration != tc.duration {
					t.Fatalf("the extra charge's proc lasts %v, want %v", proc.Duration, tc.duration)
				}
				if gcd := tc.gcd(r); !gcd.IsActive() || gcd.GetStacks() != 2 || gcd.Duration != 15*time.Second {
					t.Fatalf("GCD aura: active %v, %d charges, %v", gcd.IsActive(), gcd.GetStacks(), gcd.Duration)
				}
				if tc.otherGCD(r).IsActive() {
					t.Fatalf("the other GCD aura survived the recast")
				}
				if got := tc.spell(r).DefaultCast.GCD; got != core.GCDMin {
					t.Fatalf("GCD %v with the GCD aura up", got)
				}
				if got := tc.otherSpell(r).DefaultCast.GCD; got != core.GCDDefault {
					t.Fatalf("the other spell's GCD %v with its aura gone", got)
				}
			}
			if hits < 100 {
				t.Errorf("%d hits in %d rolls", hits, t10Rolls)
			}
		})
	}
}

// a roll that misses with the proc's GCD aura up does nothing: no plain proc aura, no refresh
func TestT10MeleeFourPieceMissLeavesTheProcAloneWhileTheGCDAuraIsUp(t *testing.T) {
	for _, name := range []string{"Sudden Death", "Bloodsurge"} {
		t.Run(name, func(t *testing.T) {
			r := newT10Rig(t, "p4_fury_horde")
			talent, proc, gcd := r.sd, r.war.SuddenDeathAura, r.execG
			if name == "Bloodsurge" {
				talent, proc, gcd = r.bs, r.war.BloodsurgeAura, r.slamG
			}
			missed := 0
			for range t10Rolls {
				r.clear()
				r.set(gcd, 15*time.Second, 1)
				r.roll(talent)
				switch {
				case !proc.IsActive():
					missed++
					if gcd.GetStacks() != 1 {
						t.Fatalf("GCD aura at %d charges after a miss", gcd.GetStacks())
					}
				case proc.GetStacks() != 2:
					t.Fatalf("a plain proc aura with %d charges went on over the GCD aura", proc.GetStacks())
				}
			}
			if missed < 100 {
				t.Errorf("%d untouched rolls in %d", missed, t10Rolls)
			}
		})
	}
}

// a roll that misses without the GCD aura: the plain aura, 1 charge and the base duration, replaces what was left
func TestT10MeleeFourPieceMissReplacesALeftoverAura(t *testing.T) {
	for _, name := range []string{"Sudden Death", "Bloodsurge"} {
		t.Run(name, func(t *testing.T) {
			r := newT10Rig(t, "p4_fury_horde")
			talent, proc, base := r.sd, r.war.SuddenDeathAura, 10*time.Second
			if name == "Bloodsurge" {
				talent, proc, base = r.bs, r.war.BloodsurgeAura, 5*time.Second
			}
			plain := 0
			for range t10Rolls {
				r.clear()
				r.set(proc, 2*base, 2)
				r.roll(talent)
				if proc.GetStacks() == 1 {
					plain++
					if proc.Duration != base {
						t.Fatalf("plain proc lasts %v, want %v", proc.Duration, base)
					}
				}
			}
			if plain < 100 {
				t.Errorf("%d plain procs in %d rolls", plain, t10Rolls)
			}
		})
	}
}

// Execute spends a GCD aura charge per cast, hit or miss; Slam only on a hit (spell_proc for 71072)
func TestT10MeleeFourPieceGCDChargesAreSpent(t *testing.T) {
	r := newT10Rig(t, "p4_fury_horde")
	execute, slam := r.war.Execute, r.war.Slam

	r.set(r.execG, 15*time.Second, 2)
	if got := execute.DefaultCast.GCD; got != core.GCDMin {
		t.Fatalf("Execute's GCD %v with the aura up", got)
	}
	r.execG.OnCastComplete(r.execG, r.sim, slam)
	if r.execG.GetStacks() != 2 {
		t.Errorf("a Slam cast took a charge off the Execute aura")
	}
	r.execG.OnCastComplete(r.execG, r.sim, execute)
	if r.execG.GetStacks() != 1 {
		t.Errorf("%d charges after one Execute cast", r.execG.GetStacks())
	}
	r.execG.OnCastComplete(r.execG, r.sim, execute)
	if r.execG.IsActive() {
		t.Errorf("the Execute aura outlived its 2 casts")
	}
	if got := execute.DefaultCast.GCD; got != core.GCDDefault {
		t.Errorf("Execute's GCD %v after the aura", got)
	}

	r.set(r.slamG, 15*time.Second, 2)
	r.slamG.OnSpellHitDealt(r.slamG, r.sim, slam, r.result(slam, core.OutcomeMiss))
	if r.slamG.GetStacks() != 2 {
		t.Errorf("a missed Slam took a charge")
	}
	r.slamG.OnSpellHitDealt(r.slamG, r.sim, execute, r.result(execute, core.OutcomeHit))
	if r.slamG.GetStacks() != 2 {
		t.Errorf("an Execute took a charge off the Slam aura")
	}
	r.slamG.OnSpellHitDealt(r.slamG, r.sim, slam, r.result(slam, core.OutcomeHit))
	r.slamG.OnSpellHitDealt(r.slamG, r.sim, slam, r.result(slam, core.OutcomeCrit))
	if r.slamG.IsActive() {
		t.Errorf("the Slam aura outlived 2 landed Slams")
	}
	if got := slam.DefaultCast.GCD; got != core.GCDDefault {
		t.Errorf("Slam's GCD %v after the aura", got)
	}
}

// Sudden Death's charge goes on a landed Execute (the hit phase), Slam!'s on every Slam (the finish phase)
func TestT10MeleeFourPieceProcChargesAreSpent(t *testing.T) {
	r := newT10Rig(t, "p4_fury_horde")
	execute, slam := r.war.Execute, r.war.Slam

	r.set(r.war.SuddenDeathAura, 20*time.Second, 2)
	r.war.SuddenDeathAura.OnSpellHitDealt(r.war.SuddenDeathAura, r.sim, execute, r.result(execute, core.OutcomeMiss))
	if got := r.war.SuddenDeathAura.GetStacks(); got != 2 {
		t.Errorf("a missed Execute left %d charges", got)
	}
	r.war.SuddenDeathAura.OnSpellHitDealt(r.war.SuddenDeathAura, r.sim, execute, r.result(execute, core.OutcomeHit))
	if got := r.war.SuddenDeathAura.GetStacks(); got != 1 {
		t.Errorf("a landed Execute left %d charges", got)
	}

	r.set(r.war.BloodsurgeAura, 10*time.Second, 2)
	if got := slam.DefaultCast.CastTime; got != 0 {
		t.Errorf("Slam casts in %v with Slam! up", got)
	}
	r.war.BloodsurgeAura.OnSpellHitDealt(r.war.BloodsurgeAura, r.sim, slam, r.result(slam, core.OutcomeMiss))
	if got := r.war.BloodsurgeAura.GetStacks(); got != 1 {
		t.Errorf("a missed Slam left %d charges", got)
	}
	r.war.BloodsurgeAura.OnSpellHitDealt(r.war.BloodsurgeAura, r.sim, slam, r.result(slam, core.OutcomeHit))
	if r.war.BloodsurgeAura.IsActive() {
		t.Errorf("Slam! outlived its 2 Slams")
	}
}

// the Fury APL reads Slam!'s own aura (46916) now that the 4pc has no aura of its own
func TestT10MeleeFourPieceNeedsNoAuraOfItsOwn(t *testing.T) {
	r := newT10Rig(t, "p4_fury_horde")
	if r.war.GetAuraByID(core.ActionID{SpellID: 70847}) != nil {
		t.Errorf("an aura for the passive 70847")
	}
	r.set(r.war.SuddenDeathAura, 20*time.Second, 2)
	if !r.war.IsSuddenDeathActive() {
		t.Errorf("Sudden Death's aura doesn't make Execute castable")
	}
}
