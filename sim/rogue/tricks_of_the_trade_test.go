package rogue

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// spell_rog_tricks_of_the_trade_aura::CheckProc: 57934 waits for a hit that deals damage, or for a spell with a
// periodic damage aura, and only then starts the threat transfer (59628).
func TestTricksOfTheTradeWaitsForDamage(t *testing.T) {
	sim, rogue, target := poisonRogue(t, AssassinationTalents, &proto.Debuffs{})
	rogue.AddStatsDynamic(sim, stats.Stats{stats.MeleeHit: 1e4, stats.Expertise: 1e4})
	waiting, transfer := rogue.GetAura("TricksOfTheTradeApplication"), rogue.GetAura("TricksOfTheTradeThreatTransfer")
	rogue.AddComboPoints(sim, 5, rogue.NewComboPointMetrics(rogue.Feint.ActionID))

	waiting.Activate(sim)
	rogue.Feint.SkipCastAndApplyEffects(sim, target)
	rogue.ExposeArmor.SkipCastAndApplyEffects(sim, target)
	if !rogue.ExposeArmorAuras.Get(target).IsActive() {
		t.Fatal("Expose Armor didn't land")
	}
	if !waiting.IsActive() || transfer.IsActive() {
		t.Fatalf("after a Feint and an Expose Armor 57934 is up: %v, 59628: %v; want it waiting still", waiting.IsActive(), transfer.IsActive())
	}
	rogue.AutoAttacks.MHAuto().SkipCastAndApplyEffects(sim, target)
	if waiting.IsActive() || !transfer.IsActive() {
		t.Errorf("after a white hit 57934 is up: %v, 59628: %v; want only 59628", waiting.IsActive(), transfer.IsActive())
	}

	transfer.Deactivate(sim)
	waiting.Activate(sim)
	rogue.AddComboPoints(sim, 5, rogue.NewComboPointMetrics(rogue.Feint.ActionID))
	rogue.Rupture.SkipCastAndApplyEffects(sim, target)
	if waiting.IsActive() || !transfer.IsActive() {
		t.Errorf("after a Rupture went on 57934 is up: %v, 59628: %v; want only 59628", waiting.IsActive(), transfer.IsActive())
	}
}
