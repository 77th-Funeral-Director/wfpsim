package hutao

import (
	"math"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	a1BuffKey  = "hutao-a1"
	a4LowHPKey = "hutao-a4-low-hp"
)

func (c *char) enlightenedInit() {
	if c.Enlightened.IsNone() {
		return
	}
	c.hasAccord = c.Core.Player.HasAccord()

	m := make([]float64, attributes.EndStatType)
	m[attributes.CD] = 0.4
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag("hutao-grand-accord", -1),
		AffectedStat: attributes.CD,
		Amount: func() []float64 {
			if c.Core.Status.Duration(keys.GrandAccordKey) > 0 {
				return m
			}
			return nil
		},
	})
}

func (c *char) accordPPNaMult() float64 {
	if c.Enlightened.IsNone() {
		return 0
	}
	if !c.hasAccord {
		return 0
	}
	if !c.StatusIsActive(paramitaBuff) {
		return 0
	}
	return 0.75
}

func (c *char) accordPPCaMult() float64 {
	if c.Enlightened.IsNone() {
		return 0
	}
	if !c.hasAccord {
		return 0
	}
	if !c.StatusIsActive(paramitaBuff) {
		return 0
	}
	return 0.1
}

func (c *char) accordBurstHeal() {
	if c.Enlightened.IsNone() {
		return
	}
	if !c.hasAccord {
		return
	}
	if c.burstHealCount > 1 {
		return
	}
	c.Core.Player.Heal(c.burstHealAmount)
}

// When a Paramita Papilio state activated by Guide to Afterlife ends,
// all allies in the party (excluding Hu Tao herself) will have their CRIT Rate increased by 12% for 8s.
func (c *char) a1OnSkillEnd() {
	if c.Base.Ascension < 1 || !c.applyA1 {
		return
	}
	c.applyA1 = false

	for i, char := range c.Core.Player.Chars() {
		// does not affect hutao
		if c.Index() == i {
			continue
		}
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(a1BuffKey, 480),
			AffectedStat: attributes.CR,
			Amount: func() []float64 {
				return c.a1buff
			},
		})
	}
}

func (c *char) a1Init() {
	c.a1buff = make([]float64, attributes.EndStatType)
	c.a1buff[attributes.CR] = 0.12

	if c.Enlightened.IsNone() {
		return
	}
	for _, char := range c.Core.Player.Chars() {
		if char.Enlightened.IsNone() {
			continue
		}

		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBase(a1BuffKey+"-enlightened", -1),
			AffectedStat: attributes.CR,
			Amount: func() []float64 {
				if !c.StatusIsActive(paramitaBuff) {
					return nil
				}
				return c.a1buff
			},
		})
	}
}

// When Hu Tao's HP is equal to or less than 50%, her Pyro DMG Bonus is increased by 33%.
//
// - TODO: in-game this is actually a check every 0.3s. if hp is < 50% then buff is active until the next time check takes places
func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	c.a4buff = make([]float64, attributes.EndStatType)

	if c.Enlightened.IsNone() {
		c.a4NonEnlightenedInit()
	} else {
		c.a4EnlightenedInit()
	}
}

func (c *char) a4NonEnlightenedInit() {
	c.a4buff[attributes.PyroP] = 0.33
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("hutao-a4", -1),
		AffectedStat: attributes.PyroP,
		Amount: func() []float64 {
			if c.CurrentHPRatio() <= 0.5 {
				return c.a4buff
			}
			return nil
		},
	})
}

func (c *char) a4EnlightenedInit() {
	c.Core.Events.Subscribe(event.OnHeal, func(args ...any) {
		target := args[1].(int)

		if target != c.Index() {
			return
		}

		amount := args[2].(float64)
		overheal := args[3].(float64)

		if amount <= 0 {
			return
		}

		if math.Abs(amount-overheal) <= 1e-9 {
			return
		}
		// The event emits *after* the healing occurs

		oldHP := c.CurrentHP() - (amount - overheal)
		if oldHP > c.MaxHP()*0.5 {
			return
		}

		if c.CurrentHPRatio() <= 0.5 {
			return
		}

		c.AddStatus(a4LowHPKey, 8*60, true)
	}, "hutao-a4-enlightened")

	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("hutao-a4", -1),
		AffectedStat: attributes.PyroP,
		Amount: func() []float64 {
			if c.CurrentHPRatio() <= 0.5 {
				c.a4buff[attributes.PyroP] = 0.44
				return c.a4buff
			}

			if c.StatusIsActive(a4LowHPKey) {
				c.a4buff[attributes.PyroP] = 0.44
				return c.a4buff
			}

			if c.CurrentHPRatio() <= 0.75 {
				c.a4buff[attributes.PyroP] = 0.33
				return c.a4buff
			}
			return nil
		},
	})
}
