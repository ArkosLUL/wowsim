package wotlk_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
	"github.com/wowsims/wotlk/sim/priest/healing"
	"github.com/wowsims/wotlk/sim/warlock"
)

func init() {
	warlock.RegisterWarlock()
}

// oneItemSim is one player wearing only the item, against two bosses it never misses, with two dummies to heal.
func oneItemSim(t *testing.T, player *proto.Player, slot proto.ItemSlot, item int32) *core.Simulation {
	t.Helper()
	items := make([]*proto.ItemSpec, proto.ItemSlot_ItemSlotRanged+1)
	for i := range items {
		items[i] = &proto.ItemSpec{}
	}
	items[slot] = &proto.ItemSpec{Id: item}
	player.Equipment = &proto.EquipmentSpec{Items: items}
	player.Consumes = &proto.Consumes{}
	player.Rotation = core.APLRotationFromJsonString(`{"type": "TypeAPL", "priorityList": []}`)
	raid := core.SinglePlayerRaidProto(player, &proto.PartyBuffs{}, &proto.RaidBuffs{}, &proto.Debuffs{})
	raid.TargetDummies = 2
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Targets = []*proto.Target{core.NewDefaultTarget(), core.NewDefaultTarget()}
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       raid,
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: 1, IsTest: true, RandomSeed: 101},
	})
	sim.Reset()
	sim.Raid.Parties[0].Players[0].GetCharacter().AddStatDynamic(sim, stats.SpellHit, 1000)
	return sim
}

func healingPriest(talents string) *proto.Player {
	return &proto.Player{
		Race:          proto.Race_RaceUndead,
		Class:         proto.Class_ClassPriest,
		Spec:          &proto.Player_HealingPriest{HealingPriest: &proto.HealingPriest{Options: &proto.HealingPriest_Options{}}},
		TalentsString: talents,
	}
}

// procShare is the share of n events that proc the trigger aura, its cooldown never holding one back: proc is the
// buff it puts up, by label or by id, or the spell it casts.
func procShare(sim *core.Simulation, trigger, label string, proc core.ActionID, n int, event func(i int)) float64 {
	character := sim.Raid.Parties[0].Players[0].GetCharacter()
	icd := character.GetAura(trigger).Icd
	buff, spell := character.GetAura(label), character.GetSpell(proc)
	if buff == nil {
		buff = character.GetAuraByID(proc)
	}
	casts := func() (n int32) {
		for _, metrics := range spell.SpellMetrics {
			n += metrics.Casts
		}
		return n
	}
	procs := 0
	for i := range n {
		if icd != nil {
			icd.Reset()
		}
		if buff != nil {
			buff.Deactivate(sim)
			event(i)
			if buff.IsActive() {
				procs++
			}
			continue
		}
		before := casts()
		event(i)
		procs += int(casts() - before)
	}
	return float64(procs) / float64(n)
}

// Unit::ProcSkillsAndAuras runs once for every target a cast lands on, and again for a tick, and spell_proc's proc
// flags pick by damage class and by friend or foe: 60063, 60482 and 64714 take a landing that deals nothing, and
// spell_item_proc_on_hot_cast lets the healing trinkets take one only from a hot that costs mana. A triggered cast
// rolls those with SPELL_ATTR3_CAN_PROC_FROM_PROCS.
func TestTrinketsRollOnLandings(t *testing.T) {
	const casts = 1500
	for _, c := range []struct {
		name    string
		item    int32
		trigger string
		proc    core.ActionID
		chance  float64
		// the landings below that roll it
		rolls string
	}{
		{"Sundial of the Exiled", 40682, "Sundial of the Exiled", core.ActionID{SpellID: 60064}, .1, "mind blast, pain"},
		{"Mithril Pocketwatch", 49076, "Mithril Pocketwatch", core.ActionID{SpellID: 60064}, .1, "mind blast, pain"},
		{"Flare of the Heavens", 45518, "Flare of the Heavens", core.ActionID{SpellID: 64713}, .1, "mind blast, pain"},
		{"Pendulum of Telluric Currents", 37264, "Pendulum of Telluric Currents", core.ActionID{SpellID: 60483}, .15, "mind blast, pain, pain tick"},
		{"Je'Tze's Bell", 37835, "Je'Tze's Bell", core.ActionID{SpellID: 49623}, .1, "mind blast, pain tick, flash heal, renew, renew tick, empowered renew"},
		{"Embrace of the Spider", 39229, "Embrace of the Spider", core.ActionID{SpellID: 60492}, .1, "mind blast, flash heal, renew"},
		{"Spark of Life", 37657, "Spark of Life", core.ActionID{SpellID: 60520}, .1, "mind blast, flash heal, renew, empowered renew"},
		{"Show of Faith", 45535, "Show of Faith", core.ActionID{SpellID: 64739}, .1, "mind blast, pain tick, flash heal, renew, renew tick"},
		{"Sif's Remembrance", 45929, "Sif's Remembrance", core.ActionID{SpellID: 65003}, .1, "mind blast, pain tick, flash heal, renew, renew tick"},
		{"Soul Preserver", 37111, "Soul Preserver Trigger", core.ActionID{ItemID: 37111}, .02, "flash heal, renew, empowered renew"},
	} {
		sim := oneItemSim(t, healingPriest(""), proto.ItemSlot_ItemSlotTrinket1, c.item)
		priest := sim.Raid.Parties[0].Players[0].(*healing.HealingPriest)
		empoweredSim := oneItemSim(t, healingPriest("05032031103-234051032002152530304011051"), proto.ItemSlot_ItemSlotTrinket1, c.item)
		empowered := empoweredSim.Raid.Parties[0].Players[0].(*healing.HealingPriest)

		cast := func(sim *core.Simulation, spell *core.Spell, targets []*core.Unit) func(int) {
			// a cast lands once a target and moment, so two casts in a row go on two targets
			return func(i int) { spell.SkipCastAndApplyEffects(sim, targets[i%2]) }
		}
		friends := func(sim *core.Simulation) []*core.Unit {
			var units []*core.Unit
			for _, unit := range sim.Raid.AllUnits {
				if unit.Type == core.PlayerUnit {
					units = append(units, unit)
				}
			}
			return units[1:3]
		}
		enemies := sim.Encounter.TargetUnits
		tick := func(dot *core.Dot) func(int) {
			dot.Apply(sim)
			return func(int) { dot.TickOnce(sim) }
		}
		for _, friend := range friends(empoweredSim) {
			empowered.Renew.Hot(friend).Apply(empoweredSim)
		}
		for _, l := range []struct {
			name  string
			sim   *core.Simulation
			event func(int)
		}{
			{"mind blast", sim, cast(sim, priest.MindBlast, enemies)},
			{"pain", sim, cast(sim, priest.ShadowWordPain, enemies)},
			{"pain tick", sim, tick(priest.ShadowWordPain.Dot(enemies[0]))},
			{"flash heal", sim, cast(sim, priest.FlashHeal, friends(sim))},
			{"renew", sim, cast(sim, priest.Renew, friends(sim))},
			{"renew tick", sim, tick(priest.Renew.Hot(friends(sim)[0]))},
			{"shield", sim, cast(sim, priest.PowerWordShield, friends(sim))},
			{"empowered renew", empoweredSim, cast(empoweredSim, empowered.EmpoweredRenew, friends(empoweredSim))},
		} {
			want := core.TernaryFloat64(slices.Contains(strings.Split(c.rolls, ", "), l.name), c.chance, 0)
			if got := procShare(l.sim, c.trigger, "", c.proc, casts, l.event); got < want*.5 || got > want*1.5 {
				t.Errorf("%s: %.3f procs per %s, want about %.2f", c.name, got, l.name, want)
			}
		}
	}
}

// Corruption (47813) deals nothing as it lands.
func TestFlareOfTheHeavensRollsOnADotGoingOn(t *testing.T) {
	sim := oneItemSim(t, &proto.Player{
		Race:          proto.Race_RaceUndead,
		Class:         proto.Class_ClassWarlock,
		Spec:          &proto.Player_Warlock{Warlock: &proto.Warlock{Options: &proto.Warlock_Options{}}},
		TalentsString: "2350002030023510253500331151--550000051",
	}, proto.ItemSlot_ItemSlotTrinket1, 45518)
	lock := sim.Raid.Parties[0].Players[0].(*warlock.Warlock)
	enemies := sim.Encounter.TargetUnits
	got := procShare(sim, "Flare of the Heavens", "", core.ActionID{SpellID: 64713}, 1500, func(i int) {
		lock.Corruption.SkipCastAndApplyEffects(sim, enemies[i%2])
	})
	if got < .05 || got > .15 {
		t.Errorf("%.3f procs per Corruption, want about 0.1", got)
	}
}

// 64415 asks for HealInfo::GetEffectiveHeal: a heal that gives no health never procs Val'anyr, however big it is.
func TestValanyrNeedsAnEffectiveHeal(t *testing.T) {
	sim := oneItemSim(t, healingPriest(""), proto.ItemSlot_ItemSlotMainHand, 46017)
	priest := sim.Raid.Parties[0].Players[0].(*healing.HealingPriest)
	share := func() float64 {
		return procShare(sim, "Val'anyr, Hammer of Ancient Kings Trigger", "Blessing of Ancient Kings", core.ActionID{}, 1000, func(int) {
			priest.FlashHeal.SkipCastAndApplyEffects(sim, &priest.Unit)
		})
	}
	priest.GainHealth(sim, priest.MaxHealth(), priest.NewHealthMetrics(core.ActionID{OtherID: proto.OtherAction_OtherActionHealingModel}))
	if got := share(); got != 0 {
		t.Errorf("%.3f procs per heal at full health, want none", got)
	}
	priest.AddStatDynamic(sim, stats.Health, 1e9)
	if got := share(); got < .05 || got > .15 {
		t.Errorf("%.3f procs per heal on a hurt target, want about 0.1", got)
	}
}
