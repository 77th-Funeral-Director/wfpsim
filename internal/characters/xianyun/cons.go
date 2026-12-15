package xianyun

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

const (
	c1EnhanceA1ICDKey = "xianyun-c1-enhance-a1-icd"
	c2Key             = "xianyun-c2"
	c2PartyKey        = "xianyun-c2-enlightened"
	c4Icd             = "xianyun-c4-icd"
	c6Key             = "xianyun-c6"
)

const (
	c2Dur    = 15 * 60
	c4IcdDur = 5 * 60
	c6Dur    = 16 * 60
)

var (
	c4Ratio   = []float64{0, 0.5, 0.8, 1.5}
	c6Buff    = []float64{0, 0.15, 0.35, 0.7}
	c2BuffMod []float64
)

func (c *char) c1() {
	if c.Base.Cons < 1 {
		return
	}
	c.SetNumCharges(action.ActionSkill, 2)
}

func (c *char) c1EnhanceA1CB() info.AttackCBFunc {
	if c.Base.Cons < 1 {
		return nil
	}

	if c.Base.Ascension < 1 {
		return nil
	}

	if c.Enlightened == character.EnlightenedNone {
		return nil
	}

	if c.StatusIsActive(c1EnhanceA1ICDKey) {
		return nil
	}
	c.AddStatus(c1EnhanceA1ICDKey, 0.5*60, true)
	return c.a1cb()
}

func (c *char) c2() {
	if c.Base.Cons < 2 {
		return
	}

	c2BuffMod = make([]float64, attributes.EndStatType)
	c2BuffMod[attributes.ATKP] = 0.20

	c.a4Max = 18000
	c.a4Ratio = 4
}

func (c *char) c2buff() {
	if c.Base.Cons < 2 {
		return
	}

	c.AddStatMod(character.StatMod{
		Base:         modifier.NewBaseWithHitlag(c2Key, c2Dur),
		AffectedStat: attributes.ATKP,
		Amount: func() []float64 {
			return c2BuffMod
		},
	})
}

func (c *char) c2PartyBuff() {
	if c.Base.Cons < 2 {
		return
	}

	if c.Enlightened == character.EnlightenedNone {
		return
	}

	if !c.hasAccord {
		return
	}

	m := make([]float64, attributes.EndStatType)
	m[attributes.ATKP] = 0.50

	for _, char := range c.Core.Player.Chars() {
		if c.Index() == char.Index() {
			continue
		}
		if c.Enlightened == character.EnlightenedNone {
			continue
		}
		char.AddStatMod(character.StatMod{
			Base:         modifier.NewBaseWithHitlag(c2PartyKey, c2Dur),
			AffectedStat: attributes.ATKP,
			Amount: func() []float64 {
				return m
			},
		})
	}
}

func (c *char) c4cb() func(a info.AttackCB) {
	if c.Base.Cons < 4 {
		return nil
	}

	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}

		if c.StatusIsActive(c4Icd) {
			return
		}

		c.Core.Player.Heal(info.HealInfo{
			Caller:  c.Index(),
			Target:  -1,
			Message: "Mystery Millet Gourmet (C4)",
			Src:     c4Ratio[c.skillCounter] * c.TotalAtk(),
			Bonus:   c.Stat(attributes.Heal),
		})

		c.AddStatus(c4Icd, c4IcdDur, true)
	}
}

func (c *char) c4AddAdeptalAssistanceStacks() func(a info.AttackCB) {
	if c.Base.Cons < 4 {
		return nil
	}

	if c.Enlightened == character.EnlightenedNone {
		return nil
	}

	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}

		if c.c4AdeptalAssistStacks == 0 {
			return
		}

		c.adeptalAssistStacks++
		c.c4AdeptalAssistStacks--
	}
}

func (c *char) c6() {
	if c.Base.Cons < 6 {
		return
	}
	c.AddStatus(c6Key, c6Dur, true)
	c.SetTag(c6Key, 8)
}

func (c *char) c6mod(snap *info.Snapshot) {
	if c.Base.Cons < 6 {
		return
	}
	old := snap.Stats[attributes.CD]
	snap.Stats[attributes.CD] += c6Buff[c.skillCounter]
	c.Core.Log.NewEvent("c6 adding crit DMG", glog.LogCharacterEvent, c.Index()).
		Write("old", old).
		Write("new", snap.Stats[attributes.CD])
}

func (c *char) c6DefShredCB() info.AttackCBFunc {
	if c.Base.Cons < 6 {
		return nil
	}

	if c.Enlightened == character.EnlightenedNone {
		return nil
	}

	if !c.hasAccord {
		return nil
	}

	return func(a info.AttackCB) {
		if a.Target.Type() != info.TargettableEnemy {
			return
		}

		e, ok := a.Target.(*enemy.Enemy)
		if !ok {
			return
		}

		e.AddDefMod(info.DefMod{
			Base:  modifier.NewBaseWithHitlag("xianyun-c6-def-shred", 16*60),
			Value: -0.3,
		})
	}
}
