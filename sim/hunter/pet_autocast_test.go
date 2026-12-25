package hunter

import (
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	googleProto "google.golang.org/protobuf/proto"
)

// autocastHunter is a started fight with a beast mastery hunter's pet, nothing worn and nothing pressed.
func autocastHunter(t *testing.T, petType proto.Hunter_Options_PetType, debuffs *proto.Debuffs, petTalents *proto.HunterPetTalents, playerbot bool) (*core.Simulation, *Hunter) {
	t.Helper()
	options := googleProto.Clone(PlayerOptionsBasic.Hunter.Options).(*proto.Hunter_Options)
	options.PetType = petType
	if petTalents != nil {
		options.PetTalents = petTalents
	}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 300
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid: core.SinglePlayerRaidProto(&proto.Player{
			Race:          proto.Race_RaceOrc,
			Class:         proto.Class_ClassHunter,
			Equipment:     core.GetGearSet("../../ui/hunter/gear_sets", "p1_sv").GearSet,
			Spec:          &proto.Player_Hunter{Hunter: &proto.Hunter{Options: options}},
			Rotation:      core.APLRotationFromJsonString(`{"type":"TypeAPL","priorityList":[]}`),
			TalentsString: BMTalents,
			Playerbot:     playerbot,
		}, &proto.PartyBuffs{}, &proto.RaidBuffs{}, debuffs),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101},
	})
	return sim, sim.Raid.Parties[0].Players[0].(*Hunter)
}

// Spell::CanAutoCast refuses a pet ability that deals no damage of its own while its aura is on the target. With
// Longevity 3 the cooldown is 7 s, under Poison Spit's 8 s, Spore Cloud's 9 s and Scorpid Poison's 10 s.
func TestPetDotsWaitForTheirAura(t *testing.T) {
	for _, c := range []struct {
		name string
		pet  proto.Hunter_Options_PetType
		dot  func(spell *core.Spell, target *core.Unit) *core.Dot
	}{
		{"Poison Spit", proto.Hunter_Options_Serpent, (*core.Spell).Dot},
		{"Scorpid Poison", proto.Hunter_Options_Scorpid, (*core.Spell).Dot},
		{"Spore Cloud", proto.Hunter_Options_SporeBat, func(spell *core.Spell, _ *core.Unit) *core.Dot { return spell.AOEDot() }},
	} {
		sim, hunter := autocastHunter(t, c.pet, &proto.Debuffs{}, nil, false)
		if hunter.Talents.Longevity != 3 {
			t.Fatalf("Longevity %d", hunter.Talents.Longevity)
		}
		pet := hunter.pet
		target := sim.GetTargetUnit(0)
		casts, early := 0, 0
		var expires time.Duration
		pet.RegisterAura(core.Aura{
			Label:    "autocast test",
			Duration: core.NeverExpires,
			OnReset:  func(aura *core.Aura, sim *core.Simulation) { aura.Activate(sim) },
			OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
				if spell == pet.specialAbility {
					casts++
					if expires > sim.CurrentTime {
						early++
					}
				}
			},
		})
		sim.Reset()
		sim.PrePull()
		for {
			if dot := c.dot(pet.specialAbility, target); dot.IsActive() {
				expires = dot.ExpiresAt()
			}
			if sim.Step() {
				break
			}
		}
		if casts < 15 || early > 0 {
			t.Errorf("%s: %d casts, %d with its dot still up, want none of those", c.name, casts, early)
		}
	}
}

// Spore Cloud's armor aura is in Minor Armor Debuffs (spell_group 1019), so a stronger one, Faerie Fire's 5% to its 3%,
// keeps it from being autocast.
func TestSporeCloudWaitsForAStrongerArmorDebuff(t *testing.T) {
	sim, hunter := autocastHunter(t, proto.Hunter_Options_SporeBat, &proto.Debuffs{FaerieFire: proto.TristateEffect_TristateEffectRegular}, nil, false)
	sim.Reset()
	sim.PrePull()
	for !sim.Step() {
	}
	if casts := hunter.pet.specialAbility.SpellMetrics[sim.GetTargetUnit(0).UnitIndex].Casts + hunter.pet.specialAbility.SpellMetrics[hunter.pet.UnitIndex].Casts; casts != 0 {
		t.Errorf("%d Spore Clouds under Faerie Fire, want none", casts)
	}
}

// Spell::CanAutoCast gives Roar of Recovery (53517) to an owner at 20% mana or less. That's when a bot gets it; a
// player can press it himself.
func TestRoarOfRecoveryAtLowManaForABot(t *testing.T) {
	for _, c := range []struct {
		playerbot bool
		mana      float64
		want      bool
	}{{true, 0.21, false}, {true, 0.19, true}, {false, 0.59, true}, {false, 0.61, false}} {
		talents := googleProto.Clone(PlayerOptionsBasic.Hunter.Options.PetTalents).(*proto.HunterPetTalents)
		talents.RoarOfRecovery = true
		sim, hunter := autocastHunter(t, proto.Hunter_Options_Wolf, &proto.Debuffs{}, talents, c.playerbot)
		sim.Reset()
		sim.PrePull()
		for sim.CurrentTime < time.Second && !sim.Step() {
		}
		hunter.SpendMana(sim, hunter.CurrentMana()-hunter.MaxMana()*c.mana, hunter.NewManaMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionManaRegen}))
		roar := hunter.GetSpell(core.ActionID{SpellID: 53517})
		if got := roar.CanCast(sim, sim.GetTargetUnit(0)); got != c.want {
			t.Errorf("bot %v at %.0f%% mana: Roar of Recovery ready %v, want %v", c.playerbot, c.mana*100, got, c.want)
		}
	}
}
