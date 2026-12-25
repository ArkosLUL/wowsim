package azerothcore

import (
	"database/sql"
	"testing"
)

// A NULL column means "not overridden" in DBCDatabaseLoader, a 0 overrides.
func TestOverrideSpellKeepsClientValues(t *testing.T) {
	client := &SpellEntry{ID: 65019, Name: "Mjolnir Runestone", Description: "Increases armor penetration rating by $s1 for $d.",
		Stances: 0x91, ProcChance: 15, RecoveryTime: 1000, EffectBasePoints: [3]int32{600, 7}}
	row := spellDBCRow{id: 65019}
	set := func(field *int32, value int32) {
		for i, f := range client.dbcNumbers() {
			if f == field {
				row.numbers[i] = sql.NullInt32{Int32: value, Valid: true}
			}
		}
	}
	set(&client.EffectBasePoints[0], 664)
	set(&client.RecoveryTime, 0)
	row.texts[2] = sql.NullString{String: "Custom aura text", Valid: true}

	got := overrideSpell(client, row)
	if got.EffectBasePoints[0] != 664 || got.RecoveryTime != 0 {
		t.Errorf("numbers not taken from spell_dbc: %+v", got)
	}
	if got.EffectBasePoints[1] != 7 || got.ProcChance != 15 || got.Stances != 0x91 {
		t.Errorf("a NULL column replaced the client's number: %+v", got)
	}
	if got.Name != client.Name || got.Description != client.Description {
		t.Errorf("empty spell_dbc text replaced the client text: %+v", got)
	}
	if got.AuraDescription != "Custom aura text" {
		t.Errorf("spell_dbc text not applied: %q", got.AuraDescription)
	}

	row.id = 900001
	if got := overrideSpell(nil, row); got.ID != 900001 || got.EffectBasePoints != [3]int32{664} || got.ProcChance != 0 {
		t.Errorf("server-only spell: %+v, want the row with 0 for a NULL", got)
	}
}

func TestOverrideCreateSpellKeepsClientValues(t *testing.T) {
	c := &catalogDBC{spells: map[int32]*createSpellColumns{
		1: {name: "Bold Cardinal Ruby", effects: [3]int32{SpellEffectCreateItem}, itemTypes: [3]int32{40111}, reagents: [spellReagentSlots]int32{36919}, counts: [spellReagentSlots]int32{1}},
	}}
	numbers := make([]sql.NullInt32, len((&createSpellColumns{}).numbers()))
	c.overrideCreateSpell(1, "", numbers)
	if s, ok := c.spells[1].createSpell(1); !ok || s.Name != "Bold Cardinal Ruby" || len(s.Creates) != 1 || s.Creates[0] != 40111 || len(s.Reagents) != 1 {
		t.Errorf("a row of NULLs changed the spell: %+v, %v", s, ok)
	}

	const itemType1 = 3
	numbers[itemType1] = sql.NullInt32{Int32: 40112, Valid: true}
	c.overrideCreateSpell(1, "", numbers)
	if s, _ := c.spells[1].createSpell(1); len(s.Creates) != 1 || s.Creates[0] != 40112 {
		t.Errorf("creates %v, want the row's 40112", s.Creates)
	}
	c.overrideCreateSpell(2, "New", numbers)
	if _, ok := c.spells[2].createSpell(2); ok {
		t.Error("a new row whose effect is NULL creates an item")
	}
}

func TestItemSpellCooldownMs(t *testing.T) {
	for _, tc := range []struct {
		cooldown, category, want int32
	}{
		{-1, -1, -1},
		{120000, -1, 120000},
		{-1, 60000, 60000},
		{30000, 60000, 60000},
		{0, -1, 0},
	} {
		s := ItemSpell{Cooldown: tc.cooldown, CategoryCooldown: tc.category}
		if got := s.CooldownMs(); got != tc.want {
			t.Errorf("CooldownMs(%d, %d) = %d, want %d", tc.cooldown, tc.category, got, tc.want)
		}
	}
}
