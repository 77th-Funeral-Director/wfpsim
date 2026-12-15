package yelan

import (
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

// When the party has 1/2/3/4 Elemental Types, Yelan's Max HP is increased by 6%/12%/18%/30%.
func (c *char) a1() {
	if c.Base.Ascension < 1 {
		return
	}
	partyEleTypes := make(map[attributes.Element]bool)
	for _, char := range c.Core.Player.Chars() {
		partyEleTypes[char.Base.Element] = true
	}
	count := len(partyEleTypes)

	m := make([]float64, attributes.EndStatType)
	m[attributes.HPP] = float64(count) * 0.06
	if count >= 4 {
		m[attributes.HPP] = 0.3
	}

	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("yelan-a1", -1),
		AffectedStat: attributes.HPP,
		Amount: func() []float64 {
			return m
		},
	})
}

// So long as an Exquisite Throw is in play, your own active character deals 1% more DMG.
// This increases by a further 3.5% DMG every second. The maximum increase to DMG dealt is 50%.
// The pre-existing effect will be dispelled if Depth-Clarion Dice is recast during its duration.
// Accord: Characters will receive the above DMG increase while off-field at 60% effectiveness.
func (c *char) a4() {
	if c.Base.Ascension < 4 {
		return
	}

	c.c2A4BonusDmg = 0 // TODO: I assume this is reset, but the description doesn't say so.
	started := c.Core.F
	for _, char := range c.Core.Player.Chars() {
		this := char
		this.AddAttackMod(character.AttackMod{
			Base: modifier.NewBase("yelan-a4", 15*60),
			Amount: func(_ *info.AttackEvent, _ info.Target) []float64 {
				// floor time elapsed
				dmg := float64((c.Core.F-started)/60)*0.035 + 0.01
				if dmg > 0.5 {
					dmg = 0.5
				}
				dmg += c.c2A4BonusDmg
				// char must be active or Yelan must have accord.
				if c.Core.Player.Active() != this.Index() {
					if !c.hasAccord {
						return nil
					}
					dmg *= 0.6
				}

				c.a4buff[attributes.DmgP] = dmg
				return c.a4buff
			},
		})
	}
}

// Enlightenment: Jadecaster
// Accord: An Exquisite Breakthrough Barb is fired at an opponent and Yelan's Breakthrough is consumed when Exquisite Throw performs a coordinated attack
// while Yelan has Breakthrough. This barb deals AoE Hydro DMG equal to 8% of Yelan's Max HP and is considered Elemental Burst DMG.
// Grand Accord: DMG dealt by Breakthrough Barb and Exquisite Breakthrough Barb increases by 60%.
func (c *char) enlightenedInit() {
	if c.Enlightened != character.EnlightenedYin {
		return
	}

	c.hasAccord = c.Core.Player.HasAccord()
	if !c.hasAccord {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.DmgP] = 0.6
	c.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("Yelan Grand Accord", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			if !slices.Contains(atk.Info.AdditionalTags, attacks.AttackTagYelanBreakthrough) {
				return nil
			}
			if c.Core.Status.Duration(keys.GrandAccordKey) == 0 {
				return nil
			}

			return m
		},
	})
}

func (c *char) accordOnSummonExquisiteThrow() {
	if !c.hasAccord {
		return
	}
	if !c.breakthrough {
		return
	}

	c.removeBreakthrough()
	c.Core.Log.NewEvent("breakthrough state deleted", glog.LogCharacterEvent, c.Index())

	ai := info.AttackInfo{
		ActorIndex:     c.Index(),
		Abil:           "Exquisite " + breakthroughKey,
		AttackTag:      attacks.AttackTagElementalBurst,
		AdditionalTags: []attacks.AttackTag{attacks.AttackTagYelanBreakthrough},
		ICDTag:         attacks.ICDTagYelanBreakthrough,
		ICDGroup:       attacks.ICDGroupYelanBreakthrough,
		StrikeType:     attacks.StrikeTypePierce,
		Element:        attributes.Hydro,
		Durability:     25,
		FlatDmg:        0.08 * c.MaxHP(),
	}
	c.Core.QueueAttack(
		ai,
		combat.NewCircleHit(
			c.Core.Combat.Player(),
			c.Core.Combat.PrimaryTarget(),
			nil,
			6,
		),
		0,
		c.burstTravel,
	)
}
