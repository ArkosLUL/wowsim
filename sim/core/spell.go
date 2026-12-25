package core

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/wowsims/wotlk/sim/core/serverdata"
	"github.com/wowsims/wotlk/sim/core/stats"
)

type ApplySpellResults func(sim *Simulation, target *Unit, spell *Spell)
type ExpectedDamageCalculator func(sim *Simulation, target *Unit, spell *Spell, useSnapshot bool) *SpellResult
type CanCastCondition func(sim *Simulation, target *Unit) bool

type SpellConfig struct {
	// See definition of Spell (below) for comments on these.
	ActionID
	SpellSchool  SpellSchool
	ProcMask     ProcMask
	Flags        SpellFlag
	MissileSpeed float64
	BaseCost     float64
	MetricSplits int

	ManaCost   ManaCostOptions
	EnergyCost EnergyCostOptions
	RageCost   RageCostOptions
	RuneCost   RuneCostOptions
	FocusCost  FocusCostOptions

	Cast CastConfig
	// must not change the sim (logging is fine): the APL skips it while the spell can't be cast anyway
	ExtraCastCondition CanCastCondition

	BonusHitRating       float64
	BonusCritRating      float64
	BonusSpellPower      float64
	BonusExpertiseRating float64
	BonusArmorPenRating  float64

	DamageMultiplier         float64
	DamageMultiplierAdditive float64
	CritMultiplier           float64
	// starts Spell.TotalPctMultiplier; 0 means 1
	TotalPctMultiplier float64

	// the spell's threat mods (SPELLMOD_THREAT); 0 means it makes no threat at all
	ThreatMultiplier float64

	// starts Spell.HealingTakenCoefficient
	HealingTakenCoefficient float64

	// Deprecated: the cast's bonus comes from the server data (threat.go); RegisterSpell panics on one.
	FlatThreatBonus float64
	// the server spell whose spell_threat row, level and targets the threat follows, when the sim spell
	// stands for another one (a dot whose ticks the server casts as a spell of their own); ActionID's by default
	ThreatSpellID int32
	// no cast bonus: the server deals this through an aura (a damage shield, a proc trigger damage
	// aura) and casts nothing
	NoThreatBonus bool

	// Performs the actions of this spell.
	ApplyEffects ApplySpellResults

	// Optional field. Calculates expected average damage.
	ExpectedInitialDamage ExpectedDamageCalculator
	ExpectedTickDamage    ExpectedDamageCalculator

	// the numbers of the direct damage or heal; a Dot's or Hot's ticks declare theirs in DotConfig.Tick
	Direct SpellEffect
	// talents, glyphs, relics and set bonuses on the declared rank values, for Direct and the ticks alike
	Mods []SpellMod

	Dot    DotConfig
	Hot    DotConfig
	Shield ShieldConfig

	RelatedAuras []AuraArray
}

type Spell struct {
	// ID for this spell.
	ActionID

	// The unit who will perform this spell.
	Unit *Unit

	// Fire, Frost, Shadow, etc.
	SpellSchool SpellSchool
	SchoolIndex stats.SchoolIndex

	// Controls which effects can proc from this spell.
	ProcMask ProcMask

	// Flags
	Flags SpellFlag

	// Speed in yards/second. Spell missile speeds can be found in the game data.
	// Example: https://wow.tools/dbc/?dbc=spellmisc&build=3.4.0.44996
	MissileSpeed float64

	ResourceMetrics *ResourceMetrics
	healthMetrics   []*ResourceMetrics

	Cost               SpellCost // Cost for the spell.
	DefaultCast        Cast      // Default cast parameters with all static effects applied.
	CD                 Cooldown
	SharedCD           Cooldown
	ExtraCastCondition CanCastCondition

	castTimeFn func(spell *Spell) time.Duration // allows to override CastTime()

	// Performs a cast of this spell.
	castFn CastSuccessFunc

	SpellMetrics      []SpellMetrics
	splitSpellMetrics [][]SpellMetrics // Used to split metrics by some condition.
	casts             int              // Sum of casts on all targets, for efficient CPM calculation

	// Performs the actions of this spell.
	ApplyEffects ApplySpellResults

	// Optional field. Calculates expected average damage.
	expectedInitialDamageInternal ExpectedDamageCalculator
	expectedTickDamageInternal    ExpectedDamageCalculator

	// The current or most recent cast data.
	CurCast Cast

	BonusHitRating           float64
	BonusCritRating          float64
	BonusSpellPower          float64
	BonusExpertiseRating     float64
	BonusArmorPenRating      float64
	IgnoreArmorPct           float64 // summed SPELLMOD_IGNORE_ARMOR percents as a fraction, -0.75 leaves a quarter of the armor
	CastTimeMultiplier       float64
	CostMultiplier           float64 // 1 plus the summed SPELLMOD_COST percents of this spell
	CostFlat                 float64 // summed SPELLMOD_COST flat mods, in the spell's resource units
	DamageMultiplier         float64
	DamageMultiplierAdditive float64
	CritMultiplier           float64
	// the part of DamageMultiplier that's in the hand's TOTAL_PCT, which a physical weapon hit's flat attack power
	// bonus doesn't take: an item-restricted aura 79 (Ranged Weapon Specialization on ranged attacks) or the off
	// hand's SPELL_AURA_MOD_OFFHAND_DAMAGE_PCT (Dual Wield Specialization, Nerves of Cold Steel). A strike off the
	// physical school has the latter here alone, DamageMultiplier would count it twice.
	TotalPctMultiplier float64
	// its hits are whole strikes: StrikeDamage rolled the base with the hand's TOTAL_PCT inside
	wholeStrike bool
	// units an area effect hits, set by the cast: past 10 the server cuts each hit to damage × 10 / units
	// in whole numbers, after the done and taken percents (Spell::DoAllEffectOnLaunchTarget). Only a
	// player's: its pets, totems and traps aren't cut.
	AoECapUnits int

	// what the target's flat healing taken is multiplied by on this spell's heals, where the server's
	// heal isn't this spell with its declared coefficient: Prayer of Mending heals as 33110. See
	// flatHealingTaken.
	HealingTakenCoefficient float64

	// the spell's threat mods (SPELLMOD_THREAT), on its damage and healing threat; 0 means no threat at all
	ThreatMultiplier float64
	threat           spellThreat

	// the declared SP coefficients before SpellConfig.Mods: direct, dot tick, hot tick
	unmoddedSP [3]float64

	initialBonusHitRating           float64
	initialBonusCritRating          float64
	initialBonusSpellPower          float64
	initialDamageMultiplier         float64
	initialDamageMultiplierAdditive float64
	initialCritMultiplier           float64
	initialThreatMultiplier         float64
	// Note that bonus expertise and armor pen are static, so we don't bother resetting them.

	resultCache  SpellResult
	spareResults []*SpellResult // every spare NewResult made, see spareResult
	freeResults  []*SpellResult // the spares not in use

	dots   DotArray
	aoeDot *Dot

	shields    ShieldArray
	selfShield *Shield

	// Per-target auras that are related to this spell, usually buffs or debuffs applied by the spell.
	RelatedAuras []AuraArray

	serverSpell *serverdata.Spell
	// the other server spell a damage effect is read from (a trap's explosion, a channel's bolt, a cast's dummy)
	damageSpell     *serverdata.Spell
	serverDerived   serverDerived
	serverConflicts []ServerConflict
	timing          castTiming

	// set by the cost constructors: the static talent percent and flat mods, and the server's units per sim unit
	// of the resource (rage is stored in tenths)
	costStaticPct  float64
	costStaticFlat float64
	costScale      float64
	costCache      costCache

	// SpellConfig.Direct, with the server's values where RegisterSpell found a conflict, then its Mods
	Direct SpellEffect
}

// schoolIndex picks the first school of a mix, in stats.SchoolIndex order.
func schoolIndex(school SpellSchool) stats.SchoolIndex {
	switch {
	case school.Matches(SpellSchoolPhysical):
		return stats.SchoolIndexPhysical
	case school.Matches(SpellSchoolArcane):
		return stats.SchoolIndexArcane
	case school.Matches(SpellSchoolFire):
		return stats.SchoolIndexFire
	case school.Matches(SpellSchoolFrost):
		return stats.SchoolIndexFrost
	case school.Matches(SpellSchoolHoly):
		return stats.SchoolIndexHoly
	case school.Matches(SpellSchoolNature):
		return stats.SchoolIndexNature
	case school.Matches(SpellSchoolShadow):
		return stats.SchoolIndexShadow
	}
	return stats.SchoolIndexNone
}

func (unit *Unit) OnSpellRegistered(handler SpellRegisteredHandler) {
	for _, spell := range unit.Spellbook {
		handler(spell)
	}
	unit.spellRegistrationHandlers = append(unit.spellRegistrationHandlers, handler)
}

// Registers a new spell to the unit. Returns the newly created spell.
func (unit *Unit) RegisterSpell(config SpellConfig) *Spell {
	if len(unit.Spellbook) > 100 {
		panic(fmt.Sprintf("Over 100 registered spells when registering %s! There is probably a spell being registered every iteration.", config.ActionID))
	}

	// Default the other damage multiplier to 1 if only one or the other is set.
	if config.DamageMultiplier != 0 && config.DamageMultiplierAdditive == 0 {
		config.DamageMultiplierAdditive = 1
	} else if config.DamageMultiplierAdditive != 0 && config.DamageMultiplier == 0 {
		config.DamageMultiplier = 1
	}

	if (config.DamageMultiplier != 0 || config.ThreatMultiplier != 0) && config.ProcMask == ProcMaskUnknown {
		panic("ProcMask for spell " + config.ActionID.String() + " not set")
	}

	if (config.DamageMultiplier != 0 || config.ThreatMultiplier != 0) && config.SpellSchool == SpellSchoolNone {
		panic("SpellSchool for spell " + config.ActionID.String() + " not set")
	}

	if config.FlatThreatBonus != 0 {
		panic("FlatThreatBonus for spell " + config.ActionID.String() + ": the server data gives the cast's threat bonus")
	}

	if config.Cast.CD.Timer != nil && config.Cast.CD.Duration == 0 {
		panic("Cast.CD w/o Duration specified for spell " + config.ActionID.String())
	}

	if config.Cast.SharedCD.Timer != nil && config.Cast.SharedCD.Duration == 0 {
		panic("Cast.SharedCD w/o Duration specified for spell " + config.ActionID.String())
	}

	if config.Cast.CastTime == nil {
		config.Cast.CastTime = func(spell *Spell) time.Duration {
			return spell.timing.castTime(spell.Unit, spell.DefaultCast.CastTime, spell)
		}
	}

	spell := &Spell{
		ActionID:     config.ActionID,
		Unit:         unit,
		SpellSchool:  config.SpellSchool,
		ProcMask:     config.ProcMask,
		Flags:        config.Flags,
		MissileSpeed: config.MissileSpeed,

		DefaultCast:        config.Cast.DefaultCast,
		CD:                 config.Cast.CD,
		SharedCD:           config.Cast.SharedCD,
		ExtraCastCondition: config.ExtraCastCondition,

		castTimeFn: config.Cast.CastTime,

		ApplyEffects: config.ApplyEffects,
		Direct:       config.Direct,

		expectedInitialDamageInternal: config.ExpectedInitialDamage,
		expectedTickDamageInternal:    config.ExpectedTickDamage,

		BonusHitRating:           config.BonusHitRating,
		BonusCritRating:          config.BonusCritRating,
		BonusSpellPower:          config.BonusSpellPower,
		BonusExpertiseRating:     config.BonusExpertiseRating,
		BonusArmorPenRating:      config.BonusArmorPenRating,
		CastTimeMultiplier:       1,
		CostMultiplier:           1,
		DamageMultiplier:         config.DamageMultiplier,
		DamageMultiplierAdditive: config.DamageMultiplierAdditive,
		CritMultiplier:           config.CritMultiplier,
		TotalPctMultiplier:       TernaryFloat64(config.TotalPctMultiplier == 0, 1, config.TotalPctMultiplier),

		ThreatMultiplier: config.ThreatMultiplier,

		HealingTakenCoefficient: config.HealingTakenCoefficient,

		splitSpellMetrics: make([][]SpellMetrics, max(1, config.MetricSplits)),

		RelatedAuras: config.RelatedAuras,
	}

	spell.SchoolIndex = schoolIndex(spell.SpellSchool)

	// newXXXCost() all update spell.DefaultCast.Cost
	if config.ManaCost.BaseCost != 0 || config.ManaCost.FlatCost != 0 {
		spell.Cost = newManaCost(spell, config.ManaCost)
	} else if config.EnergyCost.Cost != 0 {
		spell.Cost = newEnergyCost(spell, config.EnergyCost)
	} else if config.RageCost.Cost != 0 {
		spell.Cost = newRageCost(spell, config.RageCost)
	} else if config.RuneCost.BloodRuneCost != 0 || config.RuneCost.FrostRuneCost != 0 || config.RuneCost.UnholyRuneCost != 0 || config.RuneCost.RunicPowerCost != 0 || config.RuneCost.RunicPowerGain != 0 {
		spell.Cost = newRuneCost(spell, config.RuneCost)
	} else if config.FocusCost.Cost != 0 {
		spell.Cost = newFocusCost(spell, config.FocusCost)
	}

	// before the dots, which read Channeled and copy Tick, and before the cast function is picked
	spell.applyServerData(&config)
	spell.setThreatFromServer(config.ThreatSpellID, config.NoThreatBonus)
	spell.applyMods(&config)

	spell.createDots(config.Dot, false)
	spell.createDots(config.Hot, true)
	spell.createShields(config.Shield)

	var emptyCast Cast

	if spell.DefaultCast == emptyCast && spell.Cost != nil {
		panic("Empty DefaultCast with a cost for spell " + config.ActionID.String())
	}

	if spell.DefaultCast.GCD == 0 && spell.DefaultCast.CastTime == 0 {
		config.Cast.IgnoreHaste = true
	}
	spell.timing = newCastTiming(spell, config.Cast.IgnoreHaste)

	if spell.DefaultCast == emptyCast {
		if config.ExtraCastCondition == nil && config.Cast.CD.Timer == nil && config.Cast.SharedCD.Timer == nil {
			spell.castFn = spell.makeCastFuncAutosOrProcs()
		} else {
			spell.castFn = spell.makeCastFuncSimple()
		}
	} else {
		spell.castFn = spell.makeCastFunc(config.Cast)
	}

	if spell.ApplyEffects == nil {
		spell.ApplyEffects = func(*Simulation, *Unit, *Spell) {}
	}

	unit.Spellbook = append(unit.Spellbook, spell)

	for _, handler := range unit.spellRegistrationHandlers {
		handler(spell)
	}

	if unit.Env != nil && unit.Env.IsFinalized() {
		spell.finalize()
	}

	return spell
}

// Returns the first registered spell with the given ID, or nil if there are none.
func (unit *Unit) GetSpell(actionID ActionID) *Spell {
	for _, spell := range unit.Spellbook {
		if spell.ActionID.SameAction(actionID) {
			return spell
		}
	}
	return nil
}

// Retrieves an existing spell with the same ID as the config uses, or registers it if there is none.
func (unit *Unit) GetOrRegisterSpell(config SpellConfig) *Spell {
	registered := unit.GetSpell(config.ActionID)
	if registered == nil {
		return unit.RegisterSpell(config)
	} else {
		return registered
	}
}

func (spell *Spell) Dot(target *Unit) *Dot {
	return spell.dots.Get(target)
}
func (spell *Spell) CurDot() *Dot {
	return spell.dots.Get(spell.Unit.CurrentTarget)
}
func (spell *Spell) AOEDot() *Dot {
	return spell.aoeDot
}
func (spell *Spell) Hot(target *Unit) *Dot {
	return spell.dots.Get(target)
}
func (spell *Spell) CurHot() *Dot {
	return spell.dots.Get(spell.Unit.CurrentTarget)
}
func (spell *Spell) AOEHot() *Dot {
	return spell.aoeDot
}
func (spell *Spell) SelfHot() *Dot {
	return spell.aoeDot
}
func (spell *Spell) Shield(target *Unit) *Shield {
	return spell.shields.Get(target)
}
func (spell *Spell) SelfShield() *Shield {
	return spell.selfShield
}

// Metrics for the current iteration
func (spell *Spell) CurDamagePerCast() float64 {
	if spell.SpellMetrics[0].Casts == 0 {
		return 0
	} else {
		casts := int32(0)
		damage := 0.0
		for _, opponent := range spell.Unit.GetOpponents() {
			casts += spell.SpellMetrics[opponent.UnitIndex].Casts
			damage += spell.SpellMetrics[opponent.UnitIndex].TotalDamage
		}
		return damage / float64(casts)
	}
}

// Current casts per minute
func (spell *Spell) CurCPM(sim *Simulation) float64 {
	if sim.CurrentTime <= 0 {
		return 0
	}
	casts := float64(spell.casts)
	minutes := float64(sim.CurrentTime) / float64(time.Minute)
	return casts / minutes
}

func (spell *Spell) finalize() {
	// Assert that user doesn't set dynamic fields during static initialization.
	if spell.CastTimeMultiplier != 1 {
		panic(spell.ActionID.String() + " has non-default CastTimeMultiplier during finalize!")
	}
	if spell.CostMultiplier != 1 || spell.CostFlat != 0 {
		panic(spell.ActionID.String() + " has non-default CostMultiplier or CostFlat during finalize!")
	}
	spell.initialBonusHitRating = spell.BonusHitRating
	spell.initialBonusCritRating = spell.BonusCritRating
	spell.initialBonusSpellPower = spell.BonusSpellPower
	spell.initialDamageMultiplier = spell.DamageMultiplier
	spell.initialDamageMultiplierAdditive = spell.DamageMultiplierAdditive
	spell.initialCritMultiplier = spell.CritMultiplier
	spell.initialThreatMultiplier = spell.ThreatMultiplier

	if len(spell.splitSpellMetrics) > 1 && spell.ActionID.Tag != 0 {
		panic(spell.ActionID.String() + " has split metrics and a non-zero tag, can only have one!")
	}
	for i := range spell.splitSpellMetrics {
		spell.splitSpellMetrics[i] = make([]SpellMetrics, len(spell.Unit.Env.AllUnits))
	}
	spell.SpellMetrics = spell.splitSpellMetrics[0]
}

func (spell *Spell) reset(_ *Simulation) {
	for _, metrics := range spell.splitSpellMetrics {
		clear(metrics)
	}
	spell.casts = 0
	spell.resetResults()

	// Reset dynamic effects.
	spell.BonusHitRating = spell.initialBonusHitRating
	spell.BonusCritRating = spell.initialBonusCritRating
	spell.BonusSpellPower = spell.initialBonusSpellPower
	spell.CastTimeMultiplier = 1
	spell.CostMultiplier = 1
	spell.CostFlat = 0
	spell.DamageMultiplier = spell.initialDamageMultiplier
	spell.DamageMultiplierAdditive = spell.initialDamageMultiplierAdditive
	spell.CritMultiplier = spell.initialCritMultiplier
	spell.ThreatMultiplier = spell.initialThreatMultiplier
}

func (spell *Spell) SetMetricsSplit(splitIdx int32) {
	spell.SpellMetrics = spell.splitSpellMetrics[splitIdx]
	spell.ActionID.Tag = splitIdx
}

func (spell *Spell) doneIteration() {
	if spell.Flags.Matches(SpellFlagNoMetrics) {
		return
	}

	if len(spell.splitSpellMetrics) == 1 {
		spell.Unit.Metrics.addSpellMetrics(spell, spell.ActionID, spell.SpellMetrics)
	} else {
		for i, spellMetrics := range spell.splitSpellMetrics {
			spell.Unit.Metrics.addSpellMetrics(spell, spell.ActionID.WithTag(int32(i)), spellMetrics)
		}
	}
}

func (spell *Spell) HealthMetrics(target *Unit) *ResourceMetrics {
	if spell.healthMetrics == nil {
		spell.healthMetrics = make([]*ResourceMetrics, len(spell.Unit.AttackTables))
	}
	if spell.healthMetrics[target.UnitIndex] == nil {
		spell.healthMetrics[target.UnitIndex] = target.NewHealthMetrics(spell.ActionID)
	}
	return spell.healthMetrics[target.UnitIndex]
}

func (spell *Spell) ReadyAt() time.Duration {
	return BothTimersReadyAt(spell.CD.Timer, spell.SharedCD.Timer)
}

func (spell *Spell) IsReady(sim *Simulation) bool {
	if spell == nil {
		return false
	}
	return BothTimersReady(spell.CD.Timer, spell.SharedCD.Timer, sim)
}

func (spell *Spell) TimeToReady(sim *Simulation) time.Duration {
	return MaxTimeToReady(spell.CD.Timer, spell.SharedCD.Timer, sim)
}

// Returns whether a call to Cast() would be successful, without actually
// doing a cast.
func (spell *Spell) CanCast(sim *Simulation, target *Unit) bool {
	if spell == nil {
		return false
	}

	if spell.dealsDamageToAFriend(target) {
		return false
	}

	if spell.ExtraCastCondition != nil && !spell.ExtraCastCondition(sim, target) {
		//if sim.Log != nil {
		//	sim.Log("Cant cast because of extra condition")
		//}
		return false
	}

	if spell.castBlocked(sim) {
		return false
	}

	if spell.Cost != nil {
		// temp hack
		spell.CurCast.Cost = spell.DefaultCast.Cost
		if !spell.Cost.MeetsRequirement(sim, spell) {
			//if sim.Log != nil {
			//	sim.Log("Cant cast because of resource cost")
			//}
			return false
		}
	}

	return true
}

// A hardcast or channel, the GCD or a cooldown: CanCast fails on any of them whatever the
// extra condition or the cost says.
func (spell *Spell) castBlocked(sim *Simulation) bool {
	return spell.Unit.Hardcast.Expires > sim.CurrentTime ||
		(spell.DefaultCast.GCD > 0 && !spell.Unit.GCD.IsReady(sim)) ||
		!BothTimersReady(spell.CD.Timer, spell.SharedCD.Timer, sim)
}

func (spell *Spell) Cast(sim *Simulation, target *Unit) bool {
	if target == nil {
		target = spell.Unit.CurrentTarget
	}
	if spell.dealsDamageToAFriend(target) {
		return false
	}
	return spell.castFn(sim, target)
}

// dealsDamageToAFriend is a damaging cast at another friendly unit, which the server refuses
// (SPELL_FAILED_BAD_TARGETS) and whose enemy-only auras and dots would find nothing there. A healer's current
// target is a friendly dummy, so its rotation or an on-use item can reach this. Heals, helpful spells, casts
// at oneself and area spells, which ignore the target they are cast at, pass. Only a spell with a damaging proc
// mask or an on-use item counts: the empty mask also covers imbue heals.
func (spell *Spell) dealsDamageToAFriend(target *Unit) bool {
	if target == nil || target == spell.Unit || spell.Unit.IsOpponent(target) || spell.DamageMultiplier == 0 ||
		spell.Flags.Matches(SpellFlagHelpful) || spell.ProcMask.Matches(ProcMaskSpellHealing) ||
		!(spell.ProcMask.Matches(ProcMaskDirect) || spell.Flags.Matches(SpellFlagMCD)) {
		return false
	}
	ss := spell.ServerSpell()
	return ss == nil || ss.Flags&serverdata.FlagTargetsArea == 0
}

// Skips the actual cast and applies spell effects immediately.
func (spell *Spell) SkipCastAndApplyEffects(sim *Simulation, target *Unit) {
	if sim.Log != nil && !spell.Flags.Matches(SpellFlagNoLogs) {
		spell.Unit.Log(sim, "Casting %s (Cost = %0.03f, Cast Time = %s)",
			spell.ActionID, spell.DefaultCast.Cost, time.Duration(0))
		spell.Unit.Log(sim, "Completed cast %s", spell.ActionID)
	}
	spell.applyEffects(sim, target)
}

func (spell *Spell) applyEffects(sim *Simulation, target *Unit) {
	spell.SpellMetrics[target.UnitIndex].Casts++
	spell.casts++

	threatHits := spell.openThreatCast(sim)
	spell.ApplyEffects(sim, target, spell)
	spell.closeThreatCast(sim, threatHits)
}

func (spell *Spell) ApplyAOEThreatIgnoreMultipliers(threatAmount float64) {
	numTargets := spell.Unit.Env.GetNumTargets()
	for i := int32(0); i < numTargets; i++ {
		spell.SpellMetrics[i].TotalThreat += threatAmount
	}
}
func (spell *Spell) ApplyAOEThreat(threatAmount float64) {
	spell.ApplyAOEThreatIgnoreMultipliers(threatAmount * spell.Unit.PseudoStats.ThreatMultiplier)
}

func (spell *Spell) finalizeExpectedDamage(result *SpellResult) {
	if !spell.SpellSchool.Matches(SpellSchoolPhysical) && !spell.Flags.Matches(SpellFlagIgnoreResists) && spell.canBeResisted(result.Target) {
		result.Damage /= result.ResistanceMultiplier
		result.Damage *= AverageMagicPartialResistMultiplier
		result.ResistanceMultiplier = AverageMagicPartialResistMultiplier
	}
	spell.DisposeResult(result)
}
func (spell *Spell) ExpectedInitialDamage(sim *Simulation, target *Unit) float64 {
	result := spell.expectedInitialDamageInternal(sim, target, spell, false)
	spell.finalizeExpectedDamage(result)
	return result.Damage
}
func (spell *Spell) ExpectedTickDamage(sim *Simulation, target *Unit) float64 {
	result := spell.expectedTickDamageInternal(sim, target, spell, false)
	spell.finalizeExpectedDamage(result)
	return result.Damage
}
func (spell *Spell) ExpectedTickDamageFromCurrentSnapshot(sim *Simulation, target *Unit) float64 {
	result := spell.expectedTickDamageInternal(sim, target, spell, true)
	spell.finalizeExpectedDamage(result)
	return result.Damage
}

// EffectiveCastTime is how long the spell ties the unit up: its cast or its GCD, whichever is longer.
// Neither is rounded to the server tick, which only the cast itself knows how to do (it needs the
// time the cast starts).
func (spell *Spell) EffectiveCastTime() time.Duration {
	return max(spell.timing.gcd(spell.Unit, spell.DefaultCast.GCD), spell.CastTime())
}

// Time until the cast is finished (ignoring GCD). It leaves out the rounding up to the server tick
// that makeCastFunc does, which needs the time the cast starts.
func (spell *Spell) CastTime() time.Duration {
	return spell.castTimeFn(spell)
}

// defaultCombatReach is the reach of a player (Player::SetObjectScale) and of a pet (Creature::SetObjectScale's
// IsPet), which WorldObject::GetDistance takes off the distance to the target.
const defaultCombatReach = 1.5

// TravelTime is Spell::AddUnitTarget's missile delay: the distance less the caster's reach, at least 5 yards,
// in whole ms.
func (spell *Spell) TravelTime() time.Duration {
	if spell.MissileSpeed == 0 {
		return 0
	}
	distance := max(spell.Unit.DistanceFromTarget-spell.Unit.combatReach(), 5)
	return time.Duration(math.Floor(distance/spell.MissileSpeed*1000)) * time.Millisecond
}

// combatReach grows with the unit's scale: Unit::RecalculateObjectScale adds the scale auras' percents to the
// native 1, so under Bloodlust a player's reach is 1.95 and its missiles land as from 0.45 yd closer.
func (unit *Unit) combatReach() float64 {
	if unit.setCombatReach != 0 {
		return unit.setCombatReach
	}
	base := unit.BaseCombatReach
	if base == 0 {
		base = defaultCombatReach
	}
	return base * (1 + unit.PseudoStats.ScaleBonus)
}

// SetCombatReach is a script writing UNIT_FIELD_COMBATREACH, which holds until the unit's scale next changes.
func (unit *Unit) SetCombatReach(reach float64) {
	unit.setCombatReach = reach
}

// AddScaleBonus adds a SPELL_AURA_MOD_SCALE percent, 0.3 for 30%. The new scale rewrites the reach
// (Player::SetObjectScale, Creature::SetObjectScale), over whatever a script set.
func (unit *Unit) AddScaleBonus(bonus float64) {
	unit.PseudoStats.ScaleBonus += bonus
	unit.setCombatReach = 0
}

// Handles computing the cost of spells and checking whether the Unit
// meets them.
type SpellCost interface {
	// Whether the Unit associated with the spell meets the resource cost
	// requirements to cast the spell.
	MeetsRequirement(*Simulation, *Spell) bool

	// Returns a message for when the cast fails due to lack of resources.
	CostFailureReason(*Simulation, *Spell) string

	// Subtracts the resources used from a cast from the Unit.
	SpendCost(*Simulation, *Spell)

	// Space for handling refund mechanics. Not all spells provide refunds.
	IssueRefund(*Simulation, *Spell)
}

func (spell *Spell) IssueRefund(sim *Simulation) {
	spell.Cost.IssueRefund(sim, spell)
}

// ServerSpell is the spell's server data, looked up by SpellID when it was registered. Nil for a spell
// with no entry, one that opts out with SpellFlagNoServerData, or one a ServerSpellID entry covers.
func (spell *Spell) ServerSpell() *serverdata.Spell {
	if spell.Flags.Matches(SpellFlagNoServerData) {
		return nil
	}
	return spell.serverSpell
}

func (spell *Spell) CastsHarmfulMagic() bool {
	if sd := spell.ServerSpell(); sd != nil {
		return sd.DmgClass == serverdata.DmgClassMagic && sd.Flags&serverdata.FlagPositive == 0
	}
	return !spell.Flags.Matches(SpellFlagHelpful) && spell.ProcMask.Matches(ProcMaskSpellOrProc)
}

// ServerConflicts lists what the spell declared that its server data rules out, and the server flags an
// entry turned down.
func (spell *Spell) ServerConflicts() []ServerConflict {
	return spell.serverConflicts
}

// ServerField is a value RegisterSpell checks against the spell's server data.
type ServerField uint8

const (
	ServerCastTime          ServerField = iota + 1 // DefaultCast.CastTime against CastMs
	ServerGCD                                      // DefaultCast.GCD against GCDMs, 0 outside category 133
	ServerCD                                       // CD.Duration against the spell's own cooldown
	ServerSharedCD                                 // SharedCD.Duration against its category's cooldown
	ServerBinary                                   // SpellFlagBinary
	ServerNoActiveDefense                          // SpellFlagNoActiveDefense
	ServerCompletelyBlocked                        // SpellFlagCompletelyBlocked
	ServerChanneled                                // SpellFlagChanneled
	// The SpellID is another spell on the server (Sim is the id, Server the right one), so none of its
	// data applies. Only an entry sets it, with KeepSim.
	ServerSpellID
	// SpellSchool against SchoolMask, both as SpellSchool bits. A spell with no school on either side
	// deals nothing, so isn't checked.
	ServerSchool

	// The fields from here on hold their values in SimFloat and ServerFloat.

	ServerMissileSpeed // MissileSpeed against Speed, yards per second
	// SpellConfig.Direct against its effect: the level 80 range (Min, Max), the coefficients and the
	// weapon percent
	ServerMin
	ServerMax
	ServerSP
	ServerAP
	ServerWeaponPct
	// the same for DotConfig.Tick, of the spell's Dot or Hot
	ServerTickMin
	ServerTickMax
	ServerTickSP
	ServerTickAP
	ServerTickWeaponPct
)

var serverFieldNames = [...]string{
	ServerCastTime:          "CastTime",
	ServerGCD:               "GCD",
	ServerCD:                "CD",
	ServerSharedCD:          "SharedCD",
	ServerBinary:            "Binary",
	ServerNoActiveDefense:   "NoActiveDefense",
	ServerCompletelyBlocked: "CompletelyBlocked",
	ServerChanneled:         "Channeled",
	ServerSpellID:           "SpellID",
	ServerSchool:            "School",
	ServerMissileSpeed:      "MissileSpeed",
	ServerMin:               "Min",
	ServerMax:               "Max",
	ServerSP:                "SP",
	ServerAP:                "AP",
	ServerWeaponPct:         "WeaponPct",
	ServerTickMin:           "TickMin",
	ServerTickMax:           "TickMax",
	ServerTickSP:            "TickSP",
	ServerTickAP:            "TickAP",
	ServerTickWeaponPct:     "TickWeaponPct",
}

// IsFloat reports whether the field's conflicts hold their values in SimFloat and ServerFloat.
func (f ServerField) IsFloat() bool {
	return f >= ServerMissileSpeed
}

func (f ServerField) String() string {
	if int(f) < len(serverFieldNames) && serverFieldNames[f] != "" {
		return serverFieldNames[f]
	}
	return fmt.Sprintf("ServerField(%d)", f)
}

// ServerConflict is a value a spell declares that its server data rules out, or a server flag an entry
// turns down. Timings are in ms, flags 0 or 1. A timing talents, glyphs, set bonuses or items can reach
// isn't one. A value the spell leaves undeclared (0) where the server has one is.
type ServerConflict struct {
	Spell  ActionID
	Field  ServerField
	Sim    int64
	Server int64
	// the values of a field that IsFloat, Sim and Server staying 0
	SimFloat    float64
	ServerFloat float64

	// the entry that covers it; without one, the server's value replaced the sim's
	Allowed *ServerConflictAllowance
}

func (c ServerConflict) String() string {
	if c.Field.IsFloat() {
		return fmt.Sprintf("%s %s: sim %v, server %v", c.Spell, c.Field, c.SimFloat, c.ServerFloat)
	}
	return fmt.Sprintf("%s %s: sim %d, server %d", c.Spell, c.Field, c.Sim, c.Server)
}

// ServerConflictAllowance acknowledges one conflict. With KeepSim the spell keeps its own value, since it
// models what the spell's server data can't show: a pet's AI, how often a raid member casts an external
// buff, an item's cooldown, the triggered spell behind a dummy cast. Without it the server's value
// applies, and the entry stands for a declaration its class still has to fix.
type ServerConflictAllowance struct {
	Spell       ActionID
	Field       ServerField
	Sim         int64
	Server      int64
	SimFloat    float64 // for a field that IsFloat, as in ServerConflict
	ServerFloat float64
	KeepSim     bool
	Why         string
}

type serverConflictKey struct {
	spell ActionID
	field ServerField
}

var serverAllowances = map[serverConflictKey]*ServerConflictAllowance{}

// AllowServerConflicts registers entries from an init function. An entry covers its spell and field
// whatever the values are, so a build the presets don't show still keeps what the entry decides.
// Only from init: sims read the entries without a lock.
func AllowServerConflicts(entries ...ServerConflictAllowance) {
	for i := range entries {
		e := &entries[i]
		key := serverConflictKey{e.Spell, e.Field}
		if _, ok := serverAllowances[key]; ok {
			panic(fmt.Sprintf("two server conflict entries for %s %s", e.Spell, e.Field))
		}
		serverAllowances[key] = e
	}
}

// ServerConflictAllowances lists every registered entry, sorted by spell and field.
func ServerConflictAllowances() []*ServerConflictAllowance {
	all := make([]*ServerConflictAllowance, 0, len(serverAllowances))
	for _, e := range serverAllowances {
		all = append(all, e)
	}
	sort.Slice(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if a.Spell != b.Spell {
			return a.Spell.String() < b.Spell.String()
		}
		return a.Field < b.Field
	})
	return all
}

// findServerAllowance falls back to the untagged spell's entry, since tags often count raid slots.
func findServerAllowance(spell ActionID, field ServerField) *ServerConflictAllowance {
	if e, ok := serverAllowances[serverConflictKey{spell, field}]; ok {
		return e
	}
	spell.Tag = 0
	return serverAllowances[serverConflictKey{spell, field}]
}

// SPELL_ATTR0_CU_DIRECT_DAMAGE, SPELL_ATTR4_NO_CAST_LOG and SPELL_ATTR7_NO_ATTACK_DODGE/PARRY (SpellInfo.h,
// SharedDefines.h)
const (
	attrCuDirectDamage = 0x00000100
	attr4NoCastLog     = 0x00000001
	attr7NoAttackDodge = 0x00800000
	attr7NoAttackParry = 0x01000000
)

// the StartRecoveryCategory nearly every spell with a GCD shares
const gcdCategoryShared = 133

// applyServerData swaps what the spell declares for its server data: the numbers of its damage and
// healing, its school and missile speed, the flags its hit and resist rolls read, and for a spell the sim
// casts itself, its cast time, GCD and cooldowns.
func (spell *Spell) applyServerData(config *SpellConfig) {
	cast := &config.Cast
	if spell.Flags.Matches(SpellFlagNoServerData) {
		return
	}
	var s *serverdata.Spell
	if spell.ActionID.SpellID != 0 {
		s = serverdata.SpellByID(spell.ActionID.SpellID)
	}
	if s != nil {
		if e := findServerAllowance(spell.ActionID, ServerSpellID); e != nil && e.KeepSim {
			spell.serverConflicts = append(spell.serverConflicts, ServerConflict{
				Spell: spell.ActionID, Field: ServerSpellID, Sim: int64(spell.ActionID.SpellID), Server: e.Server, Allowed: e,
			})
			s = nil
		}
	}

	// all before the early returns for triggered spells, which deal most procs' damage
	spell.checkEffect(&spell.Direct, s, directEffectFields)
	spell.checkEffect(&config.Dot.Tick, s, tickEffectFields)
	spell.checkEffect(&config.Hot.Tick, s, tickEffectFields)
	if s == nil {
		return
	}
	spell.serverSpell = s
	for _, id := range [...]int32{spell.Direct.FromSpellID, config.Dot.Tick.FromSpellID} {
		if id != 0 && id != s.ID {
			spell.damageSpell = serverdata.SpellByID(id)
			break
		}
	}
	spell.syncServerSchool(s)
	spell.syncServerMissileSpeed(s)

	spell.syncServerFlag(ServerBinary, SpellFlagBinary, s.Flags&serverdata.FlagBinary != 0)
	spell.syncServerFlag(ServerNoActiveDefense, SpellFlagNoActiveDefense, s.Flags&serverdata.FlagNoActiveDefense != 0)
	// MeleeSpellHitResult only puts the block in the table without CU_DIRECT_DAMAGE
	spell.syncServerFlag(ServerCompletelyBlocked, SpellFlagCompletelyBlocked,
		s.Flags&serverdata.FlagCompletelyBlocked != 0 && s.AttributesCu&attrCuDirectDamage == 0)
	spell.syncServerFlag(ServerChanneled, SpellFlagChanneled, s.Flags&serverdata.FlagChanneled != 0)

	// Auras grant these too (Surprise Attacks), so the attributes only ever add them.
	if s.Flags&serverdata.FlagAlwaysHit != 0 {
		spell.Flags |= SpellFlagAlwaysHit
	}
	if s.Attributes[7]&attr7NoAttackDodge != 0 {
		spell.Flags |= SpellFlagCannotBeDodged
	}
	if s.Attributes[7]&attr7NoAttackParry != 0 {
		spell.Flags |= SpellFlagCannotBeParried
	}
	// CalcAbsorbResist never partially resists these. Not on physical spells: IgnoreResists would skip armor too.
	if s.Attributes[4]&attr4NoCastLog != 0 && !spell.SpellSchool.Matches(SpellSchoolPhysical) {
		spell.Flags |= SpellFlagIgnoreResists
	}

	// No cast, no GCD and no cooldown: the sim triggers it, and a triggered cast skips all three.
	var emptyCast Cast
	if spell.DefaultCast == emptyCast && cast.CD.Timer == nil && cast.SharedCD.Timer == nil {
		return
	}
	// Creatures get no GCD (Spell::TriggerGlobalCooldown), and their scripts time every cast, which the
	// encounter AIs model.
	if spell.Unit.Type == EnemyUnit {
		return
	}

	lo, hi := s.CastRange()
	spell.syncServerTiming(ServerCastTime, &spell.DefaultCast.CastTime, s.CastMs, lo, hi)
	// GlobalCooldownMgr keys the GCD by StartRecoveryCategory and the unit's one GCD is 133's. Any other
	// category only holds back its own spells (Spirit Strike's GCD has none), so counts as no GCD.
	gcdMs := int32(0)
	lo, hi = 0, 0
	if s.GCDCategory == gcdCategoryShared {
		gcdMs = s.GCDMs
		lo, hi = s.GCDRange()
	}
	spell.syncServerTiming(ServerGCD, &spell.DefaultCast.GCD, gcdMs, lo, hi)

	if own := s.OwnCooldownMs(); cast.CD.Timer != nil || own > 0 {
		lo, hi = s.CooldownRange(own, s.CooldownMs <= 0)
		if spell.syncServerTiming(ServerCD, &spell.CD.Duration, own, lo, hi) && spell.CD.Timer == nil {
			spell.CD.Timer = spell.Unit.NewTimer()
			cast.CD = spell.CD
		}
	}
	if cast.SharedCD.Timer != nil {
		lo, hi = s.CooldownRange(s.CategoryCooldownMs, true)
		spell.syncServerTiming(ServerSharedCD, &spell.SharedCD.Duration, s.CategoryCooldownMs, lo, hi)
	}
}

func (spell *Spell) syncServerSchool(s *serverdata.Spell) {
	server := SpellSchoolFromServerMask(s.SchoolMask)
	if spell.SpellSchool == SpellSchoolNone || server == SpellSchoolNone || spell.SpellSchool == server {
		return
	}
	if spell.recordServerConflict(ServerSchool, int64(spell.SpellSchool), int64(server)) {
		spell.SpellSchool = server
		spell.SchoolIndex = schoolIndex(server)
	}
}

func (spell *Spell) syncServerMissileSpeed(s *serverdata.Spell) {
	if float32(spell.MissileSpeed) == s.Speed {
		return
	}
	if server := serverFloat(s.Speed); spell.recordServerFloatConflict(ServerMissileSpeed, spell.MissileSpeed, server) {
		spell.MissileSpeed = server
	}
}

// syncServerFlag takes the server's flag. A flag the spell doesn't set is nothing it declared, so only
// one it sets and the server lacks is a conflict, unless a KeepSim entry turns the server's flag down:
// a dummy cast whose hit the server rolls on the triggered spell that does the damage.
func (spell *Spell) syncServerFlag(field ServerField, flag SpellFlag, server bool) {
	declared := spell.Flags.Matches(flag)
	if declared == server {
		return
	}
	if !declared {
		if e := findServerAllowance(spell.ActionID, field); e != nil && e.KeepSim {
			spell.serverConflicts = append(spell.serverConflicts, ServerConflict{
				Spell: spell.ActionID, Field: field, Sim: 0, Server: 1, Allowed: e,
			})
			return
		}
		spell.Flags |= flag
		return
	}
	if spell.recordServerConflict(field, 1, 0) {
		spell.Flags &^= flag
	}
}

// syncServerTiming takes the server's value when the declared one is outside what the modifiers can
// reach, and reports whether it did.
func (spell *Spell) syncServerTiming(field ServerField, value *time.Duration, serverMs, lo, hi int32) bool {
	ms := float64(*value) / float64(time.Millisecond)
	// 1 ms for the server's float math
	if ms >= float64(lo)-1 && ms <= float64(hi)+1 {
		return false
	}
	if !spell.recordServerConflict(field, int64(math.Round(ms)), int64(serverMs)) {
		return false
	}
	*value = time.Duration(serverMs) * time.Millisecond
	return true
}

// recordServerConflict reports whether the server's value applies.
func (spell *Spell) recordServerConflict(field ServerField, sim, server int64) bool {
	return spell.addServerConflict(ServerConflict{Field: field, Sim: sim, Server: server})
}

func (spell *Spell) recordServerFloatConflict(field ServerField, sim, server float64) bool {
	return spell.addServerConflict(ServerConflict{Field: field, SimFloat: sim, ServerFloat: server})
}

func (spell *Spell) addServerConflict(c ServerConflict) bool {
	c.Spell = spell.ActionID
	c.Allowed = findServerAllowance(spell.ActionID, c.Field)
	spell.serverConflicts = append(spell.serverConflicts, c)
	return c.Allowed == nil || !c.Allowed.KeepSim
}
