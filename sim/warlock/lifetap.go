package warlock

import (
	"math"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// lifeTapMana is spell_warl_life_tap's HandleDummy at level 80, where rank 8's downranking factor is 1:
// the base plus half the spell power (an int32 there), rounded, then Improved Life Tap's percent added in
// whole mana.
func lifeTapMana(spellPower float64, improvedLifeTapPct float32) float64 {
	mana := math.Round(2000 + 0.5*math.Trunc(spellPower+1e-6))
	return mana + float64(int32(float32(mana)*improvedLifeTapPct/100))
}

func (warlock *Warlock) registerLifeTapSpell() {
	actionID := core.ActionID{SpellID: 57946}
	improvedLifeTap := 10 * float32(warlock.Talents.ImprovedLifeTap)
	manaMetrics := warlock.NewManaMetrics(actionID)

	var petManaMetrics *core.ResourceMetrics
	if warlock.Talents.ManaFeed && warlock.Pet != nil {
		petManaMetrics = warlock.Pet.NewManaMetrics(actionID)
	}

	warlock.LifeTap = warlock.RegisterSpell(core.SpellConfig{
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolShadow,
		ProcMask:    core.ProcMaskSpellDamage,
		Flags:       core.SpellFlagAPL,

		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				GCD: core.GCDDefault,
			},
		},

		ThreatMultiplier: 1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.LandOn(sim, &warlock.Unit)
			restore := lifeTapMana(warlock.GetStat(stats.SpellPower), improvedLifeTap)
			warlock.AddMana(sim, restore, manaMetrics)

			if warlock.Talents.ManaFeed && warlock.Pet != nil {
				warlock.Pet.AddMana(sim, restore, petManaMetrics)
			}
			if warlock.GlyphOfLifeTapAura != nil {
				warlock.GlyphOfLifeTapAura.Activate(sim)
			}
		},
	})
}
