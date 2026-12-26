package xiao

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	a1Key              = "xiao-a1"
	a1HitIcdKey        = "xiao-a1-icd"
	featheredFightKey  = "xiao-feathered-fight"
	xiaoGrandAccordKey = "xiao-grand-accord"
)

// While under the effects of Bane of All Evil, all DMG dealt by Xiao increases by an additional 5% for every 3s the ability persists.
// While Bane of All Evil is active, when Xiao hits an opponent with a Plunging Attack or his Elemental Skill Lemniscatic Wind Cycling,
// his DMG increases by an additional 5%. This effect can be triggered once every 0.1s.
// The maximum DMG Bonus that can be gained through the aforementioned effect is 25%.
func (c *char) a1() {
	if c.Base.Ascension < 1 {
		return
	}
	c.a1HitStacks = 0
	m := make([]float64, attributes.EndStatType)
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag(a1Key, 900+burstStart),
		AffectedStat: attributes.DmgP,
		Amount: func() []float64 {
			stacks := min(1+(c.Core.F-c.qStarted)/180+c.a1HitStacks, 5)
			m[attributes.DmgP] = float64(stacks) * 0.05
			return m
		},
	})
}

func (c *char) makeA1Cb() func(atk info.AttackCB) {
	if c.Base.Ascension < 1 {
		return nil
	}
	if c.Enlightened.IsNone() {
		return nil
	}

	return func(atk info.AttackCB) {
		if c.StatusIsActive(a1HitIcdKey) {
			return
		}
		_, ok := atk.Target.(*enemy.Enemy)
		if !ok {
			return
		}
		if !c.StatusIsActive(a1Key) { // not really necessary since a1 resets stacks upon activation
			return
		}

		c.AddStatus(a1HitIcdKey, 0.1*60, true)
		c.a1HitStacks++
	}
}

// Using Lemniscatic Wind Cycling increases the DMG of subsequent uses of Lemniscatic Wind Cycling by 15%.
// This effect lasts for 7s, and has a maximum of 3 stacks. Gaining a new stack refreshes the effect's duration.
//
// - checks for ascension level in skill.go to avoid queuing this up only to fail the ascension level check
func (c *char) a4() {
	// reset stacks if buff expired
	if !c.StatModIsActive(a4BuffKey) {
		c.a4stacks = 0
	}
	// Text is not explicit, but assume that gaining a stack while at max still refreshes duration
	c.a4stacks++
	if c.a4stacks > 3 {
		c.a4stacks = 3
	}
	c.a4buff[attributes.DmgP] = float64(c.a4stacks) * 0.15
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBaseWithHitlag(a4BuffKey, 420),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			if atk.Info.AttackTag == attacks.AttackTagElementalArt {
				return c.a4buff
			}
			return nil
		},
	})
}

// Additionally, the Elemental Skill Lemniscatic Wind Cycling deals 150% of its original DMG.
func (c *char) a4EnlightenedInit() {
	if c.Base.Ascension < 4 {
		return
	}
	if c.Enlightened.IsNone() {
		return
	}
	c.a4SkillMult = 0.5
}

// Enlightenment: Lazuli
// Seal of Accord: The ground impact of Xiao's Plunging Attacks deal 120% of their original DMG.
// After using his Elemental Skill Lemniscatic Wind Cycling or Elemental Burst Bane of All Evil,
// Xiao will obtain 1 Feathered Fight stack for 12s. Mas 3 stacks.
// When the ground impact of Xiao's Anemo DMG-dealing Plunging Attacks hits an opponent,
// 1 Feathered Fight stack will be consumed to additionally deal 450% ATK as AoE Anemo DMG. This DMG is considerd DMG dealt by a Plunging Attack.

// Grand Accord:
// Xiao will restore 50 Energy upon obtaining this effect. This can trigger once every time he enters a Combat state.
func (c *char) enlightenedInit() {
	if c.Enlightened != character.EnlightenedYang {
		return
	}

	c.hasAccord = c.Core.Player.HasAccord()
	if !c.hasAccord {
		return
	}

	c.accordPlungeMult = 0.2
	c.Core.Events.Subscribe(event.OnGrandAccord, func(args ...any) {
		if c.triggeredGrandAccord {
			return
		}
		c.triggeredGrandAccord = true
		c.AddEnergy(xiaoGrandAccordKey, 50.0)
		c.Core.Events.Unsubscribe(event.OnGrandAccord, xiaoGrandAccordKey)
	}, xiaoGrandAccordKey)
}

func (c *char) addFeatheredFightStack(src string) {
	if !c.hasAccord {
		return
	}

	if !c.StatusIsActive(featheredFightKey) {
		c.featheredFightStacks = 0
	}
	c.AddStatus(featheredFightKey, 12*60, true)

	if c.featheredFightStacks >= 3 {
		return
	}

	c.featheredFightStacks++
	c.Core.Log.NewEvent("Adding Feather Fight Stack on "+src, glog.LogCharacterEvent, c.Index()).
		Write("stacks", c.featheredFightStacks)
}

func (c *char) makeFeatheredFightCb() func(atk info.AttackCB) {
	if !c.hasAccord {
		return nil
	}

	cb := func(atk info.AttackCB) {
		_, ok := atk.Target.(*enemy.Enemy)
		if !ok {
			return
		}
		if c.featheredFightStacks <= 0 {
			return
		}
		c.featheredFightStacks--
		c.c1OnFeatherConsume()
		c.triggerC6()
		c6BonusStacks := c.c6BonusFeatherConsumption()

		// TODO - find poise, attack tag, etc.
		ai := info.AttackInfo{
			ActorIndex:       c.Index(),
			Abil:             "Feathered Fight",
			AttackTag:        attacks.AttackTagPlunge,
			ICDTag:           attacks.ICDTagNone,
			ICDGroup:         attacks.ICDGroupDefault,
			Element:          attributes.Anemo,
			Durability:       25,
			Mult:             (4.5 + 1.8*float64(c6BonusStacks)) * (1 + c.accordPlungeMult),
			HitlagFactor:     0.1, // 7384 of avatar_xiiao.json
			HitlagHaltFrames: 1,   // ?
		}
		c.Core.QueueAttack(
			ai,
			combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 5), // TODO: center, Radius. Is it 7417?
			0,
			0,
			c.makeA1Cb(),
		)
	}
	return cb
}
