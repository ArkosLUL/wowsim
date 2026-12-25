package toc

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

func addGormok25H(bossPrefix string) {
	core.AddPresetTarget(&core.PresetTarget{
		PathPrefix: bossPrefix,
		Config: &proto.Target{
			Id:        34796,
			Name:      "Gormok",
			Level:     83,
			MobType:   proto.MobType_MobTypeHumanoid,
			TankIndex: 0,

			Stats: stats.Stats{
				stats.Health:      11_853_250,
				stats.Armor:       10643,
				stats.AttackPower: 805,
			}.ToFloatArray(),

			SpellSchool:      proto.SpellSchool_SpellSchoolPhysical,
			SwingSpeed:       1.50,
			MinBaseDamage:    39600, // Est 43K minimum debuffed Unmit
			SuppressDodge:    false,
			ParryHaste:       false,
			DualWield:        false,
			DualWieldPenalty: false,
			DamageSpread:     0.3333,
			TargetInputs:     make([]*proto.TargetInput, 0),
		},
		AI: NewGormok25HAI(),
	})
	core.AddPresetEncounter("Gormok", []string{
		bossPrefix + "/Gormok",
	})
}

const (
	impaleEvery     = 11 * time.Second
	firstStomp      = 16 * time.Second
	stompEvery      = 21 * time.Second
	throwEvery      = 21 * time.Second
	jumpToHand      = 2500 * time.Millisecond
	swingAfterThrow = 3 * time.Second
	snobolds        = 4
)

type Gormok25HAI struct {
	Target *core.Target

	Impale          *core.Spell
	StaggeringStomp *core.Spell
	RisingAnger     *core.Spell
	RisingAngerAura *core.Aura

	nextImpale time.Duration
	nextStomp  time.Duration
	nextThrow  time.Duration
	thrown     int

	//ValidStompTarget   bool
}

//func GormokTargetInputs() []*proto.TargetInput {
//	return []*proto.TargetInput{
//		{
//			Label:     "Getting Stomped On",
//			Tooltip:   "Keep this checked if you are melee",
//			InputType: proto.InputType_Bool,
//			BoolValue: true,
//		},
//	}
//}

func NewGormok25HAI() core.AIFactory {
	return func() core.TargetAI {
		return &Gormok25HAI{}
	}
}

func (ai *Gormok25HAI) Initialize(target *core.Target, _ *proto.Target) {
	ai.Target = target

	//ai.ValidStompTarget = config.TargetInputs[0].BoolValue

	ai.registerImpaleSpell(target)
	ai.registerStaggeringStompSpell(target)
	ai.registerRisingAngerSpell(target)

}

func (ai *Gormok25HAI) Reset(*core.Simulation) {
	ai.nextImpale = impaleEvery
	ai.nextStomp = firstStomp
	ai.nextThrow = throwEvery
	ai.thrown = 0
}

func (ai *Gormok25HAI) registerImpaleSpell(target *core.Target) {
	actionID := core.ActionID{SpellID: 66331}

	// TODO - Allegedly he can be Disarmed to suppress this ability?

	ai.Impale = target.RegisterSpell(core.SpellConfig{
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    core.ProcMaskMeleeMHSpecial,
		Flags:       core.SpellFlagMeleeMetrics,

		DamageMultiplier: 1,
		CritMultiplier:   1,

		Dot: core.DotConfig{
			Aura: core.Aura{
				Label:     "Impale Bleed",
				MaxStacks: 10,
			},
			AuraDuration:  time.Second * 45,
			NumberOfTicks: 22,
			TickLength:    time.Second * 2,
			TicksCanCrit:  false,

			OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, isRollover bool) {
				dot.SnapshotBaseDamage = sim.Roll(3938, 5062)
				dot.SnapshotBaseDamage *= float64(dot.Aura.GetStacks())

				if !isRollover {
					attackTable := dot.Spell.Unit.AttackTables[target.UnitIndex]
					dot.Spell.DamageMultiplier = 1
					dot.SnapshotCritChance = dot.Spell.PhysicalCritChance(attackTable)
					dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(attackTable)
				}
			},

			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.Spell.OutcomeAlwaysHit)
			},
		},

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			// 150% weapon damage
			baseDamage := 1.50 * spell.Unit.AutoAttacks.MH().EnemyWeaponDamage(sim, spell.MeleeAttackPower(), 0.3333)
			spell.CalcAndDealDamage(sim, target, baseDamage, spell.OutcomeAlwaysHit)

			dot := spell.Dot(target)
			if dot.IsActive() {
				dot.Refresh(sim)
				dot.AddStack(sim)
				dot.TakeSnapshot(sim, true)
			} else {
				dot.Apply(sim)
				dot.SetStacks(sim, 1)
				dot.TakeSnapshot(sim, true)
			}
		},
	})
}

func (ai *Gormok25HAI) registerStaggeringStompSpell(target *core.Target) {
	actionID := core.ActionID{SpellID: 66330}

	ai.StaggeringStomp = target.RegisterSpell(core.SpellConfig{
		ActionID:    actionID,
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagNone,

		Cast: core.CastConfig{
			DefaultCast: core.Cast{
				CastTime: time.Millisecond * 500,
			},
		},

		DamageMultiplier: 1,
		CritMultiplier:   1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {

			for _, aoeTarget := range sim.Raid.GetActiveUnits() {

				// TODO - Filter targets to melee only, right now it just hits everyone
				// TODO - Should this ignore armor? Damage in logs seems inconsistent
				baseDamage := sim.Roll(11700, 12300)
				spell.CalcAndDealDamage(sim, aoeTarget, baseDamage, spell.OutcomeAlwaysHit)
				// TODO - Interrupts spellcasting for 8 seconds. Does NOT stun or knockdown
			}
		},
	})
}

func (ai *Gormok25HAI) registerRisingAngerSpell(target *core.Target) {

	actionID := core.ActionID{SpellID: 66636}

	ai.RisingAngerAura = target.GetOrRegisterAura(core.Aura{
		Label:     "Rising Anger",
		ActionID:  actionID.WithTag(1),
		MaxStacks: snobolds,
		Duration:  core.NeverExpires,
		OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks int32, newStacks int32) {
			aura.Unit.PseudoStats.DamageDealtMultiplier /= 1 + (.15 * float64(oldStacks))
			aura.Unit.PseudoStats.DamageDealtMultiplier *= 1 + (.15 * float64(newStacks))
		},
	})

	ai.RisingAnger = target.RegisterSpell(core.SpellConfig{
		ActionID:    actionID.WithTag(2),
		SpellSchool: core.SpellSchoolPhysical,
		ProcMask:    core.ProcMaskEmpty,
		Flags:       core.SpellFlagNone,

		DamageMultiplier: 1,
		CritMultiplier:   1,

		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			ai.RisingAngerAura.Activate(sim)
			ai.RisingAngerAura.AddStack(sim)
		},
	})

}

func (ai *Gormok25HAI) throwSnobold(sim *core.Simulation) {
	ai.nextThrow = sim.CurrentTime + throwEvery
	ai.thrown++

	swings := &ai.Target.AutoAttacks
	swings.StopMeleeUntil(sim, sim.CurrentTime+swingAfterThrow-swings.MainhandSwingSpeed(), false)

	core.StartDelayedAction(sim, core.DelayedActionOptions{
		DoAt:     sim.CurrentTime + jumpToHand,
		OnAction: func(sim *core.Simulation) { ai.RisingAnger.Cast(sim, &ai.Target.Unit) },
	})
}

func (ai *Gormok25HAI) ExecuteCustomRotation(sim *core.Simulation) {
	if !ai.Target.GCD.IsReady(sim) {
		return
	}

	if sim.CurrentTime >= ai.nextImpale {
		ai.nextImpale = sim.CurrentTime + impaleEvery
		if ai.Target.CurrentTarget != nil {
			ai.Impale.Cast(sim, ai.Target.CurrentTarget)
		}
	}

	if ai.thrown < snobolds && sim.CurrentTime >= ai.nextThrow {
		ai.throwSnobold(sim)
	}

	if sim.CurrentTime >= ai.nextStomp {
		ai.nextStomp = sim.CurrentTime + stompEvery
		ai.StaggeringStomp.Cast(sim, &ai.Target.Unit)
		return
	}

	next := min(ai.nextStomp, ai.nextImpale)
	if ai.thrown < snobolds {
		next = min(next, ai.nextThrow)
	}
	ai.Target.WaitUntil(sim, next)
}
