package warrior

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// EndlessRageArmorPenPct is the armor pen aura (280) mod-spell-tweaks' spell_dbc row adds to Endless Rage
// (29623). Sums with Battle Stance's and the rating's, all under one cap (Unit::CalcArmorReducedDamage).
const EndlessRageArmorPenPct = 14

// WreckingCrewEnragePct is Wrecking Crew's Enrage, physical damage % by talent rank, from mod-spell-tweaks'
// spell_dbc rows for 57518-57522 (stock 2% a rank).
var WreckingCrewEnragePct = [6]float64{0, 4, 9, 13, 18, 22}

func (warrior *Warrior) ToughnessArmorMultiplier() float64 {
	return 1.0 + 0.02*float64(warrior.Talents.Toughness)
}

func (warrior *Warrior) ApplyTalents() {
	warrior.AddStat(stats.MeleeCrit, core.CritRatingPerCritChance*1*float64(warrior.Talents.Cruelty))
	warrior.AddStat(stats.MeleeHit, core.MeleeHitRatingPerHitChance*1*float64(warrior.Talents.Precision))
	warrior.ApplyEquipScaling(stats.Armor, warrior.ToughnessArmorMultiplier())
	warrior.PseudoStats.BaseDodge += 0.01 * float64(warrior.Talents.Anticipation)
	warrior.PseudoStats.BaseParry += 0.01 * float64(warrior.Talents.Deflection)
	warrior.PseudoStats.DodgeReduction += 0.01 * float64(warrior.Talents.WeaponMastery)
	warrior.AutoAttacks.OHConfig().DamageMultiplier *= 1 + 0.05*float64(warrior.Talents.DualWieldSpecialization)
	warrior.AutoAttacks.OHConfig().TotalPctMultiplier *= 1 + 0.05*float64(warrior.Talents.DualWieldSpecialization)

	if warrior.Talents.ArmoredToTheTeeth > 0 {
		coeff := float64(warrior.Talents.ArmoredToTheTeeth)
		warrior.AddStatDependency(stats.Armor, stats.AttackPower, coeff/108.0)
	}

	if warrior.Talents.StrengthOfArms > 0 {
		warrior.MultiplyStat(stats.Strength, 1.0+0.02*float64(warrior.Talents.StrengthOfArms))
		warrior.MultiplyStat(stats.Stamina, 1.0+0.02*float64(warrior.Talents.StrengthOfArms))
		warrior.AddStat(stats.Expertise, core.ExpertisePerQuarterPercentReduction*2*float64(warrior.Talents.StrengthOfArms))
	}

	if warrior.Talents.EndlessRage {
		warrior.PseudoStats.BonusArmorPenPct += EndlessRageArmorPenPct
	}

	// Shield Mastery, Shield Block, Glyph of Blocking, Eternal Earthsiege treated as additive sources
	if warrior.Talents.ShieldMastery > 0 {
		warrior.PseudoStats.BlockValueMultiplier += 0.15 * float64(warrior.Talents.ShieldMastery)
	}

	if warrior.Talents.Vitality > 0 {
		warrior.MultiplyStat(stats.Stamina, 1.0+0.03*float64(warrior.Talents.Vitality))
		warrior.MultiplyStat(stats.Strength, 1.0+0.02*float64(warrior.Talents.Vitality))
		warrior.AddStat(stats.Expertise, core.ExpertisePerQuarterPercentReduction*2*float64(warrior.Talents.Vitality))
	}

	warrior.applyAngerManagement()
	warrior.applyDeepWounds()
	warrior.applyTitansGrip()
	warrior.applyOneHandedWeaponSpecialization()
	warrior.applyTwoHandedWeaponSpecialization()
	warrior.applyWeaponSpecializations()
	warrior.applyTrauma()
	warrior.applyBloodFrenzy()
	warrior.applyUnbridledWrath()
	warrior.applyFlurry()
	warrior.applyWreckingCrew()
	warrior.applyShieldSpecialization()
	warrior.registerDeathWishCD()
	warrior.registerSweepingStrikesCD()
	warrior.registerLastStandCD()
	warrior.applyTasteForBlood()
	warrior.applyBloodsurge()
	warrior.applySuddenDeath()
	warrior.RegisterBladestormCD()
	warrior.applyDamageShield()
	warrior.applyCriticalBlock()
	warrior.applySwordAndBoard()
}

// Multiplicative with all other modifiers and only applies to the block damage event
func (warrior *Warrior) applyCriticalBlock() {
	if warrior.Talents.CriticalBlock == 0 {
		return
	}

	dummyCriticalBlockSpell := warrior.GetOrRegisterSpell(core.SpellConfig{
		ActionID: core.ActionID{SpellID: 47296},
		Flags:    core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete,
	})

	warrior.AddDynamicDamageTakenModifier(func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if result.Outcome.Matches(core.OutcomeBlock) && !result.Outcome.Matches(core.OutcomeMiss) && !result.Outcome.Matches(core.OutcomeParry) && !result.Outcome.Matches(core.OutcomeDodge) {
			procChance := 0.2 * float64(warrior.Talents.CriticalBlock)
			if sim.RandomFloat("Critical Block Roll") <= procChance {
				blockValue := warrior.BlockValue()
				result.Damage = max(0, result.Damage-blockValue)
				dummyCriticalBlockSpell.Cast(sim, spell.Unit)
			}
		}
	})
}

func (warrior *Warrior) applyDamageShield() {
	if warrior.Talents.DamageShield == 0 {
		return
	}

	blockPct := 10 * float64(warrior.Talents.DamageShield)
	damageShieldProcSpell := warrior.GetOrRegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: []int32{0, 58872, 58874}[warrior.Talents.DamageShield]},
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete,

		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		ThreatSpellID:    59653,

		// spell_warr_damage_shield deals the rank's percent of the block value, in whole points, as 59653
		Direct: core.SpellEffect{Effect: 0, Min: blockPct, Max: blockPct},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			baseDamage := math.Floor(math.Floor(max(warrior.BlockValue(), 0)) * spell.Direct.Roll(sim) / 100)
			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeAlwaysHit)
		},
	})

	core.MakePermanent(warrior.GetOrRegisterAura(core.Aura{
		Label:    "Damage Shield Trigger",
		Duration: core.NeverExpires,
		OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() && !result.Outcome.Matches(core.OutcomeBlock) {
				return
			}

			if spell.SpellSchool != core.SpellSchoolPhysical {
				return
			}

			damageShieldProcSpell.Cast(sim, spell.Unit)
		},
	}))
}

func (warrior *Warrior) applyAngerManagement() {
	if !warrior.Talents.AngerManagement {
		return
	}

	rageMetrics := warrior.NewRageMetrics(core.ActionID{SpellID: 12296})

	warrior.RegisterResetEffect(func(sim *core.Simulation) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: time.Second * 3,
			OnAction: func(sim *core.Simulation) {
				warrior.AddRage(sim, 1, rageMetrics)
				warrior.LastAMTick = sim.CurrentTime
			},
		})
	})
}
func (warrior *Warrior) applyTasteForBlood() {
	if warrior.Talents.TasteForBlood == 0 {
		return
	}

	procChance := []float64{0, 0.33, 0.66, 1}[warrior.Talents.TasteForBlood]

	icd := core.Cooldown{
		Timer:    warrior.NewTimer(),
		Duration: time.Second * 6,
	}

	warrior.RegisterAura(core.Aura{
		Label:    "Taste for Blood",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnPeriodicDamageDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell != warrior.Rend {
				return
			}

			if !icd.IsReady(sim) {
				return
			}

			if sim.RandomFloat("Taste for Blood") > procChance {
				return
			}

			icd.Use(sim)
			warrior.OverpowerAura.Duration = time.Second * 9
			warrior.OverpowerAura.Activate(sim)
			warrior.OverpowerAura.Duration = time.Second * 5
			warrior.lastOverpowerProc = sim.CurrentTime
		},
	})
}

func (warrior *Warrior) applyTrauma() {
	if warrior.Talents.Trauma == 0 {
		return
	}

	traumaAuras := warrior.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return core.TraumaAura(target, int(warrior.Talents.Trauma))
	})

	warrior.RegisterAura(core.Aura{
		Label:    "Trauma",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Outcome.Matches(core.OutcomeCrit) {
				return
			}

			if !spell.SpellSchool.Matches(core.SpellSchoolPhysical) || !spell.ProcMask.Matches(core.ProcMaskMelee) {
				return
			}

			proc := traumaAuras.Get(result.Target)
			proc.Duration = time.Minute * 1
			proc.Activate(sim)
		},
	})
}

func (warrior *Warrior) isBloodsurgeActive() bool {
	return warrior.BloodsurgeAura.IsActive() || (warrior.Talents.Bloodsurge > 0 && warrior.Ymirjar4pcProcAura.IsActive())
}

func (warrior *Warrior) applyBloodsurge() {
	if warrior.Talents.Bloodsurge == 0 {
		return
	}

	procChance := []float64{0, 0.07, 0.13, 0.2}[warrior.Talents.Bloodsurge]

	ymirjar4Set := warrior.HasSetBonus(ItemSetYmirjarLordsBattlegear, 4)

	warrior.BloodsurgeAura = warrior.RegisterAura(core.Aura{
		Label:    "Bloodsurge Proc",
		ActionID: core.ActionID{SpellID: 46916},
		Duration: time.Second * 5,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			warrior.Slam.DefaultCast.CastTime = 0
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			warrior.Slam.DefaultCast.CastTime = warrior.slamCastTime()
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell == warrior.Slam { // removed even if slam doesn't land
				aura.Deactivate(sim)
			}
		},
	})

	if ymirjar4Set {
		warrior.Ymirjar4pcProcAura = warrior.RegisterAura(core.Aura{
			Label:     "Ymirjar 4pc (Bloodsurge) Proc",
			ActionID:  core.ActionID{SpellID: 70847},
			Duration:  time.Second * 10,
			MaxStacks: 2,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				if warrior.BloodsurgeAura.IsActive() {
					warrior.BloodsurgeAura.Deactivate(sim)
				}

				aura.SetStacks(sim, aura.MaxStacks)
				warrior.Slam.DefaultCast.CastTime = 0
				warrior.Slam.DefaultCast.GCD = core.GCDMin
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				warrior.Slam.DefaultCast.CastTime = warrior.slamCastTime()
				warrior.Slam.DefaultCast.GCD = core.GCDDefault
			},
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if spell == warrior.Slam {
					aura.RemoveStack(sim)
				}
			},
		})
	}

	warrior.RegisterAura(core.Aura{
		Label:    "Bloodsurge",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() {
				return
			}

			if !spell.Flags.Matches(SpellFlagBloodsurge) {
				return
			}

			if sim.RandomFloat("Bloodsurge") > procChance {
				return
			}

			warrior.lastBloodsurgeProc = sim.CurrentTime

			// as per https://www.wowhead.com/wotlk/spell=70847/item-warrior-t10-melee-4p-bonus#comments,
			//  the improved aura is not overwritten by the regular one, but simply refreshed
			if ymirjar4Set && (sim.RandomFloat("Ymirjar 4pc") < 0.2 || warrior.Ymirjar4pcProcAura.IsActive()) {
				warrior.BloodsurgeAura.Deactivate(sim)
				warrior.Ymirjar4pcProcAura.Activate(sim)

				warrior.BloodsurgeValidUntil = sim.CurrentTime + warrior.Ymirjar4pcProcAura.Duration
				return
			}

			warrior.BloodsurgeValidUntil = sim.CurrentTime + warrior.BloodsurgeAura.Duration
			warrior.BloodsurgeAura.Activate(sim)
		},
	})
}
func (warrior *Warrior) applyBloodFrenzy() {
	if warrior.Talents.BloodFrenzy == 0 {
		return
	}

	warrior.PseudoStats.MeleeSpeedMultiplier *= 1 + 0.05*float64(warrior.Talents.BloodFrenzy)

	bfAuras := warrior.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return core.BloodFrenzyAura(target, warrior.Talents.BloodFrenzy)
	})
	warrior.Env.RegisterPreFinalizeEffect(func() {
		if warrior.Rend != nil {
			warrior.Rend.RelatedAuras = append(warrior.Rend.RelatedAuras, bfAuras)
		}
		if warrior.DeepWounds != nil {
			warrior.DeepWounds.RelatedAuras = append(warrior.DeepWounds.RelatedAuras, bfAuras)
		}
	})

	warrior.RegisterAura(core.Aura{
		Label:    "Blood Frenzy Talent",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() {
				return
			}

			if spell == warrior.Rend || spell == warrior.DeepWounds {
				aura := bfAuras.Get(result.Target)
				dot := warrior.Rend.Dot(result.Target)
				aura.Duration = dot.TickLength * time.Duration(dot.NumberOfTicks)
				aura.Activate(sim)
			}
		},
	})
}

func (warrior *Warrior) applyTitansGrip() {
	if !warrior.Talents.TitansGrip {
		return
	}
	// 49152 takes its 10% with both hands full and a two-hander in either. A shield or a
	// held-in-off-hand item fills the off hand as well as a weapon does (AuraEffect::CalculateAmount).
	if warrior.MainHand().ID == 0 || warrior.OffHand().ID == 0 {
		return
	}
	if warrior.MainHand().HandType != proto.HandType_HandTypeTwoHand && warrior.OffHand().HandType != proto.HandType_HandTypeTwoHand {
		return
	}

	if warrior.Server().SpellTweaks.TitansGripNoDamagePenalty {
		return
	}

	warrior.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] *= 1 - 0.1
}

// twoHandedWeaponSpecialization is the physical damage multiplier of the talent. The server skips it
// for spells with no equipped item class (Unit::SpellPctDamageModsDone): Thunder Clap, Shockwave and
// Execute's damage spell 20647 divide it back out.
func (warrior *Warrior) twoHandedWeaponSpecialization() float64 {
	if warrior.MainHand().HandType != proto.HandType_HandTypeTwoHand {
		return 1
	}
	return 1 + 0.02*float64(warrior.Talents.TwoHandedWeaponSpecialization)
}

func (warrior *Warrior) applyTwoHandedWeaponSpecialization() {
	warrior.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] *= warrior.twoHandedWeaponSpecialization()
}

func (warrior *Warrior) applyOneHandedWeaponSpecialization() {
	if warrior.Talents.OneHandedWeaponSpecialization == 0 {
		return
	}
	if warrior.MainHand().HandType == proto.HandType_HandTypeTwoHand {
		return
	}

	warrior.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] *= 1 + 0.02*float64(warrior.Talents.OneHandedWeaponSpecialization)
}

func (warrior *Warrior) applyWeaponSpecializations() {
	if ss := warrior.Talents.SwordSpecialization; ss > 0 {
		if mask := warrior.GetProcMaskForTypes(proto.WeaponType_WeaponTypeSword); mask != core.ProcMaskUnknown {
			warrior.registerSwordSpecialization(mask)
		}
	}

	if pas := warrior.Talents.PoleaxeSpecialization; pas > 0 {
		// the default character pane displays critical strike chance for main hand only
		switch warrior.GetProcMaskForTypes(proto.WeaponType_WeaponTypeAxe, proto.WeaponType_WeaponTypePolearm) {
		case core.ProcMaskMelee:
			warrior.AddStat(stats.MeleeCrit, 1*core.CritRatingPerCritChance*float64(pas))
		case core.ProcMaskMeleeMH:
			warrior.AddStat(stats.MeleeCrit, 1*core.CritRatingPerCritChance*float64(pas))
			warrior.OnSpellRegistered(func(spell *core.Spell) {
				if spell.ProcMask.Matches(core.ProcMaskMeleeOH) {
					spell.BonusCritRating -= 1 * core.CritRatingPerCritChance * float64(pas)
				}
			})
		case core.ProcMaskMeleeOH:
			warrior.OnSpellRegistered(func(spell *core.Spell) {
				if spell.ProcMask.Matches(core.ProcMaskMeleeOH) {
					spell.BonusCritRating += 1 * core.CritRatingPerCritChance * float64(pas)
				}
			})
		}
	}

	if ms := warrior.Talents.MaceSpecialization; ms > 0 {
		// a mace in either hand covers every attack (Player::HasItemFitToSpellRequirements)
		if mask := warrior.GetProcMaskForTypes(proto.WeaponType_WeaponTypeMace); mask != core.ProcMaskUnknown {
			warrior.PseudoStats.BonusArmorPenPct += 3 * float64(ms)
		}
	}
}

const attr3RequiresMainHandWeapon = 0x400

// requiresMainHandWeapon is spell_warr_weapon_required_proc: Sword Specialization and Sudden Death take a
// white swing or a spell with SPELL_ATTR3_REQUIRES_MAIN_HAND_WEAPON, which Bloodthirst, Devastate, Shield Slam
// and Victory Rush lack.
func requiresMainHandWeapon(spell *core.Spell) bool {
	if spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) {
		return true
	}
	ss := spell.ServerSpell()
	return ss == nil || ss.Attributes[3]&attr3RequiresMainHandWeapon != 0
}

func (warrior *Warrior) registerSwordSpecialization(procMask core.ProcMask) {
	var swordSpecializationSpell *core.Spell
	icd := core.Cooldown{
		Timer:    warrior.NewTimer(),
		Duration: time.Second * 6,
	}
	procChance := 0.02 * float64(warrior.Talents.SwordSpecialization)
	// every rank shares spell_proc -12281
	serverProc := core.ServerProcFor(12281)

	warrior.RegisterAura(core.Aura{
		Label:    "Sword Specialization",
		Duration: core.NeverExpires,
		OnInit: func(aura *core.Aura, sim *core.Simulation) {
			config := *warrior.AutoAttacks.MHConfig()
			config.ActionID = core.ActionID{SpellID: 12281}
			swordSpecializationSpell = warrior.GetOrRegisterSpell(config)
		},
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !serverProc.AllowsEvent(spell, result, false) || !requiresMainHandWeapon(spell) {
				return
			}
			if !spell.ProcMask.Matches(procMask) {
				return
			}
			if spell == warrior.WhirlwindOH {
				return // OH WW hits can't proc this
			}
			if !icd.IsReady(sim) || !warrior.AutoAttacks.CanProcExtraAttack(swordSpecializationSpell) {
				return
			}
			if sim.RandomFloat("Sword Specialization") < procChance {
				icd.Use(sim)
				warrior.AutoAttacks.QueueExtraAttack(sim, swordSpecializationSpell, result.Target, true)
			}
		},
	})
}

func (warrior *Warrior) applyUnbridledWrath() {
	if warrior.Talents.UnbridledWrath == 0 {
		return
	}

	ppmm := warrior.AutoAttacks.NewPPMManager(3*float64(warrior.Talents.UnbridledWrath), core.ProcMaskMeleeWhiteHit)

	rageMetrics := warrior.NewRageMetrics(core.ActionID{SpellID: 13002}).EnergizeThreat(core.EnergizeBySpell)

	warrior.RegisterAura(core.Aura{
		Label:    "Unbridled Wrath",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage == 0 {
				return
			}

			if ppmm.Proc(sim, spell.ProcMask, "Unbrided Wrath") {
				warrior.AddRage(sim, 1, rageMetrics)
			}
		},
	})
}

func (warrior *Warrior) applyFlurry() {
	if warrior.Talents.Flurry == 0 {
		return
	}

	bonus := 1 + 0.05*float64(warrior.Talents.Flurry)
	inverseBonus := 1 / bonus

	procAura := warrior.RegisterAura(core.Aura{
		Label:     "Flurry Proc",
		ActionID:  core.ActionID{SpellID: 12974},
		Duration:  time.Second * 15,
		MaxStacks: 3,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			warrior.MultiplyMeleeSpeed(sim, bonus)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			warrior.MultiplyMeleeSpeed(sim, inverseBonus)
		},
	})

	warrior.RegisterAura(core.Aura{
		Label:    "Flurry",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !spell.ProcMask.Matches(core.ProcMaskMelee) && !spell.Flags.Matches(SpellFlagWhirlwindOH) {
				return
			}

			if result.Outcome.Matches(core.OutcomeCrit) {
				procAura.Activate(sim)
				procAura.SetStacks(sim, 3)
				return
			}

			// the buff's charges go on white hits that land only (spell_proc -12966 keeps the default hit mask)
			if procAura.IsActive() && spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) && result.Landed() {
				procAura.RemoveStack(sim)
			}
		},
	})
}

func (warrior *Warrior) applyWreckingCrew() {
	if warrior.Talents.WreckingCrew == 0 {
		return
	}

	bonus := 1 + WreckingCrewEnragePct[warrior.Talents.WreckingCrew]/100

	procAura := warrior.RegisterAura(core.Aura{
		Label:    "Enrage",
		ActionID: core.ActionID{SpellID: 57518},
		Duration: time.Second * 12,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] *= bonus
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			aura.Unit.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] /= bonus
		},
	})
	warrior.RegisterAura(core.Aura{
		Label:    "Wrecking Crew",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !spell.ProcMask.Matches(core.ProcMaskMelee) {
				return
			}

			if !result.Outcome.Matches(core.OutcomeCrit) {
				return
			}

			procAura.Activate(sim)
		},
	})
}

func (warrior *Warrior) IsSuddenDeathActive() bool {
	return warrior.SuddenDeathAura.IsActive() || (warrior.Talents.SuddenDeath > 0 && warrior.Ymirjar4pcProcAura.IsActive())
}

func (warrior *Warrior) applySuddenDeath() {
	if warrior.Talents.SuddenDeath == 0 {
		return
	}

	rageMetrics := warrior.NewRageMetrics(core.ActionID{SpellID: 29724})

	minRageKept := []float64{0, 3, 7, 10}[warrior.Talents.SuddenDeath]
	procChance := []float64{0, 0.03, 0.06, 0.09}[warrior.Talents.SuddenDeath]
	serverProc := core.ServerProcFor([]int32{0, 29723, 29725, 29724}[warrior.Talents.SuddenDeath])

	warrior.SuddenDeathAura = warrior.RegisterAura(core.Aura{
		Label:    "Sudden Death Proc",
		ActionID: core.ActionID{SpellID: 29724},
		Duration: time.Second * 10,
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || spell != warrior.Execute { // removed only when landed
				return
			}
			if rageRefund := minRageKept - warrior.CurrentRage(); rageRefund > 0 { // refund only when below minRageKept
				warrior.AddRage(sim, rageRefund, rageMetrics)
			}
			aura.Deactivate(sim)
		},
	})

	ymirjar4Set := warrior.HasSetBonus(ItemSetYmirjarLordsBattlegear, 4)

	if ymirjar4Set {
		warrior.Ymirjar4pcProcAura = warrior.RegisterAura(core.Aura{
			Label:     "Ymirjar 4pc (Sudden Death) Proc",
			ActionID:  core.ActionID{SpellID: 70847},
			Duration:  time.Second * 20,
			MaxStacks: 2,
			OnGain: func(aura *core.Aura, sim *core.Simulation) {
				aura.SetStacks(sim, aura.MaxStacks)
				warrior.Execute.DefaultCast.GCD = core.GCDMin
			},
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				warrior.Execute.DefaultCast.GCD = core.GCDDefault
			},
			OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
				if !result.Landed() || spell != warrior.Execute {
					return
				}
				if rageRefund := minRageKept - warrior.CurrentRage(); rageRefund > 0 {
					warrior.AddRage(sim, rageRefund, rageMetrics)
				}
				aura.RemoveStack(sim)
			},
		})
	}

	warrior.RegisterAura(core.Aura{
		Label:    "Sudden Death",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !spell.ProcMask.Matches(core.ProcMaskMelee) || !serverProc.AllowsEvent(spell, result, false) || !requiresMainHandWeapon(spell) {
				return
			}

			if sim.RandomFloat("Sudden Death") > procChance {
				return
			}

			// as per https://www.wowhead.com/wotlk/spell=70847/item-warrior-t10-melee-4p-bonus#comments,
			//  the improved aura is not overwritten by the regular one, but simply refreshed
			if ymirjar4Set && (warrior.Ymirjar4pcProcAura.IsActive() || sim.RandomFloat("Ymirjar 4pc") < 0.2) {
				warrior.SuddenDeathAura.Deactivate(sim)

				warrior.Ymirjar4pcProcAura.Activate(sim)
				return
			}

			warrior.SuddenDeathAura.Activate(sim)
		},
	})
}

func (warrior *Warrior) applyShieldSpecialization() {
	if warrior.Talents.ShieldSpecialization == 0 {
		return
	}

	warrior.AddStat(stats.Block, core.BlockRatingPerBlockChance*1*float64(warrior.Talents.ShieldSpecialization))

	procChance := 0.2 * float64(warrior.Talents.ShieldSpecialization)
	rageAdded := float64(warrior.Talents.ShieldSpecialization)
	rageMetrics := warrior.NewRageMetrics(core.ActionID{SpellID: 12727}).EnergizeThreat(core.EnergizeBySpell)

	warrior.RegisterAura(core.Aura{
		Label:    "Shield Specialization",
		Duration: core.NeverExpires,
		OnReset: func(aura *core.Aura, sim *core.Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Outcome.Matches(core.OutcomeBlock | core.OutcomeDodge | core.OutcomeParry) {
				if sim.Proc(procChance, "Shield Specialization") {
					warrior.AddRage(sim, rageAdded, rageMetrics)
				}
			}
		},
	})
}

func (warrior *Warrior) registerDeathWishCD() {
	if !warrior.Talents.DeathWish {
		return
	}

	actionID := core.ActionID{SpellID: 12292}

	deathWishAura := warrior.RegisterAura(core.Aura{
		Label:    "Death Wish",
		ActionID: actionID,
		Duration: time.Second * 30,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			warrior.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] *= 1.2
			warrior.PseudoStats.DamageTakenMultiplier *= 1.05
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			warrior.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexPhysical] /= 1.2
			warrior.PseudoStats.DamageTakenMultiplier /= 1.05
		},
	})
	core.RegisterPercentDamageModifierEffect(deathWishAura, 1.2)

	deathWishSpell := warrior.RegisterSpell(core.SpellConfig{
		ActionID: actionID,

		RageCost: core.RageCostOptions{
			Cost: 10,
		},
		Cast: core.CastConfig{
			IgnoreHaste: true,
			CD: core.Cooldown{
				Timer:    warrior.NewTimer(),
				Duration: warrior.intensifyRageCooldown(time.Minute * 3),
			},
		},

		SpellSchool:      core.SpellSchoolPhysical,
		ProcMask:         core.ProcMaskEmpty,
		ThreatMultiplier: 1,
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			deathWishAura.Activate(sim)
			warrior.WaitUntil(sim, sim.CurrentTime+core.GCDDefault)
		},
	})

	warrior.AddMajorCooldown(core.MajorCooldown{
		Spell: deathWishSpell,
		Type:  core.CooldownTypeDPS,
	})
}

func (warrior *Warrior) registerLastStandCD() {
	if !warrior.Talents.LastStand {
		return
	}

	actionID := core.ActionID{SpellID: 12975}
	healthMetrics := warrior.NewHealthMetrics(actionID)

	var bonusHealth float64
	lastStandAura := warrior.RegisterAura(core.Aura{
		Label:    "Last Stand",
		ActionID: actionID,
		Duration: time.Second * 20,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			// spell_warr_last_stand casts 12976 for 30% of max health
			bonusHealth = warrior.CountPctFromMaxHealth(30)
			warrior.GainBonusHealth(sim, bonusHealth, healthMetrics)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			warrior.LoseBonusHealth(sim, bonusHealth)
		},
	})

	lastStandSpell := warrior.RegisterSpell(core.SpellConfig{
		ActionID: actionID,

		Cast: core.CastConfig{
			CD: core.Cooldown{
				Timer: warrior.NewTimer(),
				// the glyph (58376) takes 60 s off the 180 s category cooldown
				Duration: core.TernaryDuration(warrior.HasMajorGlyph(proto.WarriorMajorGlyph_GlyphOfLastStand), time.Minute*2, time.Minute*3),
			},
		},
		ExtraCastCondition: func(sim *core.Simulation, target *core.Unit) bool {
			return warrior.StanceMatches(DefensiveStance)
		},

		SpellSchool:      core.SpellSchoolPhysical,
		ProcMask:         core.ProcMaskEmpty,
		ThreatMultiplier: 1,
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			lastStandAura.Activate(sim)
		},
	})

	warrior.AddMajorCooldown(core.MajorCooldown{
		Spell: lastStandSpell,
		Type:  core.CooldownTypeSurvival,
	})
}

func (warrior *Warrior) RegisterBladestormCD() {
	if !warrior.Talents.Bladestorm {
		return
	}

	actionID := core.ActionID{SpellID: 46924}
	numHits := min(4, warrior.Env.GetNumTargets())
	results := make([]*core.SpellResult, numHits)
	var tickThreat, ohTickThreat *core.ThreatTick

	if warrior.AutoAttacks.IsDualWielding {
		warrior.BladestormOH = warrior.RegisterSpell(core.SpellConfig{
			ActionID:    actionID,
			SpellSchool: core.SpellSchoolPhysical,
			ProcMask:    core.ProcMaskMeleeOHSpecial,
			Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagIncludeTargetBonusDamage,

			DamageMultiplier:   1 + 0.05*float64(warrior.Talents.DualWieldSpecialization),
			TotalPctMultiplier: 1 + 0.05*float64(warrior.Talents.DualWieldSpecialization),
			CritMultiplier:     warrior.critMultiplier(),
			ThreatMultiplier:   1,

			// each Bladestorm tick's 50622 triggers the off-hand Whirlwind
			Direct: core.SpellEffect{Effect: 0, FromSpellID: 44949, WeaponPct: 1},
		})
	}

	warrior.Bladestorm = warrior.RegisterSpell(core.SpellConfig{
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagChanneled | core.SpellFlagMeleeMetrics | core.SpellFlagIncludeTargetBonusDamage,

		RageCost: core.RageCostOptions{
			Cost: 25 - float64(warrior.Talents.FocusedRage),
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			CD: core.Cooldown{
				Timer:    warrior.NewTimer(),
				Duration: core.TernaryDuration(warrior.HasMajorGlyph(proto.WarriorMajorGlyph_GlyphOfBladestorm), time.Second*75, time.Second*90),
			},
			IgnoreHaste: true,
		},

		DamageMultiplier: 1,
		CritMultiplier:   warrior.critMultiplier(),
		ThreatMultiplier: 1,

		Dot: core.DotConfig{
			IsAOE: true,
			Aura: core.Aura{
				Label: "Bladestorm",
			},
			NumberOfTicks: 6,
			TickLength:    time.Second * 1,
			TicksCanCrit:  false,
			Tick:          core.SpellEffect{Effect: 0, FromSpellID: 50622, WeaponPct: 1},
			OnTick: func(sim *core.Simulation, _ *core.Unit, dot *core.Dot) {
				target := warrior.CurrentTarget
				spell := dot.Spell

				curTarget := target
				for hitIndex := int32(0); hitIndex < numHits; hitIndex++ {
					baseDamage := normalizedStrike(sim, spell, &dot.Tick, true)
					results[hitIndex] = spell.CalcDamage(sim, curTarget, baseDamage, spell.OutcomeMeleeSpecialHitAndCrit)

					curTarget = sim.Environment.NextTargetUnit(curTarget)
				}

				curTarget = target
				for hitIndex := int32(0); hitIndex < numHits; hitIndex++ {
					tickThreat.Hit(results[hitIndex])
					spell.DealDamage(sim, results[hitIndex])
					curTarget = sim.Environment.NextTargetUnit(curTarget)
				}
				tickThreat.Done(sim)

				if warrior.BladestormOH != nil {
					curTarget = target
					for hitIndex := int32(0); hitIndex < numHits; hitIndex++ {
						baseDamage := normalizedStrike(sim, warrior.BladestormOH, &warrior.BladestormOH.Direct, false)
						results[hitIndex] = warrior.BladestormOH.CalcDamage(sim, curTarget, baseDamage, warrior.BladestormOH.OutcomeMeleeSpecialHitAndCrit)

						curTarget = sim.Environment.NextTargetUnit(curTarget)
					}

					curTarget = target
					for hitIndex := int32(0); hitIndex < numHits; hitIndex++ {
						ohTickThreat.Hit(results[hitIndex])
						warrior.BladestormOH.DealDamage(sim, results[hitIndex])
						curTarget = sim.Environment.NextTargetUnit(curTarget)
					}
					ohTickThreat.Done(sim)
				}
			},
		},

		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
			dot := spell.AOEDot()
			dot.Apply(sim)
			dot.TickOnce(sim)
		},
	})

	// each tick casts 50622, which casts 44949 with an off hand: both add their own bonus
	tickThreat = warrior.Bladestorm.NewThreatTick(50622)
	if warrior.BladestormOH != nil {
		ohTickThreat = warrior.BladestormOH.NewThreatTick(44949)
	}

	warrior.AddMajorCooldown(core.MajorCooldown{
		Spell: warrior.Bladestorm,
		Type:  core.CooldownTypeDPS,
	})
}

func (warrior *Warrior) applySwordAndBoard() {
	if warrior.Talents.SwordAndBoard == 0 {
		return
	}

	sabAura := warrior.GetOrRegisterAura(core.Aura{
		Label:    "Sword And Board",
		ActionID: core.ActionID{SpellID: 46953},
		Duration: 5 * time.Second,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			warrior.ShieldSlam.CostMultiplier -= 1
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			warrior.ShieldSlam.CostMultiplier += 1
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if spell == warrior.ShieldSlam {
				aura.Deactivate(sim)
			}
		},
	})

	procChance := 0.1 * float64(warrior.Talents.SwordAndBoard)
	core.MakePermanent(warrior.GetOrRegisterAura(core.Aura{
		Label: "Sword And Board Trigger",
		OnSpellHitDealt: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() {
				return
			}

			if !(spell == warrior.Revenge || spell == warrior.Devastate) {
				return
			}

			if sim.RandomFloat("Sword And Board") < procChance {
				sabAura.Activate(sim)
				warrior.ShieldSlam.CD.Reset()
			}
		},
	}))
}
