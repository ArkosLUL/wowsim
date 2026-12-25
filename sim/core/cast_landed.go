package core

import (
	"time"

	"github.com/wowsims/wotlk/sim/core/serverdata"
)

// CastLandedHandler hears of every target a cast of the unit's lands on, once a cast and target, whatever the
// cast did there: a hit, a heal, an aura or a shield. Spell::DoAllEffectOnTarget raises one hit-phase proc a
// target whatever the result was, so this is where a proc on any landed cast reads. A miss doesn't land, nor
// does a periodic tick, but a tick the server deals as a triggered cast (ticksAsCasts) does.
type CastLandedHandler func(sim *Simulation, spell *Spell, target *Unit, landing CastLanding)

type CastLanding struct {
	Dealt float64
	Tick  bool
}

type castLanded struct {
	handlers []CastLandedHandler

	// the last landing told, so a cast that heals and puts a hot on one unit lands once
	spell  *Spell
	target *Unit
	at     time.Duration

	// spells the server casts from another unit, a totem, so their landings are that unit's
	fromOthers map[*Spell]bool
}

func (unit *Unit) RegisterOnCastLanded(handler CastLandedHandler) {
	if len(unit.castLanded.handlers) == 0 {
		unit.RegisterResetEffect(func(*Simulation) {
			unit.castLanded.spell = nil
		})
	}
	unit.castLanded.handlers = append(unit.castLanded.handlers, handler)
}

// LandOn tells the unit's OnCastLanded handlers that the spell landed on target without a result to deal: an
// aura, a hot or a shield put on. A direct hit or heal tells them on its own.
func (spell *Spell) LandOn(sim *Simulation, target *Unit) {
	spell.land(sim, target, CastLanding{})
}

func (spell *Spell) land(sim *Simulation, target *Unit, landing CastLanding) {
	cl := &spell.Unit.castLanded
	if len(cl.handlers) == 0 || cl.fromOthers[spell] || cl.spell == spell && cl.target == target && cl.at == sim.CurrentTime {
		return
	}
	cl.spell, cl.target, cl.at = spell, target, sim.CurrentTime
	for _, handler := range cl.handlers {
		handler(sim, spell, target, landing)
	}
}

// CastFromAnotherUnit marks a spell the sim casts as its unit that the server casts from another one, like a
// totem's attack or heal: its landings proc that unit's auras, not the caster's.
func (spell *Spell) CastFromAnotherUnit() {
	cl := &spell.Unit.castLanded
	if cl.fromOthers == nil {
		cl.fromOthers = map[*Spell]bool{}
	}
	cl.fromOthers[spell] = true
}

func (spell *Spell) landResult(sim *Simulation, isPeriodic bool, result *SpellResult) {
	if len(spell.Unit.castLanded.handlers) != 0 && (!isPeriodic || spell.ticksAsCasts()) && result.Landed() {
		spell.land(sim, result.Target, CastLanding{Dealt: result.Damage, Tick: isPeriodic})
	}
}

// LandingSpellIDs maps a sim spell whose own id has no damage class to the magic one it lands as on the server,
// each a triggered cast. Keep the spell id name: it's how tools/acore/spellids finds the values for gen_serverdata.
var LandingSpellIDs = map[int32]int32{
	42846: 42845, // Arcane Missiles: each missile
	47515: 47753, // Divine Aegis: the shield
	48113: 48111, // Prayer of Mending: the buff, its jumps (41635) and heals (33110)
	49067: 49065, // Explosive Trap: the trap casts its effect for the hunter
	53007: 53000, // Penance: each bolt or heal
	63543: 63544, // Empowered Renew: the heal
}

const (
	attr3SuppressCasterProcs = 0x00010000
	attr3NotAProc            = 0x00000200

	procFlagDoneSpellNoneDmgClassPos  = 0x400
	procFlagDoneSpellNoneDmgClassNeg  = 0x1000
	procFlagDoneSpellMagicDmgClassPos = 0x4000
	procFlagDoneSpellMagicDmgClassNeg = 0x10000
)

func (spell *Spell) landingServerSpell() *serverdata.Spell {
	ss := spell.ServerSpell()
	if id, ok := LandingSpellIDs[spell.ActionID.SpellID]; ok && ss != nil {
		return serverdata.SpellByID(id)
	}
	return ss
}

func (spell *Spell) LandingProcFlag(target *Unit) uint32 {
	class := serverdata.DmgClassMagic
	if ss := spell.landingServerSpell(); ss != nil {
		if ss.Attributes[3]&attr3SuppressCasterProcs != 0 {
			return 0
		}
		class = ss.DmgClass
	} else if !spell.ProcMask.Matches(ProcMaskSpellDamage | ProcMaskSpellHealing) {
		return 0
	}
	harmful := target.Type == EnemyUnit
	switch {
	case class == serverdata.DmgClassMagic && harmful:
		return procFlagDoneSpellMagicDmgClassNeg
	case class == serverdata.DmgClassMagic:
		return procFlagDoneSpellMagicDmgClassPos
	case class == serverdata.DmgClassNone && harmful:
		return procFlagDoneSpellNoneDmgClassNeg
	case class == serverdata.DmgClassNone:
		return procFlagDoneSpellNoneDmgClassPos
	}
	return 0
}

func (spell *Spell) landsTriggered(landing CastLanding) bool {
	if ss := spell.landingServerSpell(); ss != nil && ss.Attributes[3]&attr3NotAProc != 0 {
		return false
	}
	_, standIn := LandingSpellIDs[spell.ActionID.SpellID]
	return landing.Tick || standIn || !spell.Flags.Matches(SpellFlagAPL)
}

func (spell *Spell) isHotCast() bool {
	ss := spell.landingServerSpell()
	if ss == nil || ss.ManaCost == 0 && ss.ManaCostPct == 0 {
		return false
	}
	for _, effect := range ss.Effects {
		if effect.Aura == auraTypePeriodicHeal {
			return true
		}
	}
	return false
}

func (aura *Aura) rollOnCastLanded(config ProcTrigger) {
	unit := aura.Unit
	procFlags := serverdata.ProcBySpellID(config.ProcSpellID).ProcFlags
	sp := ServerProcFor(config.ProcSpellID)
	unit.RegisterOnCastLanded(func(sim *Simulation, spell *Spell, target *Unit, landing CastLanding) {
		if !aura.IsActive() || procFlags&spell.LandingProcFlag(target) == 0 ||
			sp.SpellTypeMask&procEventSpellType(landing.Dealt, target.Type != EnemyUnit) == 0 ||
			config.HotCasts && landing.Dealt == 0 && !spell.isHotCast() ||
			!config.CanProcFromProcs && spell.landsTriggered(landing) {
			return
		}
		if aura.Icd != nil && !aura.Icd.IsReady(sim) || sim.UnitRandomFloat(unit, config.Name) > sp.Chance {
			return
		}
		if aura.Icd != nil {
			aura.Icd.Use(sim)
		}
		config.Handler(sim, spell, &SpellResult{Target: target, Outcome: OutcomeHit, Damage: landing.Dealt})
	})
}
