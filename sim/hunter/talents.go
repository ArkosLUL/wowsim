package hunter

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

func (hunter *Hunter) ApplyTalents() {
	if hunter.pet != nil {
		hunter.applyFocusedFire()
		hunter.applyFrenzy()
		hunter.registerBestialWrathCD()

		hunter.pet.AddStat(stats.MeleeCrit, core.CritRatingPerCritChance*2*float64(hunter.Talents.Ferocity))
		hunter.pet.AddStat(stats.SpellCrit, core.CritRatingPerCritChance*2*float64(hunter.Talents.Ferocity))
		hunter.pet.AddStat(stats.Dodge, 3*core.DodgeRatingPerDodgeChance*float64(hunter.Talents.CatlikeReflexes))
		hunter.pet.PseudoStats.DamageDealtMultiplier *= 1 + 0.03*float64(hunter.Talents.UnleashedFury)
		hunter.pet.PseudoStats.DamageDealtMultiplier *= 1 + 0.04*float64(hunter.Talents.KindredSpirits)
		hunter.pet.PseudoStats.MeleeSpeedMultiplier *= 1 + 0.04*float64(hunter.Talents.SerpentsSwiftness)

		if hunter.Talents.AnimalHandler != 0 {
			hunter.pet.MultiplyStat(stats.AttackPower, 1+(0.05*float64(hunter.Talents.AnimalHandler)))
		}
		hunter.pet.ApplyTalents()
	}

	hunter.AddStat(stats.MeleeHit, core.MeleeHitRatingPerHitChance*1*float64(hunter.Talents.FocusedAim))
	hunter.AddStat(stats.MeleeCrit, core.CritRatingPerCritChance*1*float64(hunter.Talents.KillerInstinct))
	hunter.AddStat(stats.MeleeCrit, core.CritRatingPerCritChance*1*float64(hunter.Talents.MasterMarksman))
	if hunter.Talents.TheBeastWithin {
		// the talent's passive (34692) is a permanent 10%, pet or not
		hunter.PseudoStats.DamageDealtMultiplier *= 1.1
	}
	hunter.PseudoStats.BaseParry += 0.01 * float64(hunter.Talents.Deflection)
	hunter.PseudoStats.BaseDodge += 0.01 * float64(hunter.Talents.CatlikeReflexes)
	hunter.PseudoStats.RangedSpeedMultiplier *= 1 + 0.04*float64(hunter.Talents.SerpentsSwiftness)
	hunter.PseudoStats.DamageTakenMultiplier *= 1 - 0.02*float64(hunter.Talents.SurvivalInstincts)
	hunter.AutoAttacks.RangedConfig().DamageMultiplier *= hunter.markedForDeathMultiplier()

	if hunter.Talents.LethalShots > 0 {
		hunter.AddBonusRangedCritRating(1 * float64(hunter.Talents.LethalShots) * core.CritRatingPerCritChance)
	}
	hunter.applyRangedWeaponSpecialization()

	if hunter.Talents.EnduranceTraining > 0 {
		healthBonus := 0.01 * float64(hunter.Talents.EnduranceTraining)
		hunter.MultiplyStat(stats.Health, 1.0+healthBonus)
		if hunter.pet != nil {
			hunter.pet.MultiplyStat(stats.Health, 1.0+2*healthBonus)
		}
	}

	if hunter.Talents.ThickHide > 0 {
		var hunterBonus, petBonus float64
		if hunter.Talents.ThickHide == 1 {
			hunterBonus = 0.04
			petBonus = 0.07
		} else if hunter.Talents.ThickHide == 2 {
			hunterBonus = 0.07
			petBonus = 0.14
		} else if hunter.Talents.ThickHide == 3 {
			hunterBonus = 0.1
			petBonus = 0.2
		}
		hunter.ApplyEquipScaling(stats.Armor, 1.0+hunterBonus)
		if hunter.pet != nil {
			hunter.pet.MultiplyStat(stats.Armor, 1.0+petBonus)
		}
	}

	if hunter.Talents.Survivalist > 0 {
		hunter.MultiplyStat(stats.Stamina, 1.0+0.02*float64(hunter.Talents.Survivalist))
	}

	if hunter.Talents.CombatExperience > 0 {
		bonus := 1.0 + (0.02 * float64(hunter.Talents.CombatExperience))
		hunter.MultiplyStat(stats.Agility, bonus)
		hunter.MultiplyStat(stats.Intellect, bonus)
	}
	if hunter.Talents.CarefulAim > 0 {
		hunter.AddStatDependency(stats.Intellect, stats.RangedAttackPower, (1.0/3.0)*float64(hunter.Talents.CarefulAim))
	}
	if hunter.Talents.HunterVsWild > 0 {
		bonus := 0.1 * float64(hunter.Talents.HunterVsWild)
		hunter.AddStatDependency(stats.Stamina, stats.AttackPower, bonus)
		hunter.AddStatDependency(stats.Stamina, stats.RangedAttackPower, bonus)
	}
	if hunter.Talents.LightningReflexes > 0 {
		agiBonus := 0.03 * float64(hunter.Talents.LightningReflexes)
		hunter.MultiplyStat(stats.Agility, 1.0+agiBonus)
	}
	if hunter.Talents.HuntingParty > 0 {
		agiBonus := 0.01 * float64(hunter.Talents.HuntingParty)
		hunter.MultiplyStat(stats.Agility, 1.0+agiBonus)
	}

	hunter.applySpiritBond()
	hunter.applyInvigoration()
	hunter.applyCobraStrikes()
	hunter.applyGoForTheThroat()
	hunter.applyPiercingShots()
	hunter.applyWildQuiver()
	hunter.applyImprovedTracking()
	hunter.applyThrillOfTheHunt()
	hunter.applyLockAndLoad()
	hunter.applyExposeWeakness()
	hunter.applyMasterTactician()
	hunter.applySniperTraining()
	hunter.applyHuntingParty()
	hunter.applyMarkedForDeathIgnoreArmor()

	hunter.registerReadinessCD()
}

// markedForDeathIgnoreArmorPerRank has to match mod-spell-tweaks' Marked for Death rows (53241, 53243-53246):
// EffectBasePoints_3 + 1 is -15 a rank.
const markedForDeathIgnoreArmorPerRank = 0.11

// applyMarkedForDeathIgnoreArmor is mod-spell-tweaks' third effect on Marked for Death: aura 108,
// SPELLMOD_IGNORE_ARMOR, on the shots in its class mask. No pet spell is in it, and Zod's Quick Shot is
// family 0.
func (hunter *Hunter) applyMarkedForDeathIgnoreArmor() {
	if hunter.Talents.MarkedForDeath == 0 {
		return
	}
	pct := -markedForDeathIgnoreArmorPerRank * float64(hunter.Talents.MarkedForDeath)
	hunter.OnSpellRegistered(func(spell *core.Spell) {
		if spell.ActionID.OtherID == proto.OtherAction_OtherActionShoot {
			spell.IgnoreArmorPct += pct
			return
		}
		switch spell.ActionID.SpellID {
		case 49048, 49050, 34490, 49052, 61006: // Multi-Shot, Aimed Shot, Silencing Shot, Steady Shot, Kill Shot
			spell.IgnoreArmorPct += pct
		}
	})
}

// applyRangedWeaponSpecialization is 19507-19509's aura 79 on every school, which needs a bow, gun or crossbow.
// Physical damage takes it only on ranged attacks (Unit::UpdateDamagePctDoneMods), any other school on every
// spell, procs and Explosive Trap included (Unit::SpellPctDamageModsDone).
func (hunter *Hunter) applyRangedWeaponSpecialization() {
	if hunter.Talents.RangedWeaponSpecialization == 0 {
		return
	}
	switch hunter.Ranged().RangedWeaponType {
	case proto.RangedWeaponType_RangedWeaponTypeBow, proto.RangedWeaponType_RangedWeaponTypeGun,
		proto.RangedWeaponType_RangedWeaponTypeCrossbow:
	default:
		return
	}

	mult := 1 + []float64{0, .01, .03, .05}[hunter.Talents.RangedWeaponSpecialization]
	hunter.OnSpellRegistered(func(spell *core.Spell) {
		if spell.ProcMask.Matches(core.ProcMaskRanged) && spell.SpellSchool == core.SpellSchoolPhysical {
			spell.DamageMultiplier *= mult
			spell.TotalPctMultiplier *= mult
		}
	})
	for school := stats.SchoolIndexArcane; school < stats.SchoolLen; school++ {
		hunter.PseudoStats.SchoolDamageDealtMultiplier[school] *= mult
	}
}

// critMultiplier follows Unit::SpellCriticalDamageBonus: +100% for melee and ranged damage class, then
// Mortal Shots and Marked for Death as SPELLMOD_CRIT_DAMAGE_BONUS on the spells their class masks cover.
func (hunter *Hunter) critMultiplier(isRanged bool, isMFDSpell bool) float64 {
	primaryModifier := 1.0
	secondaryModifier := 0.0

	if isRanged {
		secondaryModifier += 0.06 * float64(hunter.Talents.MortalShots)
		if isMFDSpell {
			secondaryModifier += 0.02 * float64(hunter.Talents.MarkedForDeath)
		}
	}

	return hunter.MeleeCritMultiplier(primaryModifier, secondaryModifier)
}

func (hunter *Hunter) markedForDeathMultiplier() float64 {
	if hunter.Options.UseHuntersMark || hunter.Env.GetTarget(0).HasAuraWithTag(core.HuntersMarkAuraTag) {
		return 1 + .01*float64(hunter.Talents.MarkedForDeath)
	} else {
		return 1
	}
}

func (hunter *Hunter) applySpiritBond() {
	if hunter.Talents.SpiritBond == 0 || hunter.pet == nil {
		return
	}

	hunter.AddHealingTakenPct(5 * hunter.Talents.SpiritBond)
	hunter.pet.AddHealingTakenPct(5 * hunter.Talents.SpiritBond)

	actionID := core.ActionID{SpellID: 20895}
	healthMultiplier := 0.01 * float64(hunter.Talents.SpiritBond)
	healthMetrics := hunter.NewHealthMetrics(actionID)
	petHealthMetrics := hunter.pet.NewHealthMetrics(actionID)

	hunter.RegisterResetEffect(func(sim *core.Simulation) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: time.Second * 10,
			OnAction: func(sim *core.Simulation) {
				hunter.GainHealth(sim, hunter.MaxHealth()*healthMultiplier, healthMetrics)
				hunter.pet.GainHealth(sim, hunter.pet.MaxHealth()*healthMultiplier, petHealthMetrics)
			},
		})
	})
}

func (hunter *Hunter) applyInvigoration() {
	if hunter.Talents.Invigoration == 0 || hunter.pet == nil {
		return
	}

	procChance := 0.5 * float64(hunter.Talents.Invigoration)
	// the hunter casts 53398 on itself
	manaMetrics := hunter.NewManaMetrics(core.ActionID{SpellID: 53253}).EnergizeThreat(core.EnergizeBySpell)

	hunter.pet.RegisterAura(core.Aura{
		Label:    "Invigoration",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !spell.ProcMask.Matches(core.ProcMaskMeleeSpecial | core.ProcMaskSpellDamage) {
				return
			}

			if !result.DidCrit() {
				return
			}

			if sim.Proc(procChance, "Invigoration") {
				hunter.AddMana(sim, 0.01*hunter.MaxMana(), manaMetrics)
			}
		},
	})
}

func (hunter *Hunter) applyCobraStrikes() {
	if hunter.Talents.CobraStrikes == 0 || hunter.pet == nil {
		return
	}

	actionID := core.ActionID{SpellID: 53260}
	procChance := 0.2 * float64(hunter.Talents.CobraStrikes)

	hunter.pet.CobraStrikesAura = hunter.pet.RegisterAura(core.Aura{
		Label:     "Cobra Strikes",
		ActionID:  actionID,
		Duration:  time.Second * 10,
		MaxStacks: 2,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			hunter.pet.focusDump.BonusCritRating += 100 * core.CritRatingPerCritChance
			if hunter.pet.specialAbility != nil {
				hunter.pet.specialAbility.BonusCritRating += 100 * core.CritRatingPerCritChance
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			hunter.pet.focusDump.BonusCritRating -= 100 * core.CritRatingPerCritChance
			if hunter.pet.specialAbility != nil {
				hunter.pet.specialAbility.BonusCritRating -= 100 * core.CritRatingPerCritChance
			}
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell.ProcMask.Matches(core.ProcMaskMeleeSpecial | core.ProcMaskSpellDamage) {
				aura.RemoveStack(sim)
			}
		},
	})

	hunter.RegisterAura(core.Aura{
		Label:    "Cobra Strikes",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.DidCrit() {
				return
			}

			if spell != hunter.ArcaneShot && spell != hunter.SteadyShot && spell != hunter.KillShot {
				return
			}

			if sim.RandomFloat("Cobra Strikes") < procChance && hunter.pet.IsEnabled() {
				hunter.pet.CobraStrikesAura.Activate(sim)
				hunter.pet.CobraStrikesAura.SetStacks(sim, 2)
			}
		},
	})
}

func (hunter *Hunter) applyPiercingShots() {
	if hunter.Talents.PiercingShots == 0 {
		return
	}

	psSpell := hunter.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 53238},
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagNoOnCastComplete | core.SpellFlagIgnoreModifiers | core.SpellFlagNoServerData,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label:    "PiercingShots",
				Duration: time.Second * 8,
			},
			NumberOfTicks: 8,
			TickLength:    time.Second * 1,
			TicksCanCrit:  false,
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				// Specifically account for bleed modifiers, since it still affects the spell, but we're ignoring all modifiers.
				dot.SnapshotAttackerMultiplier = target.PseudoStats.PeriodicPhysicalDamageTakenMultiplier
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.Dot(target).ApplyOrReset(sim)
			spell.CalcAndDealOutcome(sim, target, spell.OutcomeAlwaysHit)
		},
	})

	piercingShotsDelay := core.NewDelayedPeriodicApplier(&hunter.Unit)

	hunter.RegisterAura(core.Aura{
		Label:    "Piercing Shots Talent",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.DidCrit() {
				return
			}
			if spell != hunter.AimedShot && spell != hunter.SteadyShot && spell != hunter.ChimeraShot {
				return
			}

			target := result.Target
			dot := psSpell.Dot(target)
			outstandingDamage := core.TernaryFloat64(dot.IsActive(), dot.SnapshotBaseDamage*float64(dot.NumberOfTicks-dot.TickCount), 0)
			totalDamage := outstandingDamage + result.Damage*0.1*float64(hunter.Talents.PiercingShots)

			piercingShotsDelay.Apply(sim, target, func(sim *core.Simulation) {
				dot.SnapshotBaseDamage = totalDamage / float64(dot.NumberOfTicks)
				psSpell.Cast(sim, target)
			})
		},
	})
}

func (hunter *Hunter) applyWildQuiver() {
	if hunter.Talents.WildQuiver == 0 {
		return
	}

	// the talent (53215-53217) only triggers Wild Quiver Auto Shot, which deals the damage
	actionID := core.ActionID{SpellID: 53254}
	procChance := 0.04 * float64(hunter.Talents.WildQuiver)

	wqSpell := hunter.RegisterSpell(core.SpellConfig{
		ActionID:     actionID,
		SpellSchool:  core.SpellSchoolNature,
		ProcMask:     core.ProcMaskRangedAuto,
		Flags:        core.SpellFlagNoOnCastComplete,
		MissileSpeed: 40,

		// Marked for Death's class mask covers it like Auto Shot's
		DamageMultiplier: 1 * hunter.markedForDeathMultiplier(),
		CritMultiplier:   hunter.critMultiplier(false, false),
		ThreatMultiplier: 1,

		Direct: core.SpellEffect{Effect: 0, WeaponPct: 0.8},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			// the ranged weapon's damage includes the ammo (Player::CalculateMinMaxDamage)
			baseDamage := core.ApplyPct(spell.RangedStrikeDamage(sim, hunter.rangedWeaponAP(), hunter.AmmoDamageBonus), spell.Direct.WeaponPct)
			result := spell.CalcDamage(sim, target, baseDamage, spell.OutcomeRangedHitAndCrit)
			spell.DealDamageAfterTravel(sim, result)
		},
	})

	hunter.RegisterAura(core.Aura{
		Label:    "Wild Quiver Talent",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell != hunter.AutoAttacks.RangedAuto() {
				return
			}

			if sim.RandomFloat("Wild Quiver") < procChance {
				wqSpell.Cast(sim, result.Target)
			}
		},
	})
}

func (hunter *Hunter) applyFocusedFire() {
	if hunter.Talents.FocusedFire == 0 || hunter.pet == nil {
		return
	}

	hunter.PseudoStats.DamageDealtMultiplier *= 1.0 + 0.01*float64(hunter.Talents.FocusedFire)
}

func (hunter *Hunter) applyFrenzy() {
	if hunter.Talents.Frenzy == 0 {
		return
	}

	procChance := 0.2 * float64(hunter.Talents.Frenzy)

	procAura := hunter.pet.RegisterAura(core.Aura{
		Label:    "Frenzy Proc",
		ActionID: core.ActionID{SpellID: 19625},
		Duration: time.Second * 8,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.MultiplyMeleeSpeed(sim, 1.3)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.MultiplyMeleeSpeed(sim, 1/1.3)
		},
	})

	hunter.pet.RegisterAura(core.Aura{
		Label:    "Frenzy",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.DidCrit() {
				return
			}
			if sim.Proc(procChance, "Frenzy") {
				procAura.Activate(sim)
			}
		},
	})
}

func (hunter *Hunter) applyLongevity(dur time.Duration) time.Duration {
	return time.Duration(float64(dur) * (1.0 - 0.1*float64(hunter.Talents.Longevity)))
}

func (hunter *Hunter) registerBestialWrathCD() {
	if !hunter.Talents.BestialWrath {
		return
	}
	actionID := core.ActionID{SpellID: 19574}

	bestialWrathPetAura := hunter.pet.RegisterAura(core.Aura{
		Label:    "Bestial Wrath Pet",
		ActionID: actionID,
		Duration: time.Second * 10,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.PseudoStats.DamageDealtMultiplier *= 1.5
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.PseudoStats.DamageDealtMultiplier /= 1.5
		},
	})

	bestialWrathAura := hunter.RegisterAura(core.Aura{
		Label:    "The Beast Within",
		ActionID: core.ActionID{SpellID: 34471},
		Duration: time.Second * 10,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.PseudoStats.DamageDealtMultiplier *= 1.1
			aura.Unit.AddSchoolCostMultiplier(core.SpellSchoolPhysical|core.SpellSchoolMagic, -0.5)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.PseudoStats.DamageDealtMultiplier /= 1.1
			aura.Unit.AddSchoolCostMultiplier(core.SpellSchoolPhysical|core.SpellSchoolMagic, 0.5)
		},
	})
	core.RegisterPercentDamageModifierEffect(bestialWrathAura, 1.1)

	bwSpell := hunter.RegisterSpell(core.SpellConfig{
		ActionID: actionID,

		ManaCost: core.ManaCostOptions{
			BaseCost: 0.1,
		},
		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer:    hunter.NewTimer(),
				Duration: hunter.applyLongevity(time.Minute*2 - core.TernaryDuration(hunter.HasMajorGlyph(proto.HunterMajorGlyph_GlyphOfBestialWrath), time.Second*20, 0)),
			},
		},

		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			bestialWrathPetAura.Activate(sim)

			if hunter.Talents.TheBeastWithin {
				bestialWrathAura.Activate(sim)
			}
		},
	})

	hunter.AddMajorCooldown(core.MajorCooldown{
		Spell: bwSpell,
		Type:  core.CooldownTypeDPS,
	})
}

func (hunter *Hunter) applyGoForTheThroat() {
	if hunter.Talents.GoForTheThroat == 0 {
		return
	}
	if hunter.pet == nil {
		return
	}

	spellID := []int32{0, 34953, 34953}[hunter.Talents.GoForTheThroat]
	focusMetrics := hunter.NewFocusMetrics(core.ActionID{SpellID: spellID})

	amount := 25.0 * float64(hunter.Talents.GoForTheThroat)

	hunter.RegisterAura(core.Aura{
		Label:    "Go for the Throat",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !spell.ProcMask.Matches(core.ProcMaskRanged) || !result.DidCrit() {
				return
			}
			if !hunter.pet.IsEnabled() {
				return
			}
			hunter.pet.AddFocus(sim, amount, focusMetrics)
		},
		OnPeriodicDamageDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.DidCrit() {
				return
			}
			if !hunter.pet.IsEnabled() {
				return
			}
			hunter.pet.AddFocus(sim, amount, focusMetrics)
		},
	})
}

func (hunter *Hunter) applyImprovedTracking() {
	if hunter.Talents.ImprovedTracking == 0 {
		return
	}

	var applied bool

	hunter.RegisterResetEffect(
		func(s *core.Simulation) {
			if applied {
				return
			}
			applied = true

			for _, target := range hunter.Env.Encounter.TargetUnits {
				switch target.MobType {
				case proto.MobType_MobTypeBeast, proto.MobType_MobTypeDemon,
					proto.MobType_MobTypeDragonkin, proto.MobType_MobTypeElemental,
					proto.MobType_MobTypeGiant, proto.MobType_MobTypeHumanoid,
					proto.MobType_MobTypeUndead:

					hunter.AttackTables[target.UnitIndex].DamageDealtMultiplier *= 1.0 + 0.01*float64(hunter.Talents.ImprovedTracking)
				}
			}
		},
	)
}

func (hunter *Hunter) applyLockAndLoad() {
	if hunter.Talents.LockAndLoad == 0 {
		return
	}

	actionID := core.ActionID{SpellID: 56344}
	procChance := []float64{0, 0.02, 0.04, 0.20}[hunter.Talents.LockAndLoad]

	icd := core.Cooldown{
		Timer:    hunter.NewTimer(),
		Duration: time.Second * 22,
	}

	hunter.LockAndLoadAura = hunter.RegisterAura(core.Aura{
		Icd:       &icd,
		Label:     "Lock and Load Proc",
		ActionID:  actionID,
		Duration:  time.Second * 12,
		MaxStacks: 2,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			hunter.ArcaneShot.CostMultiplier -= 1
			if hunter.ExplosiveShotR4 != nil {
				hunter.ExplosiveShotR4.CostMultiplier -= 1
				hunter.ExplosiveShotR3.CostMultiplier -= 1
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			hunter.ArcaneShot.CostMultiplier += 1
			if hunter.ExplosiveShotR4 != nil {
				hunter.ExplosiveShotR4.CostMultiplier += 1
				hunter.ExplosiveShotR3.CostMultiplier += 1
			}
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell == hunter.ArcaneShot || spell == hunter.ExplosiveShotR4 || spell == hunter.ExplosiveShotR3 {
				aura.RemoveStack(sim)
				hunter.ArcaneShot.CD.Reset() // Shares the CD with explosive shot.
			}
		},
	})

	hunter.RegisterAura(core.Aura{
		Label:    "Lock and Load Talent",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnPeriodicDamageDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell != hunter.BlackArrow && spell != hunter.ExplosiveTrap {
				return
			}

			if !icd.IsReady(sim) {
				return
			}

			if sim.RandomFloat("Lock and Load") < procChance {
				icd.Use(sim)
				hunter.LockAndLoadAura.Activate(sim)
				hunter.LockAndLoadAura.SetStacks(sim, 2)
			}
		},
	})
}

func (hunter *Hunter) applyThrillOfTheHunt() {
	if hunter.Talents.ThrillOfTheHunt == 0 {
		return
	}

	procChance := []float64{0, .33, .66, 1}[hunter.Talents.ThrillOfTheHunt]
	manaMetrics := hunter.NewManaMetrics(core.ActionID{SpellID: 34499}).EnergizeThreat(core.EnergizeBySpell)

	// spell_hun_thrill_of_the_hunt gives back 40% of the shot's base cost, whatever the cast paid (a free Lock and
	// Load shot too), each step truncated
	gain := func(sim *core.Simulation, mana float64) {
		if mana > 0 && sim.Proc(procChance, "ThrillOfTheHunt") {
			hunter.AddMana(sim, mana, manaMetrics)
		}
	}

	hunter.RegisterAura(core.Aura{
		Label:    "Thrill of the Hunt",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// spell_proc -34497's class mask, which leaves out Multi-Shot
			switch spell {
			case hunter.ArcaneShot, hunter.AimedShot, hunter.SteadyShot, hunter.ChimeraShot, hunter.KillShot,
				hunter.SilencingShot:
			default:
				return
			}
			if result.DidCrit() {
				gain(sim, math.Floor(spell.DefaultCast.Cost*4/10))
			}
		},
		OnPeriodicDamageDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// a tick gives a third of what the shot would
			if result.DidCrit() && (spell == hunter.ExplosiveShotR4 || spell == hunter.ExplosiveShotR3) {
				gain(sim, math.Floor(math.Floor(spell.DefaultCast.Cost*4/10)/3))
			}
		},
	})
}

func (hunter *Hunter) applyExposeWeakness() {
	if hunter.Talents.ExposeWeakness == 0 {
		return
	}

	actionID := core.ActionID{SpellID: 34503}
	procChance := float64(hunter.Talents.ExposeWeakness) / 3

	apDep := hunter.NewDynamicStatDependency(stats.Agility, stats.AttackPower, .25)
	rapDep := hunter.NewDynamicStatDependency(stats.Agility, stats.RangedAttackPower, .25)
	procAura := hunter.RegisterAura(core.Aura{
		Label:    "Expose Weakness Proc",
		ActionID: actionID,
		Duration: time.Second * 7,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.EnableDynamicStatDep(sim, apDep)
			aura.Unit.EnableDynamicStatDep(sim, rapDep)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.DisableDynamicStatDep(sim, apDep)
			aura.Unit.DisableDynamicStatDep(sim, rapDep)
		},
	})

	hunter.RegisterAura(core.Aura{
		Label:    "Expose Weakness Talent",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !spell.ProcMask.Matches(core.ProcMaskRanged) && spell != hunter.ExplosiveTrap {
				return
			}

			if !result.DidCrit() {
				return
			}

			if sim.Proc(procChance, "ExposeWeakness") {
				procAura.Activate(sim)
			}
		},
		OnPeriodicDamageDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.DidCrit() {
				return
			}

			if sim.Proc(procChance, "ExposeWeakness") {
				procAura.Activate(sim)
			}
		},
	})
}

func (hunter *Hunter) applyMasterTactician() {
	if hunter.Talents.MasterTactician == 0 {
		return
	}

	procChance := 0.1
	critBonus := 2 * core.CritRatingPerCritChance * float64(hunter.Talents.MasterTactician)

	procAura := hunter.NewTemporaryStatsAura("Master Tactician Proc", core.ActionID{SpellID: 34839}, stats.Stats{stats.MeleeCrit: critBonus}, time.Second*8)

	hunter.RegisterAura(core.Aura{
		Label:    "Master Tactician",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !spell.ProcMask.Matches(core.ProcMaskRanged) || !result.Landed() {
				return
			}

			if sim.RandomFloat("Master Tactician") > procChance {
				return
			}

			procAura.Activate(sim)
		},
	})
}

func (hunter *Hunter) applySniperTraining() {
	if hunter.Talents.SniperTraining == 0 {
		return
	}

	uptime := hunter.Options.SniperTrainingUptime
	if uptime <= 0 {
		return
	}
	uptime = min(1, uptime)

	// 64418-64420 are SPELLMOD_DAMAGE/DOT, so they multiply with the shots' other percent mods
	dmgMod := 1 + .02*float64(hunter.Talents.SniperTraining)

	stAura := hunter.RegisterAura(core.Aura{
		Label:    "Sniper Training",
		ActionID: core.ActionID{SpellID: 53304},
		Duration: time.Second * 15,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			hunter.SteadyShot.DamageMultiplier *= dmgMod
			if hunter.AimedShot != nil {
				hunter.AimedShot.DamageMultiplier *= dmgMod
			}
			if hunter.BlackArrow != nil {
				hunter.BlackArrow.DamageMultiplier *= dmgMod
			}
			if hunter.ExplosiveShotR4 != nil {
				hunter.ExplosiveShotR4.DamageMultiplier *= dmgMod
				hunter.ExplosiveShotR3.DamageMultiplier *= dmgMod
			}
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			hunter.SteadyShot.DamageMultiplier /= dmgMod
			if hunter.AimedShot != nil {
				hunter.AimedShot.DamageMultiplier /= dmgMod
			}
			if hunter.BlackArrow != nil {
				hunter.BlackArrow.DamageMultiplier /= dmgMod
			}
			if hunter.ExplosiveShotR4 != nil {
				hunter.ExplosiveShotR4.DamageMultiplier /= dmgMod
				hunter.ExplosiveShotR3.DamageMultiplier /= dmgMod
			}
		},
	})

	core.ApplyFixedUptimeAura(stAura, uptime, time.Second*15, 1)
}

func (hunter *Hunter) applyHuntingParty() {
	if hunter.Talents.HuntingParty == 0 {
		return
	}

	// the ranks' own proc chances
	procChance := []float64{0, 0.33, 0.66, 1}[hunter.Talents.HuntingParty]
	replSrc := hunter.Env.Raid.NewReplenishmentSource(&hunter.Unit, core.ActionID{SpellID: 53292})

	proc := func(sim *core.Simulation, result *core.SpellResult) {
		if !result.DidCrit() {
			return
		}
		if procChance == 1 || sim.RandomFloat("Hunting Party") < procChance {
			hunter.Env.Raid.ProcReplenishment(sim, replSrc)
		}
	}

	hunter.RegisterAura(core.Aura{
		Label:    "Hunting Party",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell == hunter.SteadyShot || spell == hunter.ArcaneShot {
				proc(sim, result)
			}
		},
		// the mask holds Explosive Shot's damage (53352), which every tick casts, not its cast: a triggered
		// spell, but the proc takes those (PROC_ATTR_TRIGGERED_CAN_PROC)
		OnPeriodicDamageDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell == hunter.ExplosiveShotR4 || spell == hunter.ExplosiveShotR3 {
				proc(sim, result)
			}
		},
	})
}

func (hunter *Hunter) registerReadinessCD() {
	if !hunter.Talents.Readiness {
		return
	}

	actionID := core.ActionID{SpellID: 23989}

	readinessSpell := hunter.RegisterSpell(core.SpellConfig{
		ActionID: actionID,

		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: time.Second * 1,
			},
			IgnoreHaste: true, // Hunter GCD is locked
			CD: core.Cooldown{
				Timer:    hunter.NewTimer(),
				Duration: time.Minute * 3,
			},
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			// Don't use if there are no cooldowns to reset.
			return !hunter.RapidFire.IsReady(sim)
		},

		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			hunter.RapidFire.CD.Reset()
			hunter.MultiShot.CD.Reset()
			hunter.ArcaneShot.CD.Reset()
			hunter.KillShot.CD.Reset()
			hunter.RaptorStrike.CD.Reset()
			hunter.ExplosiveTrap.CD.Reset()
			if hunter.KillCommand != nil {
				hunter.KillCommand.CD.Reset()
			}
			if hunter.AimedShot != nil {
				hunter.AimedShot.CD.Reset()
			}
			if hunter.SilencingShot != nil {
				hunter.SilencingShot.CD.Reset()
			}
			if hunter.ChimeraShot != nil {
				hunter.ChimeraShot.CD.Reset()
			}
			if hunter.BlackArrow != nil {
				hunter.BlackArrow.CD.Reset()
			}

			// TODO: This is needed because there are edge cases where core doesn't re-use Rapid Fire.
			// Fix core so this isn't necessary.
			core.StartDelayedAction(sim, core.DelayedActionOptions{
				DoAt: sim.CurrentTime + 1,
				OnAction: func(_ *core.Simulation) {
					hunter.UpdateMajorCooldowns()
				},
			})
		},
	})

	hunter.AddMajorCooldown(core.MajorCooldown{
		Spell: readinessSpell,
		Type:  core.CooldownTypeDPS,
		ShouldActivate: func(sim *core.Simulation, character *core.Character) bool {
			// If RF is about to become ready naturally, wait so we can get 2x usages.
			if !hunter.RapidFire.IsReady(sim) && hunter.RapidFire.TimeToReady(sim) < time.Second*10 {
				return false
			}
			return !hunter.RapidFireAura.IsActive() || hunter.RapidFireAura.RemainingDuration(sim) < time.Second*10
		},
	})
}
