package mage

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
)

// spell_mage_cold_snap resets each of the mage's frost spells with a GetRecoveryTime, the larger of the own and the
// category cooldown: Deep Freeze (44572) has only the category's 30 s.
func TestColdSnapResetsDeepFreeze(t *testing.T) {
	sim, mage, target := gearlessSim(t, FrostTalents, PlayerOptionsFire, nil)
	if mage.DeepFreeze == nil || !mage.Talents.ColdSnap {
		t.Fatal("no Deep Freeze or Cold Snap")
	}
	mage.DeepFreeze.CD.Use(sim)
	if mage.DeepFreeze.CD.IsReady(sim) {
		t.Fatal("Deep Freeze has no cooldown")
	}
	mage.GetSpell(core.ActionID{SpellID: 11958}).SkipCastAndApplyEffects(sim, target)
	if !mage.DeepFreeze.CD.IsReady(sim) {
		t.Errorf("Deep Freeze is ready %v after Cold Snap", mage.DeepFreeze.CD.TimeToReady(sim))
	}
}
