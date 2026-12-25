package core

import (
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// ReplaceMHSwing is called right before a main hand auto attack fires.
// It must never return nil, but either a replacement spell or the passed in regular mhSwingSpell.
// This allows for abilities that convert a white attack into a yellow attack.
type ReplaceMHSwing func(sim *Simulation, mhSwingSpell *Spell) *Spell

// Represents a generic weapon. Pets / unarmed / various other cases don't use
// actual weapon items so this is an abstraction of a Weapon.
type Weapon struct {
	BaseDamageMin        float64
	BaseDamageMax        float64
	AttackPowerPerDPS    float64
	SwingSpeed           float64
	NormalizedSwingSpeed float64
	CritMultiplier       float64
	SpellSchool          SpellSchool

	// The unit swinging it, stamped on by EnableAutoAttacks/setWeapon, see UnitRandomFloat.
	unit *Unit
}

func (weapon *Weapon) DPS() float64 {
	if weapon.SwingSpeed == 0 {
		return 0
	}
	return (weapon.BaseDamageMin + weapon.BaseDamageMax) / 2.0 / weapon.SwingSpeed
}

func newWeaponFromUnarmed(critMultiplier float64) Weapon {
	// These numbers are probably wrong but nobody cares.
	return Weapon{
		BaseDamageMin:        0,
		BaseDamageMax:        0,
		SwingSpeed:           1,
		NormalizedSwingSpeed: 1,
		CritMultiplier:       critMultiplier,
		AttackPowerPerDPS:    DefaultAttackPowerPerDPS,
	}
}

func newWeaponFromItem(item *Item, critMultiplier float64, bonusDps float64) Weapon {
	normalizedWeaponSpeed := 2.4
	if item.WeaponType == proto.WeaponType_WeaponTypeDagger {
		normalizedWeaponSpeed = 1.7
	} else if item.HandType == proto.HandType_HandTypeTwoHand {
		normalizedWeaponSpeed = 3.3
	} else if item.RangedWeaponType != proto.RangedWeaponType_RangedWeaponTypeUnknown {
		normalizedWeaponSpeed = 2.8
	}

	return Weapon{
		BaseDamageMin:        item.WeaponDamageMin + bonusDps*item.SwingSpeed,
		BaseDamageMax:        item.WeaponDamageMax + bonusDps*item.SwingSpeed,
		SwingSpeed:           item.SwingSpeed,
		NormalizedSwingSpeed: normalizedWeaponSpeed,
		CritMultiplier:       critMultiplier,
		AttackPowerPerDPS:    DefaultAttackPowerPerDPS,
	}
}

// Returns weapon stats using the main hand equipped weapon.
func (character *Character) WeaponFromMainHand(critMultiplier float64) Weapon {
	if weapon := character.GetMHWeapon(); weapon != nil {
		return newWeaponFromItem(weapon, critMultiplier, character.PseudoStats.BonusMHDps)
	} else {
		return newWeaponFromUnarmed(critMultiplier)
	}
}

// Returns weapon stats using the off-hand equipped weapon.
func (character *Character) WeaponFromOffHand(critMultiplier float64) Weapon {
	if weapon := character.GetOHWeapon(); weapon != nil {
		return newWeaponFromItem(weapon, critMultiplier, character.PseudoStats.BonusOHDps)
	} else {
		return Weapon{}
	}
}

// Returns weapon stats using the ranged equipped weapon.
func (character *Character) WeaponFromRanged(critMultiplier float64) Weapon {
	if weapon := character.GetRangedWeapon(); weapon != nil {
		return newWeaponFromItem(weapon, critMultiplier, character.PseudoStats.BonusRangedDps)
	} else {
		return Weapon{}
	}
}

func (weapon *Weapon) GetSpellSchool() SpellSchool {
	if weapon.SpellSchool == SpellSchoolNone {
		return SpellSchoolPhysical
	} else {
		return weapon.SpellSchool
	}
}

func (weapon *Weapon) EnemyWeaponDamage(sim *Simulation, attackPower float64, damageSpread float64) float64 {
	// Maximum damage range is 133% of minimum damage; AP contribution is % of minimum damage roll.
	// Patchwerk follows special damage range rules.
	// TODO: Scrape more logs to determine these values more accurately. AP defined in constants.go

	rand := 1 + damageSpread*sim.UnitRandomFloat(weapon.unit, "Enemy Weapon Damage")

	return weapon.BaseDamageMin * (rand + attackPower*EnemyAutoAttackAPCoefficient)
}

func (weapon *Weapon) BaseDamage(sim *Simulation) float64 {
	return weapon.BaseDamageMin + (weapon.BaseDamageMax-weapon.BaseDamageMin)*sim.UnitRandomFloat(weapon.unit, "Weapon Base Damage")
}

func (weapon *Weapon) AverageDamage() float64 {
	return (weapon.BaseDamageMin + weapon.BaseDamageMax) / 2
}

func (weapon *Weapon) CalculateWeaponDamage(sim *Simulation, attackPower float64) float64 {
	return weapon.BaseDamage(sim) + (weapon.SwingSpeed*attackPower)/weapon.AttackPowerPerDPS
}

func (weapon *Weapon) CalculateAverageWeaponDamage(attackPower float64) float64 {
	return weapon.AverageDamage() + (weapon.SwingSpeed*attackPower)/weapon.AttackPowerPerDPS
}

func (unit *Unit) MHWeaponDamage(sim *Simulation, attackPower float64) float64 {
	return unit.AutoAttacks.mh.CalculateWeaponDamage(sim, attackPower)
}

func (unit *Unit) OHWeaponDamage(sim *Simulation, attackPower float64) float64 {
	return 0.5 * unit.AutoAttacks.oh.CalculateWeaponDamage(sim, attackPower)
}

func (unit *Unit) RangedWeaponDamage(sim *Simulation, attackPower float64) float64 {
	return unit.AutoAttacks.ranged.CalculateWeaponDamage(sim, attackPower)
}

type MeleeDamageCalculator func(attackPower float64, bonusWeaponDamage float64) float64

// Returns whether this hit effect is associated with the main-hand weapon.
func (spell *Spell) IsMH() bool {
	return spell.ProcMask.Matches(ProcMaskMeleeMH)
}

// Returns whether this hit effect is associated with the off-hand weapon.
func (spell *Spell) IsOH() bool {
	return spell.ProcMask.Matches(ProcMaskMeleeOH)
}

// Returns whether this hit effect is associated with either melee weapon.
func (spell *Spell) IsMelee() bool {
	return spell.ProcMask.Matches(ProcMaskMelee)
}

func (aa *AutoAttacks) MH() *Weapon {
	return aa.mh.getWeapon()
}

func (aa *AutoAttacks) SetMH(weapon Weapon) {
	aa.mh.setWeapon(weapon)
}

func (aa *AutoAttacks) OH() *Weapon {
	return aa.oh.getWeapon()
}

func (aa *AutoAttacks) SetOH(weapon Weapon) {
	aa.oh.setWeapon(weapon)
}

func (aa *AutoAttacks) Ranged() *Weapon {
	return aa.ranged.getWeapon()
}

func (aa *AutoAttacks) SetRanged(weapon Weapon) {
	aa.ranged.setWeapon(weapon)
}

func (aa *AutoAttacks) MHAuto() *Spell {
	return aa.mh.spell
}

func (aa *AutoAttacks) OHAuto() *Spell {
	return aa.oh.spell
}

func (aa *AutoAttacks) RangedAuto() *Spell {
	return aa.ranged.spell
}

func (aa *AutoAttacks) OffhandSwingAt() time.Duration {
	return aa.oh.swingAt
}

// SetOffhandSwingAt has no sim to round to the unit's update with, so swing() does that.
func (aa *AutoAttacks) SetOffhandSwingAt(offhandSwingAt time.Duration) {
	aa.oh.timerAt = offhandSwingAt
	aa.oh.swingAt = offhandSwingAt
	aa.oh.held = false
}

func (aa *AutoAttacks) SetReplaceMHSwing(replaceSwing ReplaceMHSwing) {
	aa.mh.replaceSwing = replaceSwing
}

func (aa *AutoAttacks) MHConfig() *SpellConfig {
	return &aa.mh.config
}

func (aa *AutoAttacks) OHConfig() *SpellConfig {
	return &aa.oh.config
}

func (aa *AutoAttacks) RangedConfig() *SpellConfig {
	return &aa.ranged.config
}

type WeaponAttack struct {
	Weapon

	agent Agent
	unit  *Unit

	config SpellConfig
	spell  *Spell

	replaceSwing ReplaceMHSwing

	// timerAt is when the swing timer (m_attackTimer) runs out, swingAt the unit's update the swing
	// lands on. Haste and the other timer changes work on timerAt.
	timerAt time.Duration
	swingAt time.Duration

	// ran out mid-cast and waits for the cast to land, see castHold
	held bool

	// a cast just landed on the swing it held, which goes after the aura pass of that tick
	releasing bool

	// the timer stands still for a channel (SuspendRangedTimer, suspendMelee), with suspendedLeft to go
	// once it runs again. Parked while timerAt is NeverExpires.
	suspended     bool
	suspendedLeft time.Duration

	curSwingSpeed    float64
	curSwingDuration time.Duration

	// main hand only: extra attacks waiting for the unit's update at extraAttacksAt
	extraAttacks   []extraAttack
	extraAttacksAt time.Duration
}

type extraAttack struct {
	spell  *Spell
	target *Unit
}

func (wa *WeaponAttack) getWeapon() *Weapon {
	return &wa.Weapon
}

// setTimer doesn't reschedule: callers that move a running swing earlier call rescheduleWeaponAttack.
func (wa *WeaponAttack) setTimer(sim *Simulation, timerAt time.Duration) {
	wa.timerAt = timerAt
	wa.swingAt = sim.nextUpdate(wa.unit, timerAt)
	wa.held = false
	wa.releasing = false
}

func (wa *WeaponAttack) stopTimer() {
	wa.timerAt = NeverExpires
	wa.swingAt = NeverExpires
	wa.held = false
	wa.releasing = false
	wa.suspended = false
}

// park stops a suspended timer from running out, keeping what's left of it as of the update at from.
func (wa *WeaponAttack) park(from time.Duration) {
	wa.suspendedLeft = wa.timerAt - from
	wa.timerAt = NeverExpires
	wa.swingAt = NeverExpires
	wa.held = false
	wa.releasing = false
}

func (wa *WeaponAttack) setWeapon(weapon Weapon) {
	weapon.unit = wa.unit
	wa.Weapon = weapon
	wa.spell.CritMultiplier = weapon.CritMultiplier
	wa.updateSwingDuration(wa.curSwingSpeed)
}

// inlineable stub for swing
func (wa *WeaponAttack) trySwing(sim *Simulation, releasingHold bool) time.Duration {
	if len(wa.extraAttacks) > 0 {
		return wa.trySwingWithExtraAttacks(sim, releasingHold)
	}
	if sim.CurrentTime < wa.swingAt {
		return wa.swingAt
	}
	return wa.swing(sim, releasingHold)
}

// extra attacks go in Unit::Update, ahead of the melee Player::Update or the AI swings after it, cast or no cast
func (wa *WeaponAttack) trySwingWithExtraAttacks(sim *Simulation, releasingHold bool) time.Duration {
	if wa.extraAttacksAt <= sim.CurrentTime {
		wa.swingExtraAttacks(sim)
	}
	next := wa.swingAt
	if sim.CurrentTime >= wa.swingAt {
		next = wa.swing(sim, releasingHold)
	}
	if len(wa.extraAttacks) > 0 {
		next = min(next, wa.extraAttacksAt)
	}
	return next
}

// one pass takes them all, chained procs too: Unit::Update loops until extraAttacksTargets is empty
func (wa *WeaponAttack) swingExtraAttacks(sim *Simulation) {
	outer := sim.updating
	sim.updating = wa.unit
	for i := 0; i < len(wa.extraAttacks); i++ {
		ea := wa.extraAttacks[i]
		ea.spell.Cast(sim, ea.target)
	}
	wa.clearExtraAttacks()
	wa.unit.AutoAttacks.lastExtraAttack = nil
	sim.updating = outer
}

// nextAt is the next time the attack needs a pass, a pass that skips it included
func (wa *WeaponAttack) nextAt() time.Duration {
	if len(wa.extraAttacks) > 0 {
		return min(wa.swingAt, wa.extraAttacksAt)
	}
	return wa.swingAt
}

func (wa *WeaponAttack) clearExtraAttacks() {
	clear(wa.extraAttacks)
	wa.extraAttacks = wa.extraAttacks[:0]
}

// QueueExtraAttack is SPELL_EFFECT_ADD_EXTRA_ATTACKS (Hand of Justice, Sword Specialization): the unit's next
// Unit::Update swings spell, a plain main-hand swing, at target, after its auras and before its melee
// (HandleProcExtraAttackFor). A proc off its own melee misses that update's pass and waits for the next one.
// endsChain is Sword Specialization's: no extra attack procs while it's the last one (CanProcExtraAttack).
func (aa *AutoAttacks) QueueExtraAttack(sim *Simulation, spell *Spell, target *Unit, endsChain bool) {
	// main hand off the weapon attack list, nothing would swing it
	if !aa.enabled || !aa.AutoSwingMelee {
		return
	}
	aa.lastExtraAttack, aa.lastExtraAttackEndsChain = spell, endsChain
	mh := &aa.mh
	if len(mh.extraAttacks) == 0 {
		at := sim.nextUpdate(mh.unit, sim.CurrentTime)
		if aa.inMelee {
			at = sim.nextUpdate(mh.unit, sim.CurrentTime+1)
		}
		mh.extraAttacksAt = at
		sim.rescheduleWeaponAttack(at)
	}
	mh.extraAttacks = append(mh.extraAttacks, extraAttack{spell: spell, target: target})
}

// CanProcExtraAttack is AuraEffect::CheckEffectProc for a proc that queues spell: not while spell is the last extra
// attack, nor while that one ends the chain, its own swing included.
func (aa *AutoAttacks) CanProcExtraAttack(spell *Spell) bool {
	return aa.lastExtraAttack == nil || aa.lastExtraAttack != spell && !aa.lastExtraAttackEndsChain
}

func (wa *WeaponAttack) swing(sim *Simulation, releasingHold bool) time.Duration {
	wa.releasing = false
	// SetOffhandSwingAt can leave a swing between the unit's updates
	if at := sim.nextUpdate(wa.unit, wa.swingAt); at > sim.CurrentTime {
		wa.swingAt = at
		return at
	}
	aa := &wa.unit.AutoAttacks
	// a creature's landings due now go first (m_Events, ahead of UpdateAI), and as its event pass, so before
	// sim.updating is set
	if wa.unit.Type != PlayerUnit && sim.landOwnDue(wa.unit) {
		if !aa.enabled {
			return NeverExpires
		}
		if wa.swingAt > sim.CurrentTime {
			return wa.swingAt
		}
	}
	outer := sim.updating
	defer func(outer *Unit) { sim.updating = outer }(outer)
	sim.updating = wa.unit

	// a creature's auras tick in Unit::Update, ahead of the AI that swings: Creature::Update. A tick can
	// stop or move the swing.
	if wa.unit.Type != PlayerUnit && len(wa.unit.tickingDots) > 0 && wa.unit.runDueTicks(sim, nil) {
		if !aa.enabled {
			return NeverExpires
		}
		if wa.swingAt > sim.CurrentTime {
			return wa.swingAt
		}
	}
	if until, held := wa.castHold(sim); held {
		return wa.hold(until)
	}

	if wa == &aa.oh {
		// the server checks the main hand first, and the off hand sits out an update the main hand swung on
		if aa.mh.swingAt <= sim.CurrentTime {
			return sim.CurrentTime
		}
		if aa.mhSwungAt == sim.CurrentTime {
			wa.swingAt = sim.nextUpdate(wa.unit, sim.CurrentTime+1)
			return wa.swingAt
		}
	}

	if wa.replaceSwing != nil {
		// Need to check APL here to allow last-moment HS queue casts. The session takes them ahead of
		// the unit's update, so an aura one puts on isn't this update's own.
		sim.updating = outer
		wa.unit.Rotation.DoNextAction(sim)
		sim.updating = wa.unit

		// that action can cancel auto attacks outright (a shapeshift, Vanish): nothing left to swing
		if !aa.enabled {
			return NeverExpires
		}
		// an extra attack it procced goes in this update's Unit::Update, before the swing
		if len(wa.extraAttacks) > 0 && wa.extraAttacksAt <= sim.CurrentTime {
			wa.swingExtraAttacks(sim)
		}

		// the server takes casts before it gets to melee, so a fresh one can restart, pause or hold
		// this swing. Except when this swing is the one landing right now: Unit::Update clears
		// UNIT_STATE_CASTING in _UpdateSpells before Player::Update's melee check runs, and anything
		// cast in reaction to that landing only takes effect next update (ProcessSpellQueue, or a new
		// packet). A chained hardcast here can't hold the very swing its own landing just freed.
		if !releasingHold {
			if wa.swingAt > sim.CurrentTime {
				return wa.swingAt
			}
			if until, held := wa.castHold(sim); held {
				return wa.hold(until)
			}
		}
	}

	if wa == &aa.mh {
		aa.mhSwungAt = sim.CurrentTime
	}

	attackSpell := wa.spell
	// Need to check this again in case the DoNextAction call swapped items.
	if wa.replaceSwing != nil {
		// Allow MH swing to be overridden for abilities like Heroic Strike.
		attackSpell = wa.replaceSwing(sim, attackSpell)
	}

	// Update swing timer BEFORE the cast, so that APL checks for TimeToNextAuto behave correctly
	// if the attack causes APL evaluations (e.g. from rage gain).
	// Restarts from this update, so whatever the timer overshot is lost.
	// Auto Shot fires in _UpdateSpells, one update after its timer runs out, but it also restarts the
	// timer before that update's decrement, so it still lands on the first update past timerAt like melee.
	wa.setTimer(sim, sim.CurrentTime+wa.curSwingDuration)
	if wa.suspended {
		wa.park(sim.CurrentTime)
	}
	// a melee swing restarts the ranged timer too; a restart can land earlier than a pushed-back timer
	if wa != &aa.ranged && aa.AutoSwingRanged {
		aa.ranged.setTimer(sim, sim.CurrentTime+aa.ranged.curSwingDuration)
		sim.rescheduleWeaponAttack(aa.ranged.swingAt)
	}
	// and every Auto Shot restarts both melee timers (Unit::_UpdateAutoRepeatSpell)
	if wa == &aa.ranged && aa.AutoSwingMelee {
		aa.mh.setTimer(sim, sim.CurrentTime+aa.mh.curSwingDuration)
		sim.rescheduleWeaponAttack(aa.mh.swingAt)
		if aa.IsDualWielding {
			aa.oh.setTimer(sim, sim.CurrentTime+aa.oh.curSwingDuration)
			sim.rescheduleWeaponAttack(aa.oh.swingAt)
		}
	}
	outerMelee := aa.inMelee
	aa.inMelee = wa != &aa.ranged
	if aa.inMelee {
		aa.lastExtraAttack = nil
	}
	attackSpell.Cast(sim, wa.unit.CurrentTarget)

	if !sim.Options.Interactive && wa.unit.Rotation != nil {
		wa.unit.Rotation.DoNextAction(sim)
	}
	aa.inMelee = outerMelee

	return wa.swingAt
}

// castHold is whether a cast in progress holds this swing, and until when. Player::Update skips melee
// while UNIT_STATE_CASTING is set (UnitAI::DoMeleeAttackIfReady for creatures), and Auto Shot waits out
// every cast but a SPELL_ATTR2_DO_NOT_RESET_COMBAT_TIMERS one (Unit::IsNonMeleeSpellCast). The timer
// keeps running meanwhile, so the swing goes on the update the cast lands.
func (wa *WeaponAttack) castHold(sim *Simulation) (time.Duration, bool) {
	hc := &wa.unit.Hardcast
	// still casting at Expires itself: a creature's weapon attacks run before the pending action that lands
	// its cast (a player's landing goes ahead of them)
	if hc.OnComplete == nil || hc.Expires == startingCDTime || hc.Expires < sim.CurrentTime {
		return 0, false
	}
	// Even Auto Shot waits on the update the cast lands, since spell events run before
	// Unit::_UpdateSpells. Otherwise the shot's APL call could start a new cast over this one.
	if wa == &wa.unit.AutoAttacks.ranged && hc.keepsCombatTimers && hc.Expires > sim.CurrentTime {
		return 0, false
	}
	return hc.Expires, true
}

// hold parks the swing until the cast lands, where releaseCastHold swings it. The +1 ns wake only
// matters if nothing completes the cast, and keeps the tie at until from looping.
func (wa *WeaponAttack) hold(until time.Duration) time.Duration {
	wa.held = true
	wa.swingAt = until
	return until + 1
}

func (wa *WeaponAttack) updateSwingDuration(curSwingSpeed float64) {
	wa.curSwingSpeed = curSwingSpeed
	wa.curSwingDuration = DurationFromSeconds(wa.SwingSpeed / wa.curSwingSpeed)
}

func (wa *WeaponAttack) addWeaponAttack(sim *Simulation, swingSpeed float64) {
	wa.updateSwingDuration(swingSpeed)
	sim.addWeaponAttack(wa)
	sim.rescheduleWeaponAttack(wa.swingAt)
}

type AutoAttacks struct {
	AutoSwingMelee  bool
	AutoSwingRanged bool

	IsDualWielding bool

	mh     WeaponAttack
	oh     WeaponAttack
	ranged WeaponAttack

	enabled    bool
	NotEngaged bool

	// a melee swing, or the action right after it, is running: past this update's extra attacks
	inMelee bool

	// the update the main hand last swung on, extra attacks not counted
	mhSwungAt time.Duration

	// Unit::_lastExtraAttackSpell: the last extra attack queued, till a plain melee swing or the pass that
	// swings it. lastExtraAttackEndsChain is set for Sword Specialization's.
	lastExtraAttack          *Spell
	lastExtraAttackEndsChain bool
}

// Options for initializing auto attacks.
type AutoAttackOptions struct {
	MainHand        Weapon
	OffHand         Weapon
	Ranged          Weapon
	AutoSwingMelee  bool // If true, core engine will handle calling SwingMelee() for you.
	AutoSwingRanged bool // If true, core engine will handle calling SwingRanged() for you.
	ReplaceMHSwing  ReplaceMHSwing
}

func (unit *Unit) EnableAutoAttacks(agent Agent, options AutoAttackOptions) {
	if options.MainHand.AttackPowerPerDPS == 0 {
		options.MainHand.AttackPowerPerDPS = DefaultAttackPowerPerDPS
	}
	if options.OffHand.AttackPowerPerDPS == 0 {
		options.OffHand.AttackPowerPerDPS = DefaultAttackPowerPerDPS
	}
	options.MainHand.unit = unit
	options.OffHand.unit = unit
	options.Ranged.unit = unit

	unit.AutoAttacks = AutoAttacks{
		AutoSwingMelee:  options.AutoSwingMelee,
		AutoSwingRanged: options.AutoSwingRanged,

		IsDualWielding: options.OffHand.SwingSpeed != 0,

		mh: WeaponAttack{
			agent:        agent,
			unit:         unit,
			Weapon:       options.MainHand,
			replaceSwing: options.ReplaceMHSwing,
		},
		oh: WeaponAttack{
			agent:  agent,
			unit:   unit,
			Weapon: options.OffHand,
		},
		ranged: WeaponAttack{
			agent:  agent,
			unit:   unit,
			Weapon: options.Ranged,
		},
	}

	unit.AutoAttacks.mh.config = SpellConfig{
		ActionID:    ActionID{OtherID: proto.OtherAction_OtherActionAttack, Tag: 1},
		SpellSchool: options.MainHand.GetSpellSchool(),
		ProcMask:    ProcMaskMeleeMHAuto,
		Flags:       SpellFlagMeleeMetrics | SpellFlagIncludeTargetBonusDamage | SpellFlagNoOnCastComplete,

		DamageMultiplier: 1,
		CritMultiplier:   options.MainHand.CritMultiplier,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			baseDamage := spell.MHStrikeDamage(sim, spell.MeleeAttackPower())

			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWhite)
		},
	}

	unit.AutoAttacks.oh.config = SpellConfig{
		ActionID:    ActionID{OtherID: proto.OtherAction_OtherActionAttack, Tag: 2},
		SpellSchool: options.OffHand.GetSpellSchool(),
		ProcMask:    ProcMaskMeleeOHAuto,
		Flags:       SpellFlagMeleeMetrics | SpellFlagIncludeTargetBonusDamage | SpellFlagNoOnCastComplete,

		DamageMultiplier:   1,
		CritMultiplier:     options.OffHand.CritMultiplier,
		ThreatMultiplier:   1,
		TotalPctMultiplier: 1,

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			baseDamage := spell.OHStrikeDamage(sim, spell.MeleeAttackPower())

			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWhite)
		},
	}

	unit.AutoAttacks.ranged.config = SpellConfig{
		ActionID:    ActionID{OtherID: proto.OtherAction_OtherActionShoot},
		SpellSchool: options.Ranged.GetSpellSchool(),
		ProcMask:    ProcMaskRangedAuto,
		Flags:       SpellFlagMeleeMetrics | SpellFlagIncludeTargetBonusDamage,

		DamageMultiplier: 1,
		CritMultiplier:   options.Ranged.CritMultiplier,
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *Simulation, target *Unit, spell *Spell) {
			// Hunter's Mark comes with the flat weapon hit bonus (weaponAttackPowerBonus)
			baseDamage := spell.RangedStrikeDamage(sim, spell.Unit.stats[stats.RangedAttackPower], 0)
			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeRangedHitAndCrit)
		},
	}

	if unit.Type == EnemyUnit {
		unit.AutoAttacks.mh.config.ApplyEffects = func(sim *Simulation, target *Unit, spell *Spell) {
			ap := max(0, spell.Unit.stats[stats.AttackPower])
			baseDamage := spell.Unit.AutoAttacks.mh.EnemyWeaponDamage(sim, ap, spell.Unit.PseudoStats.DamageSpread)

			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeEnemyMeleeWhite)
		}
		unit.AutoAttacks.oh.config.ApplyEffects = func(sim *Simulation, target *Unit, spell *Spell) {
			ap := max(0, spell.Unit.stats[stats.AttackPower])
			baseDamage := spell.Unit.AutoAttacks.mh.EnemyWeaponDamage(sim, ap, spell.Unit.PseudoStats.DamageSpread) * 0.5

			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeEnemyMeleeWhite)
		}
	}
}

func (aa *AutoAttacks) finalize() {
	if aa.AutoSwingMelee {
		aa.mh.spell = aa.mh.unit.GetOrRegisterSpell(aa.mh.config)

		// Will keep keep the OH spell registered for Item swapping
		aa.oh.spell = aa.oh.unit.GetOrRegisterSpell(aa.oh.config)
	}
	if aa.AutoSwingRanged {
		aa.ranged.spell = aa.ranged.unit.GetOrRegisterSpell(aa.ranged.config)
	}
}

func (aa *AutoAttacks) reset(sim *Simulation) {
	if !aa.AutoSwingMelee && !aa.AutoSwingRanged {
		return
	}

	aa.enabled = false
	aa.inMelee = false
	aa.mhSwungAt = NeverExpires
	aa.mh.clearExtraAttacks()
	aa.lastExtraAttack = nil

	aa.mh.stopTimer()
	aa.oh.stopTimer()

	if aa.AutoSwingMelee {
		aa.mh.updateSwingDuration(aa.mh.unit.SwingSpeed())
		aa.mh.setTimer(sim, 0)

		if aa.IsDualWielding {
			aa.oh.updateSwingDuration(aa.mh.curSwingSpeed)
			// startPull staggers it behind the main hand
			aa.oh.setTimer(sim, 0)
		}
	}

	aa.ranged.stopTimer()

	if aa.AutoSwingRanged {
		aa.ranged.updateSwingDuration(aa.ranged.unit.RangedSwingSpeed())
		aa.ranged.setTimer(sim, 0)
	}
}

func (aa *AutoAttacks) startPull(sim *Simulation) {
	if !aa.AutoSwingMelee && !aa.AutoSwingRanged {
		return
	}

	if aa.enabled || aa.NotEngaged {
		return
	}

	aa.enabled = true

	if aa.AutoSwingMelee {
		aa.mh.addWeaponAttack(sim, aa.mh.unit.SwingSpeed())
		if aa.IsDualWielding {
			aa.oh.staggerNewAttack(sim, &aa.mh)
			aa.oh.addWeaponAttack(sim, aa.mh.curSwingSpeed)
		}
	}

	if aa.AutoSwingRanged {
		aa.ranged.addWeaponAttack(sim, aa.ranged.unit.RangedSwingSpeed())
	}
}

// staggerNewAttack is Unit::Attack on a new attack, not a target switch: the off hand waits at least half
// the main hand's hasted attack time behind it, ready or not.
func (wa *WeaponAttack) staggerNewAttack(sim *Simulation, mh *WeaponAttack) {
	wa.setTimer(sim, max(wa.timerAt, max(mh.timerAt, sim.CurrentTime)+mh.curSwingDuration/2))
}

// Stops the auto swing action for the rest of the iteration. Used for pets
// after being disabled.
func (aa *AutoAttacks) CancelAutoSwing(sim *Simulation) {
	if !aa.AutoSwingMelee && !aa.AutoSwingRanged {
		return
	}

	if !aa.enabled {
		return
	}

	aa.enabled = false

	if aa.AutoSwingMelee {
		// nothing swings them off the list, and stale ones mustn't go once it's back
		aa.mh.clearExtraAttacks()
		aa.lastExtraAttack = nil
		sim.removeWeaponAttack(&aa.mh)
		if aa.IsDualWielding {
			sim.removeWeaponAttack(&aa.oh)
		}
	}

	if aa.AutoSwingRanged {
		sim.removeWeaponAttack(&aa.ranged)
	}
}

// EnableAutoSwing starts auto attacks again as a new attack, out of stealth say.
func (aa *AutoAttacks) EnableAutoSwing(sim *Simulation) {
	aa.enableAutoSwing(sim, true)
}

// SwitchAutoSwingBack starts them again on a target switch, a boss taunted back: no off-hand stagger.
func (aa *AutoAttacks) SwitchAutoSwingBack(sim *Simulation) {
	aa.enableAutoSwing(sim, false)
}

func (aa *AutoAttacks) enableAutoSwing(sim *Simulation, newAttack bool) {
	if !aa.AutoSwingMelee && !aa.AutoSwingRanged {
		return
	}

	if aa.enabled || aa.NotEngaged {
		return
	}

	aa.enabled = true

	if aa.AutoSwingMelee {
		aa.mh.setTimer(sim, max(aa.mh.timerAt, sim.CurrentTime, 0))
		aa.mh.addWeaponAttack(sim, aa.mh.unit.SwingSpeed())
		if aa.IsDualWielding {
			aa.oh.setTimer(sim, max(aa.oh.timerAt, sim.CurrentTime, 0))
			if newAttack {
				aa.oh.staggerNewAttack(sim, &aa.mh)
			}
			aa.oh.addWeaponAttack(sim, aa.mh.unit.SwingSpeed())
		}
	}

	if aa.AutoSwingRanged {
		aa.ranged.setTimer(sim, max(aa.ranged.timerAt, sim.CurrentTime, 0))
		aa.ranged.addWeaponAttack(sim, aa.ranged.unit.RangedSwingSpeed())
	}
}

// The amount of time between two MH swings.
func (aa *AutoAttacks) MainhandSwingSpeed() time.Duration {
	return aa.mh.curSwingDuration
}

// The amount of time between two OH swings.
func (aa *AutoAttacks) OffhandSwingSpeed() time.Duration {
	return aa.oh.curSwingDuration
}

// rescaleTimer is Unit::ApplyAttackTimePercentMod: a haste change keeps the remaining fraction of a
// running timer, and does the same to what a channel or an ATTR2_DO_NOT_RESET_COMBAT_TIMERS cast has
// frozen (suspendedLeft), since that's still the same stored timer value, just not counting down.
func (wa *WeaponAttack) rescaleTimer(sim *Simulation, f float64) {
	switch remainingSwingTime := wa.timerAt - sim.CurrentTime; {
	case wa.timerAt == NeverExpires:
		if wa.suspended {
			wa.suspendedLeft = time.Duration(float64(wa.suspendedLeft) * f)
		}
	case remainingSwingTime > 0:
		wa.setTimer(sim, sim.CurrentTime+time.Duration(float64(remainingSwingTime)*f))
		sim.rescheduleWeaponAttack(wa.swingAt)
	}
}

func (aa *AutoAttacks) UpdateSwingTimers(sim *Simulation) {
	if !aa.enabled {
		return
	}

	if aa.AutoSwingRanged {
		oldSwingSpeed := aa.ranged.curSwingSpeed
		aa.ranged.updateSwingDuration(aa.ranged.unit.RangedSwingSpeed())
		aa.ranged.rescaleTimer(sim, oldSwingSpeed/aa.ranged.curSwingSpeed)
	}

	if aa.AutoSwingMelee {
		oldSwingSpeed := aa.mh.curSwingSpeed
		aa.mh.updateSwingDuration(aa.mh.unit.SwingSpeed())
		f := oldSwingSpeed / aa.mh.curSwingSpeed
		aa.mh.rescaleTimer(sim, f)

		if aa.IsDualWielding {
			aa.oh.updateSwingDuration(aa.mh.curSwingSpeed)
			aa.oh.rescaleTimer(sim, f)
		}
	}
}

// StopMeleeUntil should be used whenever a non-melee spell is cast. It stops melee, then restarts it
// at end of cast, but with a reset swing timer (as if swings had just landed).
func (aa *AutoAttacks) StopMeleeUntil(sim *Simulation, readyAt time.Duration, desyncOH bool) {
	if !aa.AutoSwingMelee { // if not auto swinging, don't auto restart.
		return
	}

	aa.mh.setTimer(sim, readyAt+aa.mh.curSwingDuration)
	sim.rescheduleWeaponAttack(aa.mh.swingAt)

	if aa.IsDualWielding {
		ohTimerAt := readyAt + aa.oh.curSwingDuration
		if desyncOH {
			// Used by warrior to desync offhand after unglyphed Shattering Throw.
			ohTimerAt += aa.oh.curSwingDuration / 2
		}
		aa.oh.setTimer(sim, ohTimerAt)
		sim.rescheduleWeaponAttack(aa.oh.swingAt)
	}
}

// resetSwingTimers is Unit::resetAttackTimer on every hand, ranged included, as a cast that resets
// autos does: each timer restarts in full at readyAt.
func (aa *AutoAttacks) resetSwingTimers(sim *Simulation, readyAt time.Duration) {
	if aa.AutoSwingMelee {
		aa.mh.setTimer(sim, readyAt+aa.mh.curSwingDuration)
		sim.rescheduleWeaponAttack(aa.mh.swingAt)
		if aa.IsDualWielding {
			aa.oh.setTimer(sim, readyAt+aa.oh.curSwingDuration)
			sim.rescheduleWeaponAttack(aa.oh.swingAt)
		}
	}
	if aa.AutoSwingRanged {
		aa.ranged.setTimer(sim, readyAt+aa.ranged.curSwingDuration)
		sim.rescheduleWeaponAttack(aa.ranged.swingAt)
	}
}

// suspendMelee is SuspendRangedTimer's melee twin, for a cast or channel that keeps combat timers
// (Slam, Army of the Dead): both melee timers stand still where they are once the server takes it, and
// a haste change meanwhile rescales what's left of the frozen timer (UpdateSwingTimers), not just the
// time until the freeze ends.
func (aa *AutoAttacks) suspendMelee(sim *Simulation) {
	if !aa.AutoSwingMelee {
		return
	}
	from := sim.nextUpdate(aa.mh.unit, sim.CurrentTime)
	for _, wa := range []*WeaponAttack{&aa.mh, &aa.oh} {
		if wa == &aa.oh && !aa.IsDualWielding {
			continue
		}
		wa.suspended = true
		if wa.swingAt > from && wa.timerAt != NeverExpires {
			wa.park(from)
		}
	}
}

// resumeMelee is ResumeRangedTimer's melee twin: it swings anything the freeze left overdue right away,
// main hand before off hand, the way releaseCastHold does for a swing that only waited out the cast.
func (aa *AutoAttacks) resumeMelee(sim *Simulation) {
	if !aa.AutoSwingMelee {
		return
	}
	for _, wa := range []*WeaponAttack{&aa.mh, &aa.oh} {
		if wa == &aa.oh && !aa.IsDualWielding {
			continue
		}
		if !wa.suspended {
			continue
		}
		wa.suspended = false
		if wa.timerAt != NeverExpires {
			continue
		}
		wa.setTimer(sim, sim.CurrentTime+wa.suspendedLeft)
		if aa.enabled && wa.unit.Type == PlayerUnit && wa.swingAt <= sim.CurrentTime {
			// overdue: Player::Update swings it after this update's auras
			wa.releasing = true
			sim.rescheduleWeaponAttack(sim.CurrentTime)
		} else if aa.enabled {
			sim.rescheduleWeaponAttack(wa.trySwing(sim, true))
		}
	}
}

// releaseCastHold swings what a cast held, right as it lands and before anything cast after it. Auto
// Shot goes first and at once, as Unit::_UpdateSpells fires it ahead of the unit's auras. Melee waits for
// that tick's aura pass (Player::Update runs after), and passes releasingHold through so a cast this
// triggers can't turn around and hold the same swing (see swing()).
func (aa *AutoAttacks) releaseCastHold(sim *Simulation) {
	for _, wa := range []*WeaponAttack{&aa.ranged, &aa.mh, &aa.oh} {
		if !wa.held {
			continue
		}
		// an earlier hand's swing can restart this one, which clears held
		wa.held = false
		if !aa.enabled {
			continue
		}
		if wa == &aa.ranged || wa.unit.Type != PlayerUnit {
			sim.rescheduleWeaponAttack(wa.trySwing(sim, true))
			continue
		}
		wa.releasing = true
		sim.rescheduleWeaponAttack(sim.CurrentTime)
	}
}

// SuspendRangedTimer is Unit::Update's suspendRangedAttackTimer, for a player channeling a spell with
// SPELL_ATTR2_DO_NOT_RESET_COMBAT_TIMERS (Volley): the ranged timer skips its decrement every update
// the channel is active, starting with the one that takes the cast. Auto Shot isn't held, so a shot
// already due still goes, and its restarted timer stands still too.
func (aa *AutoAttacks) SuspendRangedTimer(sim *Simulation) {
	wa := &aa.ranged
	if !aa.AutoSwingRanged || wa.suspended {
		return
	}
	wa.suspended = true
	if from := sim.nextUpdate(wa.unit, sim.CurrentTime); wa.swingAt > from && wa.timerAt != NeverExpires {
		wa.park(from)
	}
}

// ResumeRangedTimer lets the ranged timer run again as the channel ends. The update the channel ends
// on already decrements it, the way a timer restarted before Unit::Update's decrement counts.
func (aa *AutoAttacks) ResumeRangedTimer(sim *Simulation) {
	wa := &aa.ranged
	if !wa.suspended {
		return
	}
	wa.suspended = false
	if wa.timerAt != NeverExpires {
		return
	}
	wa.setTimer(sim, sim.CurrentTime+wa.suspendedLeft)
	if aa.enabled {
		sim.rescheduleWeaponAttack(wa.swingAt)
	}
}

func (aa *AutoAttacks) DelayRangedUntil(sim *Simulation, readyAt time.Duration) {
	if readyAt <= aa.ranged.timerAt {
		return
	}

	aa.ranged.setTimer(sim, readyAt)
	sim.rescheduleWeaponAttack(aa.ranged.swingAt)
}

// Returns the time at which the next attack will occur.
func (aa *AutoAttacks) NextAttackAt() time.Duration {
	return min(aa.mh.swingAt, aa.oh.swingAt)
}

type PPMManager struct {
	procMasks   []ProcMask
	procChances []float64
}

// Returns whether the effect procced.
func (ppmm *PPMManager) Proc(sim *Simulation, procMask ProcMask, label string) bool {
	for i, m := range ppmm.procMasks {
		if m.Matches(procMask) {
			return sim.RandomFloat(label) < ppmm.procChances[i]
		}
	}
	return false
}

func (ppmm *PPMManager) Chance(procMask ProcMask) float64 {
	for i, m := range ppmm.procMasks {
		if m.Matches(procMask) {
			return ppmm.procChances[i]
		}
	}
	return 0
}

func (aa *AutoAttacks) NewPPMManager(ppm float64, procMask ProcMask) PPMManager {
	if !aa.AutoSwingMelee && !aa.AutoSwingRanged {
		return PPMManager{}
	}

	ppmm := PPMManager{procMasks: make([]ProcMask, 0, 2), procChances: make([]float64, 0, 2)}

	mergeOrAppend := func(speed float64, mask ProcMask) {
		if speed == 0 || mask == 0 {
			return
		}

		if i := slices.Index(ppmm.procChances, speed); i != -1 {
			ppmm.procMasks[i] |= mask
			return
		}

		ppmm.procMasks = append(ppmm.procMasks, mask)
		ppmm.procChances = append(ppmm.procChances, speed)
	}

	mergeOrAppend(aa.mh.SwingSpeed, procMask&^ProcMaskRanged&^ProcMaskMeleeOH) // "everything else", even if not explicitly flagged MH
	mergeOrAppend(aa.oh.SwingSpeed, procMask&ProcMaskMeleeOH)
	mergeOrAppend(aa.ranged.SwingSpeed, procMask&ProcMaskRanged)

	for i := range ppmm.procChances {
		ppmm.procChances[i] *= ppm / 60
	}

	return ppmm
}

// Returns whether a PPM-based effect procced.
// Using NewPPMManager() is preferred; this function should only be used when
// the attacker is not known at initialization time.
func (aa *AutoAttacks) PPMProc(sim *Simulation, ppm float64, procMask ProcMask, label string, spell *Spell) bool {
	if !aa.AutoSwingMelee && !aa.AutoSwingRanged {
		return false
	}

	switch {
	case spell.ProcMask.Matches(procMask &^ ProcMaskMeleeOH &^ ProcMaskRanged):
		return sim.RandomFloat(label) < ppm*aa.mh.SwingSpeed/60.0
	case spell.ProcMask.Matches(procMask & ProcMaskMeleeOH):
		return sim.RandomFloat(label) < ppm*aa.oh.SwingSpeed/60.0
	case spell.ProcMask.Matches(procMask & ProcMaskRanged):
		return sim.RandomFloat(label) < ppm*aa.ranged.SwingSpeed/60.0
	}
	return false
}

func (unit *Unit) applyParryHaste() {
	if !unit.PseudoStats.ParryHaste || !unit.AutoAttacks.AutoSwingMelee {
		return
	}

	unit.RegisterAura(Aura{
		Label:    "Parry Haste",
		Duration: NeverExpires,
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if !result.Outcome.Matches(OutcomeParry) {
				return
			}

			mh := &aura.Unit.AutoAttacks.mh
			remainingTime := mh.timerAt - sim.CurrentTime
			swingSpeed := mh.curSwingDuration
			minRemainingTime := time.Duration(float64(swingSpeed) * 0.2) // 20% of Swing Speed
			defaultReduction := minRemainingTime * 2                     // 40% of Swing Speed

			if remainingTime <= minRemainingTime {
				return
			}

			parryHasteReduction := min(defaultReduction, remainingTime-minRemainingTime)
			mh.setTimer(sim, mh.timerAt-parryHasteReduction)
			if sim.Log != nil {
				aura.Unit.Log(sim, "MH Swing reduced by %s due to parry haste, will now occur at %s", parryHasteReduction, mh.swingAt)
			}

			sim.rescheduleWeaponAttack(mh.swingAt)
		},
	})
}

func (wa *WeaponAttack) isPlayerShot() bool {
	return wa.unit.Type == PlayerUnit && wa == &wa.unit.AutoAttacks.ranged
}
