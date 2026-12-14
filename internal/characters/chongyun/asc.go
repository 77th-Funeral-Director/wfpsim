package chongyun

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	enlightenedICDKey = "chongyun-enlightened-icd"
	enlightenedICDDur = 3 * 60
)

// When the field created by Spirit Blade: Chonghua's Layered Frost disappears,
// another spirit blade will be summoned to strike nearby opponents, dealing 100% of Chonghua's Layered Frost's Skill DMG as AoE Cryo DMG.
func (c *char) a4(delay, src int, useOldSnapshot bool, extraMult float64) {
	if c.Base.Ascension < 4 {
		return
	}
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Spirit Blade: Chonghua's Layered Frost (A4)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   100,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skill[c.TalentLvlSkill()] * extraMult,
	}
	// need to snap both snapshot and skill area into the task closure
	var snap info.Snapshot
	if useOldSnapshot {
		snap = c.a4Snap
	} else {
		snap = c.Snapshot(&ai)
		c.a4Snap = snap
	}
	skillPattern := c.skillArea
	c.Core.Tasks.Add(func() {
		// if src changed then that means the field changed already
		if src != c.fieldSrc {
			return
		}
		enemy := c.Core.Combat.ClosestEnemyWithinArea(skillPattern, nil)
		var ap info.AttackPattern
		if enemy != nil {
			ap = combat.NewCircleHitOnTarget(enemy, nil, 3.5)
		} else {
			ap = combat.NewCircleHitOnTarget(skillPattern.Shape.Pos(), nil, 3.5)
		}
		c.Core.QueueAttackWithSnap(ai, snap, ap, 0, c.a4CB, c.makeC4Callback())
	}, delay)
}

// Opponents hit by this blade will have their Cryo RES decreased by 10% for 8s.
func (c *char) a4CB(a info.AttackCB) {
	e, ok := a.Target.(*enemy.Enemy)
	if !ok {
		return
	}
	e.AddResistMod(info.ResistMod{
		Base:  modifier.NewBaseWithHitlag("chongyun-a4", 480),
		Ele:   attributes.Cryo,
		Value: -0.10,
	})
}

// Enlightenment: Overbalanced
// Accord: While the condensed field created by Elemental Skill Spirit Blade: Chonghua's Layered Frost is active,
// his Normal and Charged Attacks will also summon Spirit Blades to perform Coordinated Attacks on nearby opponents
// when they hit opponents. These blades deal an additional 40% of the Cryo explosion DMG from his Elemental Skill Spirit Blade: Chonghua's Layered Frost.
// This effect can trigger once every 3s. You must first unlock the Ascension Talent Rimechaser Blade.
//
// Grand Accord: While the condensed field created by Elemental Skill Spirit Blade: Chonghua's Layered Frost is active,
// Chongyun deals 100% increased Elemental Skill DMG.
func (c *char) enlightenedInit() {
	if c.Enlightened != character.EnlightenedYang {
		return
	}

	c.hasAccord = c.Core.Player.HasAccord()
	if !c.hasAccord {
		return
	}

	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != c.Index() {
			return
		}
		if atk.Info.AttackTag != attacks.AttackTagNormal && atk.Info.AttackTag != attacks.AttackTagExtra {
			return
		}
		if c.Core.Status.Duration(skillFieldKey) == 0 {
			return
		}
		if c.StatusIsActive(enlightenedICDKey) {
			return
		}
		if c.Base.Ascension < 4 {
			return
		}

		c.AddStatus(enlightenedICDKey, enlightenedICDDur, true)
		// Assume that other than damage, this works exactly like a4
		c.a4(0, c.fieldSrc, false, 0.4)
	}, "chongyun-enlightened")

	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = 1.0
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("Chongyun Grand Accord", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			if atk.Info.AttackTag != attacks.AttackTagElementalArt && atk.Info.AttackTag != attacks.AttackTagElementalArtHold {
				return nil
			}
			if c.Core.Status.Duration(keys.GrandAccordKey) == 0 {
				return nil
			}
			if c.Core.Status.Duration(skillFieldKey) == 0 {
				return nil
			}

			return m
		},
	})

	if c.Base.Cons >= 6 {
		c.c6AccordCDM = make([]float64, attributes.EndStatType)
		c.c6AccordCDM[attributes.CD] = 0.6
	}
}
