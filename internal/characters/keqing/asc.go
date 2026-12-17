package keqing

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const thunderbrandKey = "thunderbrand"

func (c *char) enlightenedInit() {
	if c.Enlightened.IsNone() {
		return
	}
	c.hasAccord = c.Core.Player.HasAccord()
}

func (c *char) accordOnInitalSkillHitCB(a info.AttackCB) {
	if !c.hasAccord {
		return
	}

	if c.Enlightened.IsNone() {
		return
	}

	if a.Target.Type() != info.TargettableEnemy {
		return
	}

	e, ok := a.Target.(*enemy.Enemy)
	if !ok {
		return
	}
	c.applyThunderbrand(e)
}

func (c *char) applyThunderbrand(e *enemy.Enemy) {
	e.AddStatus(thunderbrandKey, 10*60, true)
	c.c1OnThunderbrandApply()
}

func (c *char) accordOnCharge() {
	if !c.hasAccord {
		return
	}

	if c.Enlightened.IsNone() {
		return
	}

	ap := combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 2.5)
	for _, e := range c.Core.Combat.EnemiesWithinArea(ap, nil) {
		if !e.StatusIsActive(thunderbrandKey) {
			continue
		}
		e.DeleteStatus(thunderbrandKey)
		c.thunderbrandAttack(e)
		break
	}
}

func (c *char) accordOnBurstHitCB(a info.AttackCB) {
	if !c.hasAccord {
		return
	}

	if c.Enlightened.IsNone() {
		return
	}

	if a.Target.Type() != info.TargettableEnemy {
		return
	}

	e, ok := a.Target.(*enemy.Enemy)
	if !ok {
		return
	}
	if !e.StatusIsActive(thunderbrandKey) {
		c.applyThunderbrand(e)
		return
	}
	c.thunderbrandAttack(e)
}

func (c *char) thunderbrandAttack(t info.Target) {
	ai := info.AttackInfo{
		Abil:       "Sublime Starslash",
		ActorIndex: c.Index(),
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagKeqingBrand,
		ICDGroup:   attacks.ICDGroupKeqingBrand,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       2.8,
	}
	ai.Mult *= 1 + c.grandAccordEQMult()
	ap := combat.NewCircleHit(c.Core.Combat.Player(), t, nil, 5)

	c.Core.QueueAttack(ai, ap, 10, 10)
}

func (c *char) grandAccordNaCaMult() float64 {
	if !c.hasAccord {
		return 0
	}
	if c.Enlightened.IsNone() {
		return 0
	}
	if c.Core.Status.Duration(keys.GrandAccordKey) <= 0 {
		return 0
	}

	return 0.15
}

func (c *char) grandAccordEQMult() float64 {
	if !c.hasAccord {
		return 0
	}
	if c.Enlightened.IsNone() {
		return 0
	}
	if c.Core.Status.Duration(keys.GrandAccordKey) <= 0 {
		return 0
	}

	return 0.25
}

// After recasting Stellar Restoration while a Lightning Stiletto is present, Keqing's weapon gains an Electro Infusion for 5s.
func (c *char) a1() {
	if c.Base.Ascension < 1 {
		return
	}
	// starts on E Recast start
	// should actually be 5.6s
	// should barely cover EE N1 Q N1 E 2N1C / 5N1C N1
	// very susceptible to break
	dur := 5*60 + 20
	c.AddStatus("keqinginfuse", dur, true)
	c.Core.Player.AddWeaponInfuse(
		c.Index(),
		"keqing-a1",
		attributes.Electro,
		dur,
		true,
		attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge,
	)
}

func (c *char) a4Init() {
	if c.Base.Ascension < 4 {
		return
	}
	c.a4buff = make([]float64, attributes.EndStatType)
	c.a4buff[attributes.CR] = 0.15
	c.a4buff[attributes.ER] = 0.15
	if c.Enlightened.IsSome() {
		c.a4buff[attributes.EM] = 80
	}
}

// When casting Starward Sword, Keqing's CRIT Rate is increased by 15%, and her Energy Recharge is increased by 15%. This effect lasts for 8s.
func (c *char) a4() {
	if c.Base.Ascension < 4 {
		return
	}
	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag("keqing-a4", 480),
		AffectedStat: attributes.NoStat,
		Amount: func() []float64 {
			return c.a4buff
		},
	})
}
