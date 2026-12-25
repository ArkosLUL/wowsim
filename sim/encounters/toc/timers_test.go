package toc_test

import (
	"math"
	"testing"
	"time"

	googleProto "google.golang.org/protobuf/proto"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/encounters/toc"
	"github.com/wowsims/wotlk/sim/mage"
)

func init() {
	toc.Register()
	mage.RegisterMage()
}

func bossSim(t *testing.T, id int32, seed int64, seconds float64) *core.Simulation {
	t.Helper()
	preset := core.GetPresetTargetWithID(id)
	if preset == nil {
		t.Fatalf("no preset target %d", id)
	}
	raid := core.SinglePlayerRaidProto(&proto.Player{
		Race:      proto.Race_RaceTroll,
		Class:     proto.Class_ClassMage,
		Equipment: &proto.EquipmentSpec{},
		Consumes:  &proto.Consumes{},
		Spec:      &proto.Player_Mage{Mage: &proto.Mage{Options: &proto.Mage_Options{}}},
		Rotation:  core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": []}`),
	}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.Tanks = []*proto.UnitReference{{Type: proto.UnitReference_Player, Index: 0}}
	sim := core.NewSim(&proto.RaidSimRequest{
		SimOptions: &proto.SimOptions{RandomSeed: seed, IsTest: true, Iterations: 1},
		Raid:       raid,
		Encounter: &proto.Encounter{
			Duration: seconds,
			Targets:  []*proto.Target{googleProto.Clone(preset.Config).(*proto.Target)},
		},
	})
	sim.Reset()
	sim.PrePull()
	if sim.Encounter.Targets[0].CurrentTarget == nil {
		t.Fatal("the boss has no one to hit")
	}
	return sim
}

func castCount(spell *core.Spell) (casts int32) {
	for _, metrics := range spell.SpellMetrics {
		casts += metrics.Casts
	}
	return casts
}

func expectTimes(t *testing.T, what string, got, want []time.Duration) {
	t.Helper()
	if len(got) < len(want) {
		t.Fatalf("%s at %v, want %v", what, got, want)
	}
	for i := range want {
		if (got[i] - want[i]).Abs() > 150*time.Millisecond {
			t.Errorf("%s at %v, want %v", what, got, want)
			return
		}
	}
}

func seconds(values ...float64) (out []time.Duration) {
	for _, value := range values {
		out = append(out, core.DurationFromSeconds(value))
	}
	return out
}

// boss_gormokAI: Impale at 11 s and every 11 s, Staggering Stomp at 16 s and every 21 s, a snobold thrown at 21 s
// and every 21 s while one of the four is left. Rising Anger comes as Jump to Hand runs out.
func TestGormokTimers(t *testing.T) {
	sim := bossSim(t, 34796, 1, 130)
	boss := sim.Encounter.Targets[0]
	ai := boss.AI.(*toc.Gormok25HAI)

	var impales, stomps, angers, throwSwings []time.Duration
	var impaleStacks int32
	seenImpales, seenStomps, seenAnger := int32(0), int32(0), int32(0)
	for !sim.Step() {
		if n := castCount(ai.Impale); n != seenImpales {
			seenImpales = n
			impales = append(impales, sim.CurrentTime)
			dot := ai.Impale.Dot(boss.CurrentTarget)
			impaleStacks = max(impaleStacks, dot.GetStacks())
			if left := dot.RemainingDuration(sim); (left - 45*time.Second).Abs() > 100*time.Millisecond {
				t.Errorf("Impale lasts %v, want 45 s", left)
			}
		}
		if n := castCount(ai.StaggeringStomp); n != seenStomps {
			seenStomps = n
			stomps = append(stomps, sim.CurrentTime)
		}
		if n := ai.RisingAngerAura.GetStacks(); n != seenAnger {
			seenAnger = n
			angers = append(angers, sim.CurrentTime)
		}
		for i := range 4 {
			throw := time.Duration(i+1) * 21 * time.Second
			if sim.CurrentTime < throw || sim.CurrentTime > throw+900*time.Millisecond {
				continue
			}
			if len(throwSwings) == i {
				throwSwings = append(throwSwings, 0)
			}
			throwSwings[i] = boss.AutoAttacks.NextAttackAt()
		}
	}

	expectTimes(t, "Impale", impales, seconds(11, 22, 33, 44, 55, 66, 77, 88))
	expectTimes(t, "Staggering Stomp", stomps, seconds(16.5, 37.5, 58.5, 79.5, 100.5))
	expectTimes(t, "Rising Anger", angers, seconds(23.5, 44.5, 65.5, 86.5))
	expectTimes(t, "the swing after a throw", throwSwings, seconds(24, 45, 66, 87))
	if len(angers) != 4 || !ai.RisingAngerAura.IsActive() && seenAnger != 4 {
		t.Errorf("Rising Anger went up %d times to %d stacks, want the four snobolds to leave 4", len(angers), seenAnger)
	}
	if impaleStacks != 10 {
		t.Errorf("Impale got to %d stacks, want 10", impaleStacks)
	}
}

// boss_anubarak_trialAI rolls Freezing Slash's next cast uniformly from 21 to 28 s, the first one included.
func TestAnubarakRollsFreezingSlashFrom21To28Seconds(t *testing.T) {
	var gaps []float64
	for seed := range int64(40) {
		sim := bossSim(t, 34564, seed+1, 300)
		slash := sim.Encounter.Targets[0].AI.(*toc.Anub25HAI).FreezingSlash
		seen, last := int32(0), time.Duration(0)
		for !sim.Step() {
			if n := castCount(slash); n != seen {
				seen = n
				gaps = append(gaps, (sim.CurrentTime - last).Seconds())
				last = sim.CurrentTime
			}
		}
	}

	low, high, sum := math.Inf(1), math.Inf(-1), 0.0
	for _, gap := range gaps {
		low, high, sum = min(low, gap), max(high, gap), sum+gap
	}
	if low < 21 || low > 21.3 || high > 28 || high < 27.7 {
		t.Errorf("Freezing Slash comes %.2f to %.2f s apart, want 21 to 28 s", low, high)
	}
	if mean := sum / float64(len(gaps)); math.Abs(mean-24.5) > 0.4 {
		t.Errorf("Freezing Slash comes %.2f s apart on average over %d casts, want 24.5 s", mean, len(gaps))
	}
}
