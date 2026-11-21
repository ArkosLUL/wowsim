package warlock

import "testing"

// Whole mana: half a point of spell power rounds up, and Improved Life Tap adds a truncated percent of that.
func TestLifeTapMana(t *testing.T) {
	for _, tc := range []struct {
		spellPower float64
		improved   float32
		want       float64
	}{
		{0, 0, 2000},
		{520, 0, 2260},
		{520, 20, 2712},
		{521, 0, 2261},
		{521, 20, 2713},
		{521, 10, 2487},
		{2999.9999999, 0, 3500},
	} {
		if got := lifeTapMana(tc.spellPower, tc.improved); got != tc.want {
			t.Errorf("spell power %v, Improved Life Tap %v%%: %v mana, want %v", tc.spellPower, tc.improved, got, tc.want)
		}
	}
}
