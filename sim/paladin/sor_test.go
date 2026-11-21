package paladin

import "testing"

// 25742's base damage is rounded, not floored, and only whole points of spell power count.
func TestSealOfRighteousnessDamageRounds(t *testing.T) {
	for _, tc := range []struct {
		speed, attackPower, spellPower, want float64
	}{
		{1.8, 1000, 0, 40},
		{2.0, 1000, 10.9, 45},
		{3.0, 1001, 0, 66},
		{3.5, 1000, 0, 77},
		{2.0, 1000.6, 11, 45},
		{2.0, 0, 5.9, 0},
	} {
		if got := sealOfRighteousnessDamage(tc.speed, tc.attackPower, tc.spellPower); got != tc.want {
			t.Errorf("speed %v, attack power %v, spell power %v: %v, want %v", tc.speed, tc.attackPower, tc.spellPower, got, tc.want)
		}
	}
}
