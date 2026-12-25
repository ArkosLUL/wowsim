package core

import (
	"fmt"
	"slices"
)

// AddHealingDonePct puts a SPELL_AURA_MOD_HEALING_DONE_PERCENT (aura 136) aura of pct percent on the unit, and
// RemoveHealingDonePct takes it off. Only a hot's amount reads them (Dot.SnapshotHot): a class's direct heals
// carry their healing done talents in their own multipliers.
func (unit *Unit) AddHealingDonePct(pct int32) {
	if pct != 0 {
		unit.healingDonePcts = append(unit.healingDonePcts, pct)
	}
}

func (unit *Unit) RemoveHealingDonePct(pct int32) {
	if pct == 0 {
		return
	}
	i := slices.Index(unit.healingDonePcts, pct)
	if i == -1 {
		panic(fmt.Sprintf("%s has no %d%% healing done aura to take off", unit.Label, pct))
	}
	unit.healingDonePcts = slices.Delete(unit.healingDonePcts, i, i+1)
}

// HealingDonePctMultiplier is Unit::GetTotalAuraMultiplier(SPELL_AURA_MOD_HEALING_DONE_PERCENT): each aura's AddPct
// in turn, in float32.
func (unit *Unit) HealingDonePctMultiplier() float32 {
	m := float32(1)
	for _, pct := range unit.healingDonePcts {
		// explicit float32 so Go can't fuse it into an FMA: the server rounds the product on its own
		m += float32(m*float32(pct)) / 100
	}
	return m
}

// SnapshotHot sets the hot's tick to its aura's whole amount as Unit::SpellHealingBonusDone returns it: the base ×
// the caster's healing done percents in float32, × multiplier, which is its SPELLMOD_DOT percents, + their flat
// part. The percents he has as the hot goes on or refreshes hold for all its ticks (AuraEffect::CalculatePeriodicData).
func (dot *Dot) SnapshotHot(base, multiplier, flat float64) {
	amount := float32(base)
	if !dot.Spell.Flags.Matches(SpellFlagIgnoreAttackerModifiers) {
		amount *= dot.Spell.Unit.HealingDonePctMultiplier()
	}
	dot.SnapshotBaseDamage = wholeHeal(float64(amount)*multiplier + flat)
	dot.SnapshotAttackerMultiplier = 1
}

// HotTickHealing is what a tick of the hot heals for as its caster deals it, before the target's terms, for
// a script that reads the aura's amount (Swiftmend, Empowered Renew).
func (dot *Dot) HotTickHealing() float64 {
	return wholeHeal(dot.SnapshotBaseDamage * dot.SnapshotAttackerMultiplier)
}
