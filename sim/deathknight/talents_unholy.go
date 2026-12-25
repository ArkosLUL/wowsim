package deathknight

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

func (dk *Deathknight) ApplyUnholyTalents() {
	dk.PseudoStats.BaseDodge += 0.01 * float64(dk.Talents.Anticipation)
	// mod-spell-tweaks' spell_dbc rows for 48962/49567/49568: 2% a rank, where stock gives 1%
	dk.AddStat(stats.SpellHit, core.SpellHitRatingPerHitChance*2*float64(dk.Talents.Virulence))

	if dk.Talents.RavenousDead > 0 {
		dk.MultiplyStat(stats.Strength, 1.0+0.01*float64(dk.Talents.RavenousDead))
	}

	dk.applyNecrosis()
	dk.applyBloodCakedBlade()
	dk.applyUnholyBlight()
	dk.applyImpurity()
	dk.applyDesolation()
	dk.applyWanderingPlague()
	dk.applyEbonPlaguebringerOrCryptFever()
	dk.applyRageOfRivendare()
}

func (dk *Deathknight) viciousStrikesCritChanceBonus() float64 {
	return 3 * float64(dk.Talents.ViciousStrikes)
}

func (dk *Deathknight) applyRageOfRivendare() {
	if dk.Talents.RageOfRivendare == 0 {
		return
	}

	// 2 expertise a rank from mod-spell-tweaks' spell_dbc rows for 50117-50121, stock gives 1
	dk.AddStat(stats.Expertise, 2*float64(dk.Talents.RageOfRivendare)*core.ExpertisePerQuarterPercentReduction)

	bonus := 1.0 + 0.02*float64(dk.Talents.RageOfRivendare)
	dk.RoRTSBonus = func(target *core.Unit) float64 {
		// assume if external ebon plaguebringer is active, then another DK will always have Blood Plague up
		if dk.MakeTSRoRAssumptions && target.HasActiveAura("EbonPlaguebringer-1") {
			return bonus
		}

		return core.TernaryFloat64(target.HasActiveAuraWithTag("BloodPlague"), bonus, 1.0)
	}
}

func (dk *Deathknight) applyImpurity() {
	dk.bonusCoeffs.impurityBonusCoeff = 1.0 + float64(dk.Talents.Impurity)*0.04
}

func (dk *Deathknight) getImpurityBonus(spell *core.Spell) float64 {
	return spell.MeleeAttackPower() * dk.bonusCoeffs.impurityBonusCoeff
}

func (dk *Deathknight) applyWanderingPlague() {
	if dk.Talents.WanderingPlague == 0 {
		return
	}

	actionID := core.ActionID{SpellID: 50526}

	// this scales with damage taken modifiers, and very slightly with (shadow) damage dealt modifiers (~10%):
	// e.g. in blood presence, a frost fever tick for 1130 hits debuffed targets for 1146 (+1.5%), and non debuffed
	// targets for 1015 (-13%, +1.5%)

	dk.WanderingPlague = dk.Unit.RegisterSpell(core.SpellConfig{
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolShadow,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagIgnoreAttackerModifiers | core.SpellFlagNoOnDamageDealt,

		DamageMultiplier: []float64{0.0, 0.33, 0.66, 1.0}[dk.Talents.WanderingPlague],
		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			baseDamage := dk.LastDiseaseDamage * dk.bonusCoeffs.wanderingPlagueMultiplier
			spell.AoECapUnits = len(sim.Encounter.Targets)
			for _, aoeTarget := range sim.Encounter.TargetUnits {
				spell.CalcAndDealDamage(sim, aoeTarget, baseDamage, spell.OutcomeAlwaysHit)
			}
		},
	})
}

func (dk *Deathknight) applyNecrosis() {
	if dk.Talents.Necrosis == 0 {
		return
	}

	dk.NecrosisCoeff = 0.04 * float64(dk.Talents.Necrosis)
	dk.Necrosis = dk.Unit.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: 51460},
		SpellSchool:      core.SpellSchoolShadow,
		ProcMask:         core.ProcMaskEmpty,
		Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagIgnoreModifiers | core.SpellFlagNoOnDamageDealt,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
	})

	// Replace normal melee swing applier with one that also applies necrosis damage.
	// Doing it this way means you don't see necrosis dmg on the timeline but is faster.
	dk.AutoAttacks.MHConfig().ApplyEffects = dk.necrosisMHAuto
	dk.AutoAttacks.OHConfig().ApplyEffects = dk.necrosisOHAuto
}

func (dk *Deathknight) necrosisDamage(damage float64, sim *core.Simulation, target *core.Unit) {
	dk.Necrosis.SpellMetrics[target.UnitIndex].Casts++
	result := dk.Necrosis.CalcAndDealDamage(sim, target, damage*dk.NecrosisCoeff, dk.Necrosis.OutcomeAlwaysHit)
	// 51460 is NOT_A_PROC, so triggered or not it procs Blood Presence's heal
	dk.bloodPresenceHeal(sim, target, result.Damage)
}
func (dk *Deathknight) necrosisOHAuto(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
	baseDamage := spell.OHStrikeDamage(sim, spell.MeleeAttackPower())

	if result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWhite); result.Damage > 0 {
		dk.necrosisDamage(result.Damage, sim, target)
	}
}
func (dk *Deathknight) necrosisMHAuto(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
	baseDamage := spell.MHStrikeDamage(sim, spell.MeleeAttackPower())

	if result := spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeWhite); result.Damage > 0 {
		dk.necrosisDamage(result.Damage, sim, target)
	}
}

func (dk *Deathknight) applyBloodCakedBlade() {
	if dk.Talents.BloodCakedBlade == 0 {
		return
	}

	procChance := float64(dk.Talents.BloodCakedBlade) * 0.10
	bloodCakedBladeHitMh := dk.bloodCakedBladeHit(true)
	bloodCakedBladeHitOh := dk.bloodCakedBladeHit(false)

	dk.BloodCakedBladeAura = core.MakePermanent(dk.RegisterAura(core.Aura{
		Label: "Blood-Caked Blade",
		// ActionID: core.ActionID{SpellID: 49628}, // Hide from metrics
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage == 0 || !spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) || spell == dk.RuneStrikeOh {
				return
			}

			if sim.RandomFloat("Blood-Caked Blade Roll") < procChance {
				isMh := spell.ProcMask.Matches(core.ProcMaskMeleeMHAuto)
				if isMh {
					bloodCakedBladeHitMh.Cast(sim, result.Target)
				} else {
					bloodCakedBladeHitOh.Cast(sim, result.Target)
				}
			}
		},
	}))
}

// bloodCakedBladeHit is the strike a swing of either hand procs. 50463 lacks
// SPELL_ATTR3_REQUIRES_OFF_HAND_WEAPON, so the server always swings the main hand for it.
func (dk *Deathknight) bloodCakedBladeHit(isMh bool) *core.Spell {
	return dk.Unit.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 50463}.WithTag(core.TernaryInt32(isMh, 1, 2)),
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    core.ProcMaskProc,
		Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagMeleeMetrics,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		Direct: core.SpellEffect{Effect: 1, WeaponPct: 0.25},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			baseDamage := core.ApplyPct(spell.MHStrikeDamage(sim, spell.MeleeAttackPower()),
				spell.Direct.WeaponPct)
			// Spell::EffectWeaponDmg's 50% a disease
			baseDamage = core.ApplyPct(baseDamage, 1+0.5*dk.dkCountActiveDiseasesBcb(target))

			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialHit)
		},
	})
}

func (dk *Deathknight) applyEbonPlaguebringerOrCryptFever() {
	if dk.Talents.CryptFever == 0 {
		return
	}

	ebonPlaguebringerBonusCrit := core.CritRatingPerCritChance * float64(dk.Talents.EbonPlaguebringer)
	dk.AddStat(stats.MeleeCrit, ebonPlaguebringerBonusCrit)
	dk.AddStat(stats.SpellCrit, ebonPlaguebringerBonusCrit)

	dk.EbonPlagueOrCryptFeverAura = dk.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return core.EbonPlaguebringerOrCryptFeverAura(dk.GetCharacter(), target, dk.Talents.Epidemic, dk.Talents.CryptFever, dk.Talents.EbonPlaguebringer)
	})
	dk.Env.RegisterPreFinalizeEffect(func() {
		dk.FrostFeverSpell.RelatedAuras = append(dk.FrostFeverSpell.RelatedAuras, dk.EbonPlagueOrCryptFeverAura)
		dk.BloodPlagueSpell.RelatedAuras = append(dk.BloodPlagueSpell.RelatedAuras, dk.EbonPlagueOrCryptFeverAura)
	})
}

func (dk *Deathknight) applyDesolation() {
	if dk.Talents.Desolation == 0 {
		return
	}

	actionID := core.ActionID{SpellID: 66803}
	bonusDamageCoeff := 0.01 * float64(dk.Talents.Desolation)

	dk.DesolationAura = dk.RegisterAura(core.Aura{
		ActionID: actionID,
		Label:    "Desolation",
		Duration: time.Second * 20.0,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			dk.ModifyDamageModifier(bonusDamageCoeff)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			dk.ModifyDamageModifier(-bonusDamageCoeff)
		},
	})
}

func (dk *Deathknight) procUnholyBlight(sim *core.Simulation, target *core.Unit, deathCoilDamage float64) {
	if !dk.Talents.UnholyBlight {
		return
	}

	spell := dk.UnholyBlightSpell
	dot := spell.Dot(target)

	// spell_dk_unholy_blight, in whole points: 10% of the hit and the glyph's 40% on that, spread over
	// the 10 ticks
	amount := int32(deathCoilDamage) * 10 / 100
	if dk.HasMajorGlyph(proto.DeathknightMajorGlyph_GlyphOfUnholyBlight) {
		amount += amount * 40 / 100
	}
	amount /= dot.NumberOfTicks
	// CastDelayedSpellWithPeriodicAmount adds what's left of the old amount at the proc
	if dot.IsActive() {
		amount += int32(dot.SnapshotBaseDamage) * max(dot.NumberOfTicks-dot.TickCount, 0) / dot.NumberOfTicks
	}

	dk.unholyBlightDelay.Apply(sim, target, func(sim *core.Simulation) {
		spell.WaitTravelTime(sim, func(sim *core.Simulation) {
			dot.SnapshotBaseDamage = float64(amount)
			dot.SnapshotAttackerMultiplier = spell.DamageMultiplier
			spell.Cast(sim, target)
		})
	})
}

func (dk *Deathknight) applyUnholyBlight() {
	if !dk.Talents.UnholyBlight {
		return
	}

	dk.unholyBlightDelay = core.NewDelayedPeriodicApplier(&dk.Unit)
	dk.UnholyBlightSpell = dk.Unit.RegisterSpell(core.SpellConfig{
		ActionID:     core.ActionID{SpellID: 50536},
		SpellSchool:  core.SpellSchoolShadow,
		ProcMask:     core.ProcMaskEmpty,
		Flags:        core.SpellFlagNoOnCastComplete | core.SpellFlagIgnoreModifiers | core.SpellFlagNoOnDamageDealt,
		MissileSpeed: 15,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label: "UnholyBlight",
			},
			NumberOfTicks: 10,
			TickLength:    time.Second * 1,
			TicksCanCrit:  false,
			// the script hands each tick its amount as custom base points, which replace the 1
			// (Spell::SetSpellValue stores them 1 less, and CalcValue's roll adds it back)
			Tick: core.SpellEffect{Effect: 0, Min: 1, Max: 1},

			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				result := dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
				// a dot tick like any other for Blood Presence's heal, which the skipped callbacks would miss
				dk.bloodPresenceHeal(sim, target, result.Damage)
			},
		},
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.Dot(target).ApplyOrReset(sim)
			spell.CalcAndDealOutcome(sim, target, spell.OutcomeAlwaysHit)
			// the outcome skips the damage callbacks, which tell a landing
			spell.LandOn(sim, target)
		},
	})
}
