package yelan

import (
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// Lingering Lifeline gains 1 additional charge.
// After Yelan's Elemental Skill hits an opponent, all nearby party members' Elemental Mastery is increased by 80 for 15s.
func (c *char) c1Init() {
	if c.Base.Cons < 1 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.EM] = 80

	c1OnSkillHitCb := func(args ...any) {
		_, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}

		atk := args[1].(*info.AttackEvent)
		if c.Core.Player.Active() == c.Index() {
			return
		}
		if atk.Info.ActorIndex != c.Core.Player.Active() {
			return
		}
		if atk.Info.AttackTag != attacks.AttackTagElementalArt && atk.Info.AttackTag != attacks.AttackTagElementalArtHold {
			return
		}

		for _, char := range c.Core.Player.Chars() {
			this := char
			this.AddStatMod(character.StatMod{
				Base:         modifier.NewBaseWithHitlag("yelan-c1", 15*60),
				AffectedStat: attributes.EM,
				Amount: func() []float64 {
					return m
				},
			})
		}
	}
	c.Core.Events.Subscribe(event.OnEnemyHit, c1OnSkillHitCb, "yelan-c1")
}

// C2:Taking All Comers
// When Exquisite Throw conducts a coordinated attack, it will fire an additional water arrow that will deal 14% of Yelan's Max HP as Hydro DMG.
// This effect can trigger once every 1.8s.
// Accord: The water arrow fired is considered an Exquisite Breakthrough Barb from the Enhancement Talent Enlightened: Jadecaster.
// Each time Breakthrough Barbs and Exquisite Breakthrough Barbs deal DMG to opponents,
// both the DMG bonus granted by the Ascension Talent Adapt With Ease and its cap increase by 4%. Both can be increased to a max of 40%.
func (c *char) hasC2Accord() bool {
	if c.Base.Cons < 2 {
		return false
	}
	if !c.hasAccord {
		return false
	}
	return true
}

func (c *char) c2Init() {
	if !c.hasC2Accord() {
		return
	}

	// TODO: Should there be some kind of lockout for aoe hits?
	c.Core.Events.Subscribe(event.OnEnemyDamage, func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); !ok {
			return
		}

		atk := args[1].(*info.AttackEvent)
		if !slices.Contains(atk.Info.AdditionalTags, attacks.AttackTagYelanBreakthrough) {
			return
		}
		c.c2A4BonusDmg += 0.04
		c.c2A4BonusDmg = min(c.c2A4BonusDmg, 0.4)
	}, "yelan-c2")
}

// C6
// After using Depth-Clarion Dice, Yelan will enter the Mastermind state.
// In this state, all of Yelan's Normal Attacks will be special Breakthrough Barbs.
// These Breakthrough Barbs will have similar abilities to normal ones and the DMG dealt will be considered Charged Attack DMG,
// dealing 156% of a normal Breakthrough Barb's DMG.

// The Mastermind state lasts 20s and will be cleared after Yelan fires 5 arrows.
// Accord: The CRIT DMG of Breakthrough Barb and Exquisite Breakthrough Barb increases by 100%.
func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	if !c.hasAccord {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.CD] = 1.0
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("Yelan-C6", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			if !slices.Contains(atk.Info.AdditionalTags, attacks.AttackTagYelanBreakthrough) {
				return nil
			}
			return m
		},
	})
}
