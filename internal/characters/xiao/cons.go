package xiao

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1IcdKey  = "xiao-c1-icd"
	c2CdKey   = "xiao-c2-cd"
	c6BuffKey = "xiao-c6"
)

// c1 ennlightened
// Additionally, Xiao will also restore 30 Energy when consuming Feathered Fight stacks from the enhanced Talent Enlightenment: Lazuli.
// This effect can be triggered once every 15s.
func (c *char) c1OnFeatherConsume() {
	if c.Base.Cons < 1 {
		return
	}
	if c.Enlightened.IsNone() {
		return
	}
	if c.StatusIsActive(c1IcdKey) {
		return
	}

	c.AddStatus(c1IcdKey, 15*60, true)
	c.AddEnergy("xiao-c1-enlightened", 30.0)
}

// Implements Xiao C2:
// When in the party and not on the field, Xiao's Energy Recharge is increased by 25%
// Ennlightened: When on the field, Xiao will gain 25% CRIT DMG for 15s every time he takes DMG. Max 3 stacks.
func (c *char) c2Init() {
	if c.Base.Cons < 2 {
		return
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.ER] = 0.25
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("xiao-c2", -1),
		AffectedStat: attributes.ER,
		Amount: func() []float64 {
			if c.Core.Player.Active() != c.Index() {
				return m
			}
			return nil
		},
	})

	if c.Enlightened.IsNone() {
		return
	}

	mC2 := make([]float64, attributes.EndStatType)
	c.Core.Events.Subscribe(event.OnPlayerHPDrain, func(args ...any) {
		di := args[0].(*info.DrainInfo)
		if !di.External {
			return
		}
		if di.Amount <= 0 {
			return
		}
		if di.ActorIndex != c.Index() {
			return
		}
		if c.Core.Player.Active() != c.Index() { // can non active players take damage?
			return
		}

		if !c.StatusIsActive(c2CdKey) {
			c.c2Stacks = 0
		}
		c.c2Stacks = min(c.c2Stacks+1, 3)
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag("xiao-c2-cd", 15*60),
			AffectedStat: attributes.CD,
			Amount: func() []float64 {
				mC2[attributes.CD] = float64(c.c2Stacks) * 0.25
				return mC2
			},
		})
	}, "xiao-c2-cd")
}

// Implements Xiao C4:
// Xiao gains 100% DEF when his HP is less than 50%.
// Enlightenment: Additionally, Xiao takes 50% decreased DMG when he is in the Bane of All Evil state;
// In this state, Xiao's DMG taken is further decreased by 20% when his HP is less than 50%.
func (c *char) c4Init() {
	if c.Base.Cons < 4 {
		return
	}
	// TODO: in game this is actually a check every 0.3s. if hp is < 50% then buff is active until
	// the next time check takes places
	m := make([]float64, attributes.EndStatType)
	m[attributes.DEFP] = 1
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("xiao-c4", -1),
		AffectedStat: attributes.DEFP,
		Amount: func() []float64 {
			if c.CurrentHPRatio() <= 0.5 {
				return m
			}
			return nil
		},
	})

	if c.Enlightened.IsNone() {
		return
	}
	// Todo: How does this interact with shields?
	// subscribe to OnPlayerHit to modify ability before shield takes damage
	// Assume dmg vs players won't get additive sources of flat dmg/mult after this event
	c.Core.Events.Subscribe(event.OnPlayerHit, func(args ...any) {
		charIndex := args[0].(int)
		if charIndex != c.Index() {
			return
		}

		atk := args[1].(*info.AttackEvent)
		// no need to mitigate if 0 dmg
		if atk.Info.Mult <= 0 && atk.Info.FlatDmg <= 0 {
			return
		}
		// burst needs to be active for mitigation
		if !c.StatusIsActive(burstBuffKey) {
			return
		}
		dr := 0.5
		if c.CurrentHPRatio() < 0.5 {
			dr = 0.7
		}

		atk.Info.Mult *= (1.0 - dr)
		atk.Info.FlatDmg *= (1.0 - dr)
		c.Core.Log.NewEvent("xiao damage reduction (c4)", glog.LogCharacterEvent, c.Index()).
			Write("damage reduction", dr)
	}, "xiao-c4-burst")
}

// Implements Xiao C6:
// While under the effects of Bane of All Evil, hitting at least 2 opponents with Xiao's Plunging Attack
// or upon triggering the consumption of Feathered Fight from his enhanced Talent Enlightenment: Lazuli
// will immediately grant him 1 charge of Lemniscatic Wind Cycling, and for the next 1s, he may use Lemniscatic Wind Cycling while ignoring its CD.
func (c *char) c6cb() info.AttackCBFunc {
	if c.Base.Cons < 6 {
		return nil
	}
	c.c6Count = 0
	done := false
	return func(a info.AttackCB) {
		if done {
			return
		}
		if a.Target.Type() != info.TargettableEnemy {
			return
		}
		if !c.StatusIsActive(burstBuffKey) {
			return
		}
		c.c6Count++
		if c.c6Count == 2 {
			c.triggerC6()
			done = true
		}
	}
}

func (c *char) triggerC6() {
	if c.Base.Cons < 6 {
		return
	}
	if c.StatusIsActive(c6BuffKey) {
		return
	}
	c.ResetActionCooldown(action.ActionSkill)
	// 1.2s to cover 3 consecutive skills
	c.AddStatus(c6BuffKey, 72, true)
	c.Core.Log.NewEvent("Xiao C6 activated", glog.LogCharacterEvent, c.Index()).
		Write("new E charges", c.Tags["eCharge"]).
		Write("expiry", c.Core.F+60)

	c.c6Count = 0
}

func (c *char) c6BonusFeatherConsumption() int {
	if c.Base.Cons < 6 {
		return 0
	}

	stacks := c.featheredFightStacks
	c.featheredFightStacks = 0
	return stacks
}
