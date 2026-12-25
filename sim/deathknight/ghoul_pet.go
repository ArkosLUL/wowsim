package deathknight

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

type GhoulPet struct {
	*core.Pet

	dkOwner *Deathknight

	GhoulFrenzyAura *core.Aura
	Claw            *core.Spell

	uptimePercent float64

	// Raise Dead's guardian and the army run CombatAI, which casts Claw on a timer instead of when it can
	nextClawAt time.Duration
}

// creatureCritChance is Unit::GetUnitCriticalChance for anything but a player: a flat 5%, nothing
// from agility.
const creatureCritChance = 5 * core.CritRatingPerCritChance

// risenGhoulStun is Risen Ghoul Self Stun (47466), which InitStatsForLevel puts on every risen ghoul:
// it stands there for the rising animation before it attacks.
const risenGhoulStun = 4500 * time.Millisecond

const ghoulPetAutocastEnergy = 75

func (dk *Deathknight) NewArmyGhoulPet(_ int) *GhoulPet {
	// No pet_levelstats row for 24207, so InitStatsForLevel's fallback stats, and 2 * Str - 20 AP
	// (Guardian::UpdateAttackPowerAndDamage) on top of Army of the Dead Passive's 6.5% of the owner's.
	armyGhoulPetBaseStats := core.GuardianCreateStats.Add(stats.Stats{
		stats.AttackPower: -20,
		stats.MeleeCrit:   creatureCritChance,
	})

	ghoulPet := &GhoulPet{
		Pet:     core.NewPet("Army of the Dead", &dk.Character, armyGhoulPetBaseStats, dk.armyGhoulStatInheritance(), false, true),
		dkOwner: dk,
	}
	ghoulPet.HitScaling = core.PetHitScalingMasterSpell06
	ghoulPet.BuffImmunity = dkGuardianImmunity
	// 42651 summons it with SummonProperties 687, a minion's (Guardian::Guardian)
	ghoulPet.Uncontrollable = true

	ghoulPet.PseudoStats.DamageTakenMultiplier *= 0.1
	ghoulPet.PseudoStats.MeleeHasteRatingPerHastePercent = dk.PseudoStats.MeleeHasteRatingPerHastePercent

	// the army has 51996 as a guardian: immune to direct haste, its swing speed tracks the owner's
	ghoulPet.HasteCarrier = true
	ghoulPet.OwnerHasteSource = func() float64 { return ghoulPet.dkOwner.SwingSpeed() }
	dk.SetupGhoul(ghoulPet)

	ghoulPet.EnableAutoAttacks(ghoulPet, core.AutoAttackOptions{
		// InitStatsForLevel's NPC_ARMY_OF_THE_DEAD case: level -/+ a quarter
		MainHand: core.Weapon{
			BaseDamageMin:     60,
			BaseDamageMax:     100,
			SwingSpeed:        2,
			CritMultiplier:    2,
			AttackPowerPerDPS: core.DefaultAttackPowerPerDPS,
		},
		AutoSwingMelee: true,
	})

	ghoulPet.AddStatDependency(stats.Strength, stats.AttackPower, 2)

	// command doesn't apply to army ghoul
	if dk.RacialTraits == proto.Race_RaceOrc {
		ghoulPet.PseudoStats.DamageDealtMultiplier /= 1.05
	}

	return ghoulPet
}

func (dk *Deathknight) NewGhoulPet(permanent bool) *GhoulPet {
	// pet_levelstats for 26125 at 80, and IsPetGhoul's AP: 589 + Str + Agi
	ghoulPetBaseStats := core.PetCreateStats(331, 247, 361, 103, 90, 6993).Add(stats.Stats{
		// Guardian::UpdateMaxHealth: 4665 plus 10 a point of stamina over 361. The universal
		// stamina dependency (10 a point, -180) adds the rest
		stats.Health:      4665 - 10*361 + 180,
		stats.AttackPower: 589,
		stats.MeleeCrit:   creatureCritChance,
	})

	// Guardian::InitStatsForLevel gives only the permanent ghoul Death Knight Pet Scaling 01 to 03 (stats,
	// haste copy, attack power); Raise Dead's guardian keeps its own stats and gets just Master Spell 03's
	// intellect and spirit.
	ghoulInheritance := dk.guardianGhoulStatInheritance()
	if permanent {
		ghoulInheritance = dk.ghoulStatInheritance()
	}

	ghoulPet := &GhoulPet{
		Pet:     core.NewPet("Ghoul", &dk.Character, ghoulPetBaseStats, ghoulInheritance, permanent, !permanent),
		dkOwner: dk,
	}
	// Master of Ghouls summons a real pet; plain Raise Dead only a guardian.
	ghoulPet.SummonedAsPet = permanent
	if permanent {
		// spell_dk_pet_scaling's HandlePeriodic, a pet's only
		ghoulPet.ScalingPeriod = 2 * time.Second
		// 51996's haste copy, without its immunities: they skip a pet, so Bloodlust and the other haste
		// buffs land on top of the copy
		ghoulPet.OwnerHasteSource = func() float64 { return dk.SwingSpeed() }
	} else {
		// 46585 summons it with SummonProperties 829, a plain guardian's (Guardian::Guardian)
		ghoulPet.Uncontrollable = true
	}
	ghoulPet.HitScaling = core.PetHitScalingMasterSpell06
	ghoulPet.RisenGhoul = true

	// NightOfTheDead
	ghoulPet.PseudoStats.DamageTakenMultiplier *= 1.0 - float64(dk.Talents.NightOfTheDead)*0.45
	ghoulPet.PseudoStats.MeleeHasteRatingPerHastePercent = dk.PseudoStats.MeleeHasteRatingPerHastePercent

	dk.SetupGhoul(ghoulPet)

	// The pet's weapon is pet_levelstats' 0-0. The guardian never gets one set, so it keeps what
	// Creature::SelectLevel rolled at the template's level 1: 0.1321 and half again.
	weapon := core.Weapon{
		SwingSpeed:        2,
		CritMultiplier:    2,
		AttackPowerPerDPS: core.DefaultAttackPowerPerDPS,
	}
	if !permanent {
		weapon.BaseDamageMin = 0.1321
		weapon.BaseDamageMax = 0.1321 * 1.5
	}
	ghoulPet.EnableAutoAttacks(ghoulPet, core.AutoAttackOptions{
		MainHand:       weapon,
		AutoSwingMelee: true,
	})

	ghoulPet.AddStatDependency(stats.Strength, stats.AttackPower, 1)
	// UpdateAllStats works the AP out with strength, before agility is set, and nothing moves the
	// guardian's strength after: its AP never gets the agility
	if permanent {
		ghoulPet.AddStatDependency(stats.Agility, stats.AttackPower, 1)
	}

	if permanent {
		core.ApplyPetConsumeEffects(&ghoulPet.Character, dk.Consumes)
	}

	return ghoulPet
}

func (dk *Deathknight) SetupGhoul(ghoulPet *GhoulPet) {
	ghoulPet.Unit.EnableCreatureEnergyBar(func(sim *core.Simulation) {
		if ghoulPet.GCD.IsReady(sim) {
			ghoulPet.OnGCDReady(sim)
		}
	})

	dk.AddPet(ghoulPet)
}

func (ghoulPet *GhoulPet) GetPet() *core.Pet {
	return ghoulPet.Pet
}

func (ghoulPet *GhoulPet) Initialize() {
	ghoulPet.Claw = ghoulPet.registerClaw()
}

func (ghoulPet *GhoulPet) Reset(_ *core.Simulation) {
	ghoulPet.nextClawAt = 0
	if !ghoulPet.IsGuardian() {
		ghoulPet.uptimePercent = min(1, max(0, ghoulPet.dkOwner.Inputs.PetUptime))
	} else {
		ghoulPet.uptimePercent = 1.0
	}
}

func (ghoulPet *GhoulPet) ExecuteCustomRotation(sim *core.Simulation) {
	if ghoulPet.uptimePercent < 1.0 { // Apply uptime for permanent pet ghoul
		if sim.GetRemainingDurationPercent() < 1.0-ghoulPet.uptimePercent { // once fight is % completed, disable pet.
			ghoulPet.Pet.Disable(sim)
			return
		}
	}

	if ghoulPet.IsGuardian() && sim.CurrentTime < ghoulPet.nextClawAt {
		ghoulPet.WaitUntil(sim, ghoulPet.nextClawAt)
		return
	}

	// its AI only runs on its own update, and the energy an update regenerates comes after it
	if next := sim.NextServerTick(sim.CurrentTime); next > sim.CurrentTime {
		ghoulPet.WaitUntil(sim, next)
		return
	}

	if ghoulPet.CurrentFocus() < ghoulPet.Claw.DefaultCast.Cost {
		return
	}
	// PetAI::UpdateAI: a ghoul pet only autocasts from 75 energy
	if !ghoulPet.IsGuardian() && ghoulPet.CurrentFocus() < ghoulPetAutocastEnergy {
		return
	}

	ghoulPet.Claw.Cast(sim, ghoulPet.CurrentTarget)
	if ghoulPet.IsGuardian() {
		ghoulPet.nextClawAt = ghoulPet.clawTimer(sim)
	}
}

// clawTimer is CombatAI's schedule for a spell with no cooldown of its own: AI_DEFAULT_COOLDOWN plus
// rand() % that, run off the AI's event map, so it fires on a map update.
func (ghoulPet *GhoulPet) clawTimer(sim *core.Simulation) time.Duration {
	const aiDefaultCooldown = 5000
	delay := aiDefaultCooldown + int(sim.RandomFloat("Ghoul Claw Timer")*aiDefaultCooldown)
	return sim.NextServerTick(sim.CurrentTime + time.Duration(delay)*time.Millisecond)
}

// rise holds a freshly raised ghoul for Risen Ghoul Self Stun. npc_pet_dk_ghoul then attacks.
func (ghoulPet *GhoulPet) rise(sim *core.Simulation) {
	engageAt := sim.NextServerTick(sim.CurrentTime + risenGhoulStun)
	ghoulPet.AutoAttacks.CancelAutoSwing(sim)
	ghoulPet.nextClawAt = core.NeverExpires

	sim.AddPendingAction(&core.PendingAction{
		NextActionAt: engageAt,
		OnAction: func(sim *core.Simulation) {
			if ghoulPet.IsEnabled() {
				ghoulPet.engage(sim)
			}
		},
	})
}

func (ghoulPet *GhoulPet) engage(sim *core.Simulation) {
	ghoulPet.AutoAttacks.NotEngaged = false
	ghoulPet.AutoAttacks.EnableAutoSwing(sim)
	ghoulPet.nextClawAt = ghoulPet.clawTimer(sim)
	ghoulPet.WaitUntil(sim, ghoulPet.nextClawAt)
}

func (ghoulPet *GhoulPet) riseDefensive(sim *core.Simulation) {
	ghoulPet.AutoAttacks.NotEngaged = true
	ghoulPet.EnableWithTimeout(sim, ghoulPet, time.Second*40)
	ghoulPet.nextClawAt = core.NeverExpires
}

// dkPetHaste is spell_dk_pet_scaling's CalculateHasteAmount: the owner's melee attack speed as whole
// percent, worked in float32, and nothing from a slowed owner.
func dkPetHaste(ownerSwingSpeed float64) float64 {
	modSpeed := min(float32(1/ownerSwingSpeed), 1)
	return 1 + float64(int32((1/modSpeed-1)*100))/100
}

// dkGuardianImmunity is spell_dk_pet_scaling's on anything with 51996 but a pet: the risen ghoul
// guardian, the gargoyle, the army.
const dkGuardianImmunity = core.PetImmuneStats | core.PetImmuneAttackPower

// ghoulStatInheritance is spell_dk_pet_scaling's CalculateStatAmount: 70% of the owner's strength and
// 30% of his stamina, Ravenous Dead adding 20% a rank to each and Glyph of the Ghoul a flat 40, all
// whole percent. Pet Scaling - Master Spell 03 (67557) adds 30% of his intellect and spirit.
func (dk *Deathknight) ghoulStatInheritance() core.PetStatInheritance {
	glyphPct := int64(0)
	if dk.HasMajorGlyph(proto.DeathknightMajorGlyph_GlyphOfTheGhoul) {
		glyphPct = 40
	}
	ravenousDead := int64(dk.Talents.RavenousDead)
	strengthPct := float64(70 + 70*20*ravenousDead/100 + glyphPct)
	staminaPct := float64(30 + 30*20*ravenousDead/100 + glyphPct)

	// The owner's melee haste rating isn't inherited here: it reaches the ghoul through the 51996
	// carrier's 2 s resnapshot instead (SetupGhoul's OwnerHasteSource).
	return func(ownerStats stats.Stats) stats.Stats {
		return stats.Stats{
			stats.Stamina:   core.PetScalingPct(ownerStats[stats.Stamina], staminaPct),
			stats.Strength:  core.PetScalingPct(ownerStats[stats.Strength], strengthPct),
			stats.Intellect: core.PetScalingPct(ownerStats[stats.Intellect], 30),
			stats.Spirit:    core.PetScalingPct(ownerStats[stats.Spirit], 30),
		}
	}
}

// guardianGhoulStatInheritance is what Raise Dead's guardian and the army have of the owner: Pet Scaling
// - Master Spell 03's 30% of his intellect and spirit.
func (dk *Deathknight) guardianGhoulStatInheritance() core.PetStatInheritance {
	return func(ownerStats stats.Stats) stats.Stats {
		return stats.Stats{
			stats.Intellect: core.PetScalingPct(ownerStats[stats.Intellect], 30),
			stats.Spirit:    core.PetScalingPct(ownerStats[stats.Spirit], 30),
		}
	}
}

// calculatePct is CalculatePct on an int32 stat and a whole percent.
func calculatePct(stat float64, pct int64) float64 {
	return float64(int64(max(0, stat)) * pct / 100)
}

func (dk *Deathknight) armyGhoulStatInheritance() core.PetStatInheritance {
	return func(ownerStats stats.Stats) stats.Stats {
		return stats.Stats{
			stats.Stamina: ownerStats[stats.Stamina] * 0.2,
			// CalculatePct(int32, 6.5f)
			stats.AttackPower: math.Trunc(math.Trunc(max(0, ownerStats[stats.AttackPower])) * 6.5 / 100),
		}
	}
}

func (ghoulPet *GhoulPet) registerClaw() *core.Spell {
	return ghoulPet.RegisterSpell(core.SpellConfig{
		ActionID:    core.ActionID{SpellID: 47468},
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagMeleeMetrics | core.SpellFlagIncludeTargetBonusDamage,

		FocusCost: core.FocusCostOptions{
			Cost: 40,
		},

		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: time.Second,
			},
			IgnoreHaste: true,
		},

		DamageMultiplier: 1,
		CritMultiplier:   2,
		ThreatMultiplier: 1,

		Direct: core.SpellEffect{Effect: 0, WeaponPct: 1.5},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			baseDamage := core.ApplyPct(spell.MHStrikeDamage(sim, spell.MeleeAttackPower()),
				spell.Direct.WeaponPct)

			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeMeleeSpecialHitAndCrit)
		},
	})
}
