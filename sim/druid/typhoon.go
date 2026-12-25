package druid

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// TyphoonDamageActionID is the spell Typhoon's cast (61384) triggers to deal its damage
// (spells_auto_gen.go: 61384 effect1 triggers 53227), and the id whose own binary flag governs its
// hit roll.
var TyphoonDamageActionID = core.ActionID{SpellID: 53227}

func (druid *Druid) registerTyphoonSpell() {
	if !druid.Talents.Typhoon {
		return
	}

	// the damage spell's third effect slows the target for 6 s (MECHANIC_SNARE), where it takes snares
	snares := druid.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		if target.ImmuneToMechanic(core.MechanicSnare) {
			return nil
		}
		return target.GetOrRegisterAura(core.Aura{
			Label:    "Typhoon by " + druid.Label,
			Tag:      core.SnareAuraTag,
			Duration: time.Second * 6,
		})
	})

	typhoonDamage := druid.RegisterSpell(Any, core.SpellConfig{
		ActionID:     TyphoonDamageActionID,
		SpellSchool:  core.SpellSchoolNature,
		ProcMask:     core.ProcMaskSpellDamage,
		Flags:        core.SpellFlagNoOnCastComplete | SpellFlagOmenTrigger | SpellFlagNaturesGrace,
		MissileSpeed: 30,

		DamageMultiplier: spellModDamage(0.15 * float64(druid.Talents.GaleWinds)),
		ThreatMultiplier: 1,
		// critCapable in the spelldump, so a crit pays the full spell multiplier, not 1x
		CritMultiplier: druid.DefaultSpellCritMultiplier(),

		Direct: core.SpellEffect{Effect: 1, Min: 1190, Max: 1190, SP: 0.193},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			baseDamage := spell.Direct.Roll(sim) + core.PowerBonus(spell.Direct.SP, spell.SpellPower())
			spell.AoECapUnits = len(sim.Encounter.Targets)
			results := make([]*core.SpellResult, len(sim.Encounter.TargetUnits))
			crit := false
			for i, aoeTarget := range sim.Encounter.TargetUnits {
				results[i] = spell.CalcDamage(sim, aoeTarget, baseDamage, spell.OutcomeMagicHitAndCrit)
				crit = crit || results[i].DidCrit()
			}
			if crit {
				druid.rollNaturesGrace(sim)
			}
			spell.WaitTravelTime(sim, func(sim *core.Simulation) {
				for _, result := range results {
					spell.DealDamage(sim, result)
					if snare := snares.Get(result.Target); snare != nil && result.Landed() {
						snare.Activate(sim)
					}
				}
			})
		},
	})

	druid.Typhoon = druid.RegisterSpell(Humanoid|Moonkin, core.SpellConfig{
		ActionID:     core.ActionID{SpellID: 61384},
		SpellSchool:  core.SpellSchoolNature,
		ProcMask:     core.ProcMaskEmpty,
		Flags:        core.SpellFlagAPL,
		MissileSpeed: 27,

		ManaCost: core.ManaCostOptions{
			BaseCost:   0.25,
			Multiplier: 1,
		},
		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
			CD: core.Cooldown{
				Timer:    druid.NewTimer(),
				Duration: time.Second * (20 - core.TernaryDuration(druid.HasMajorGlyph(proto.DruidMajorGlyph_GlyphOfMonsoon), 3, 0)),
			},
		},

		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			// the trigger fires at launch (Spell::EffectTriggerSpell), so this cast's own travel
			// delays nothing: the damage waits on 53227's
			typhoonDamage.Cast(sim, target)
		},
	})
}
