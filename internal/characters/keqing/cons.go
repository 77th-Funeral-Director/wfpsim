package keqing

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const c2ICDKey = "keqing-c2-icd"

func (c *char) c1Init() {
	if c.Base.Cons < 1 {
		return
	}

	c.c1Buff = make([]float64, attributes.EndStatType)
	c.c1Buff[attributes.ElectroP] = 0.15
}

func (c *char) c1OnThunderbrandApply() {
	if c.Base.Cons < 1 {
		return
	}
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag("keqing-c1-enlightened", 10*60),
		AffectedStat: attributes.ElectroP,
		Amount: func() []float64 {
			return c.c1Buff
		},
	})
}

// When Keqing's Normal and Charged Attacks hit opponents affected by Electro,
// they have a 50%/100% chance of producing an Elemental Particle.
// This effect can only occur once every 5s.
func (c *char) makeC2CB() info.AttackCBFunc {
	if c.Base.Cons < 2 {
		return nil
	}

	return func(a info.AttackCB) {
		e, ok := a.Target.(*enemy.Enemy)
		if !ok {
			return
		}
		if c.Core.Player.Active() != c.Index() {
			return
		}
		if !e.AuraContains(attributes.Electro) {
			return
		}
		if c.StatusIsActive(c2ICDKey) {
			return
		}
		// 100% when enlightened
		if c.Enlightened.IsSome() || c.Core.Rand.Float64() < 0.5 {
			c.AddStatus(c2ICDKey, 5*60, true)
			c.Core.QueueParticle("keqing-c2", 1, attributes.Electro, c.ParticleDelay)
			c.Core.Log.NewEvent("keqing c2 proc'd", glog.LogCharacterEvent, c.Index())
		}
	}
}

func (c *char) c2MakeOnBurstFirstHitCB() info.AttackCBFunc {
	if c.Base.Cons < 2 {
		return nil
	}
	if c.Enlightened.IsNone() {
		return nil
	}
	// technically can't get thunderbrand without having accord but it's not stated in the cons
	return c.accordOnBurstHitCB
}

func (c *char) c4Init() {
	if c.Base.Cons < 4 {
		return
	}
	c4Buff := make([]float64, attributes.EndStatType)
	c4Buff[attributes.ATKP] = 0.25
	cb := func(args ...any) {
		atk := args[1].(*info.AttackEvent)
		if atk.Info.ActorIndex != c.Index() {
			return
		}
		c.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag("keqing-c4", 600),
			AffectedStat: attributes.ATKP,
			Amount: func() []float64 {
				return c4Buff
			},
		})
	}
	cbNoGadget := func(args ...any) {
		if _, ok := args[0].(*enemy.Enemy); ok {
			cb(args...)
		}
	}
	c.Core.Events.Subscribe(event.OnOverload, cbNoGadget, "keqing-c4")
	c.Core.Events.Subscribe(event.OnElectroCharged, cbNoGadget, "keqing-c4")
	c.Core.Events.Subscribe(event.OnLunarCharged, cbNoGadget, "keqing-c4")
	c.Core.Events.Subscribe(event.OnSuperconduct, cbNoGadget, "keqing-c4")
	c.Core.Events.Subscribe(event.OnStellarConduct, cbNoGadget, "keqing-c4")
	c.Core.Events.Subscribe(event.OnSwirlElectro, cbNoGadget, "keqing-c4")
	c.Core.Events.Subscribe(event.OnCrystallizeElectro, cbNoGadget, "keqing-c4")
	c.Core.Events.Subscribe(event.OnQuicken, cbNoGadget, "keqing-c4")
	c.Core.Events.Subscribe(event.OnAggravate, cbNoGadget, "keqing-c4")
	c.Core.Events.Subscribe(event.OnHyperbloom, cb, "keqing-c4")

	if c.Enlightened.IsNone() {
		return
	}

	c4EnlightenBuff := make([]float64, attributes.EndStatType)
	c4EnlightenBuff[attributes.DmgP] = 0.20
	c.Core.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		e, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}
		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}
		if atk.Info.ActorIndex == c.Core.Player.Active() {
			return
		}

		if !e.StatusIsActive(thunderbrandKey) {
			return
		}

		c.AddAttackMod(character.AttackMod{
			Base: modifier.NewBaseWithHitlag("keqing-c4-englightened-self", 10*60),
			Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
				switch atk.Info.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra:
					return c4EnlightenBuff
				}
				return nil
			},
		})

		if !c.hasAccord {
			return
		}

		for _, ch := range c.Core.Player.Chars() {
			if ch.Enlightened.IsNone() {
				continue
			}
			ch.AddAttackMod(character.AttackMod{
				Base: modifier.NewBaseWithHitlag("keqing-c4-englightened", 10*60),
				Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
					switch atk.Info.AttackTag {
					case attacks.AttackTagElementalArt,
						attacks.AttackTagElementalArtHold,
						attacks.AttackTagElementalBurst:
						return c4EnlightenBuff
					}
					return nil
				},
			})
		}
	}, "keqing-c4")
}

func (c *char) c6Init() {
	if c.Base.Cons < 6 {
		return
	}
	c.c6buff = make([]float64, attributes.EndStatType)
	c.c6buff[attributes.ElectroP] = 0.06
	if c.Enlightened.IsNone() {
		return
	}
	c.c6buff[attributes.CD] = 0.06
}

func (c *char) c6(src string) {
	c.AddStatMod(character.StatMod{
		Base: modifier.NewBaseWithHitlag("keqing-c6-"+src, 480),
		Amount: func() []float64 {
			return c.c6buff
		},
	})
}
