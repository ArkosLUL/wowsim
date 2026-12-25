package deathknight

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

var RuneStrikeActionID = core.ActionID{SpellID: 56815}

// Spell::EffectWeaponDmg adds Rune Strike's 15% of attack power after the weapon percent, scaled by the
// hand's TOTAL_PCT like a fixed bonus.
var runeStrikeEffect = core.SpellEffect{Effect: 0, WeaponPct: 1.5, AP: 0.15}

func (dk *Deathknight) threatOfThassarianRuneStrikeProcMask(isMH bool) core.ProcMask {
	if isMH {
		return core.ProcMaskMeleeMHSpecial | core.ProcMaskMeleeMHAuto
	} else {
		return core.ProcMaskMeleeOHSpecial | core.ProcMaskMeleeOHAuto
	}
}

func (dk *Deathknight) newRuneStrikeSpell(isMH bool) *core.Spell {
	runeStrikeGlyphCritBonus := core.TernaryFloat64(dk.HasMajorGlyph(proto.DeathknightMajorGlyph_GlyphOfRuneStrike), 10.0, 0.0)

	conf := core.SpellConfig{
		ActionID:    RuneStrikeActionID.WithTag(core.TernaryInt32(isMH, 1, 2)),
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    dk.threatOfThassarianRuneStrikeProcMask(isMH),
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagIncludeTargetBonusDamage,

		RuneCost: core.RuneCostOptions{
			RunicPowerCost: 20,
			Refundable:     true,
		},
		Cast: core.CastConfig{
			IgnoreHaste: true,
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return dk.RuneStrikeAura.IsActive()
		},

		BonusCritRating:    (dk.annihilationCritBonus() + runeStrikeGlyphCritBonus) * core.CritRatingPerCritChance,
		TotalPctMultiplier: core.TernaryFloat64(isMH, 1, dk.nervesOfColdSteelBonus()),
		DamageMultiplier: core.TernaryFloat64(isMH, 1, dk.nervesOfColdSteelBonus()) *
			dk.darkrunedPlateRuneStrikeDamageBonus(),
		CritMultiplier:   dk.DefaultMeleeCritMultiplier(),
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			var baseDamage = 0.0
			var outcomeApplier core.OutcomeApplier

			if isMH {
				baseDamage = core.ApplyPct(spell.StrikeFixed(spell.Direct.Roll(sim), core.MainHand)+
					spell.MHStrikeDamage(sim, spell.MeleeAttackPower()), spell.Direct.WeaponPct) +
					spell.StrikeFixed(core.PowerBonus(spell.Direct.AP, spell.MeleeAttackPower()), core.MainHand)

				outcomeApplier = spell.OutcomeMeleeSpecialNoBlockDodgeParry
			} else {
				baseDamage = core.ApplyPct(spell.StrikeFixed(spell.Direct.Roll(sim), core.OffHand)+
					spell.OHStrikeDamage(sim, spell.MeleeAttackPower()), spell.Direct.WeaponPct) +
					spell.StrikeFixed(core.PowerBonus(spell.Direct.AP, spell.MeleeAttackPower()), core.OffHand)

				outcomeApplier = spell.OutcomeMeleeSpecialCritOnly
			}

			baseDamage *= dk.RoRTSBonus(target)
			// the class scripts are DoneTotalMod, which scales the flat creature-type bonus too
			baseDamage += spell.WeaponBonusForDonePct(target, dk.RoRTSBonus(target))
			result := spell.CalcDamage(sim, target, baseDamage, outcomeApplier)
			if isMH {
				spell.SpendRefundableCost(sim, result)
				dk.threatOfThassarianProc(sim, result, dk.RuneStrikeOh)
			}
			spell.DealDamage(sim, result)

			if isMH {
				if result.Damage > 0 && dk.Talents.Necrosis > 0 {
					dk.necrosisDamage(result.Damage, sim, target)
				}
				// 56817's charge only goes on a hit or crit (spell_proc's default hit mask), so a miss keeps the window
				if result.Landed() {
					dk.RuneStrikeAura.Deactivate(sim)
				}
				dk.RuneStrikeQueued = false
			}
		},
	}
	conf.Direct = runeStrikeEffect
	if !isMH { // only MH has cost & gcd
		conf.RuneCost = core.RuneCostOptions{}
		conf.Cast = core.CastConfig{}
		conf.ExtraCastCondition = nil
		// Threat of Thassarian's off-hand strike
		conf.Direct.FromSpellID = 66217
		conf.ThreatSpellID = 66217
	}

	return dk.RegisterSpell(conf)
}

func (dk *Deathknight) registerRuneStrikeSpell() {
	dk.RuneStrikeQueue = dk.RegisterSpell(core.SpellConfig{
		ActionID: RuneStrikeActionID.WithTag(0),
		Flags:    core.SpellFlagAPL,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			dk.RuneStrikeQueued = true
		},
		// Spell::prepare's CheckCast checks the window and the runic power before it queues the strike
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return !dk.RuneStrikeQueued && dk.RuneStrike.CanCast(sim, target)
		},
	})
	dk.RuneStrike = dk.newRuneStrikeSpell(true)
	dk.RuneStrikeOh = dk.newRuneStrikeSpell(false)

	// 56817, which 56815 needs as its caster aura: 10 s, one charge
	dk.RuneStrikeAura = dk.RegisterAura(core.Aura{
		Label:    "Rune Strike",
		ActionID: RuneStrikeActionID,
		Duration: 10 * time.Second,
	})

	// 56816 procs 56817 on the DK, a positive spell with no school: its level, 67, goes to his enemies as threat
	// no threat aura changes, booked on a row of its own that never gains anything
	procActionID := core.ActionID{SpellID: 56817}
	procThreat := dk.NewCastThreat(procActionID.SpellID)
	procMetrics := dk.NewRunicPowerMetrics(procActionID)

	core.MakePermanent(dk.GetOrRegisterAura(core.Aura{
		Label:    "Rune Strike Trigger",
		Duration: core.NeverExpires,
		OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Outcome.Matches(core.OutcomeDodge | core.OutcomeParry) {
				procThreat.Add(sim, procMetrics)
				dk.RuneStrikeAura.Activate(sim)
			}
		},
	}))
}

func (dk *Deathknight) registerDrwRuneStrikeSpell() {
	runeStrikeGlyphCritBonus := core.TernaryFloat64(dk.HasMajorGlyph(proto.DeathknightMajorGlyph_GlyphOfRuneStrike), 10.0, 0.0)

	dk.RuneWeapon.RuneStrike = dk.RuneWeapon.RegisterSpell(core.SpellConfig{
		ActionID:    RuneStrikeActionID.WithTag(1),
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagIncludeTargetBonusDamage,

		BonusCritRating:  (dk.annihilationCritBonus() + runeStrikeGlyphCritBonus) * core.CritRatingPerCritChance,
		DamageMultiplier: dk.darkrunedPlateRuneStrikeDamageBonus(),
		CritMultiplier:   dk.drwBonusCritMultiplier(0),
		ThreatMultiplier: 1,

		Direct: runeStrikeEffect,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			// Rage of Rivendare and Tundra Stalker scale the flat bonus too
			baseDamage := (core.ApplyPct(spell.Direct.Roll(sim)+dk.DrwWeaponDamage(sim, false), spell.Direct.WeaponPct) +
				core.PowerBonus(spell.Direct.AP, spell.MeleeAttackPower()) + dk.drwVersusAttackPowerBonus(spell, false)) *
				dk.RoRTSBonus(target)
			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialNoBlockDodgeParry)
		},
	})
}
