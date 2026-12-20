package shenhe

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	skillBuff []float64
	burstBuff []float64
	c2buff    []float64
	c4count   int
	hasAccord bool
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 80
	c.NormalHitNum = normalHitNum
	c.BurstCon = 5
	c.SkillCon = 3

	c.c4count = 0

	if c.Base.Cons >= 1 {
		c.SetNumCharges(action.ActionSkill, 2)
	}

	enlightened, ok := p.Params["enlightened"]
	if !ok {
		// default enlightened is enabled
		enlightened = 1
	}
	if enlightened != 0 {
		c.Enlightened = character.EnlightenedYin
	}

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.enlightenedInit()

	c.skillBuff = make([]float64, attributes.EndStatType)
	c.skillBuff[attributes.DmgP] = 0.15

	if c.Base.Cons >= 2 && c.Enlightened.IsSome() && c.hasAccord {
		c.skillBuff[attributes.DmgP] = 0.6
	}

	c.quillDamageMod()

	c.burstBuff = make([]float64, attributes.EndStatType)
	c.burstBuff[attributes.CryoP] = 0.15

	if c.Base.Cons >= 2 {
		c.c2buff = make([]float64, attributes.EndStatType)
		c.c2buff[attributes.CD] = 0.15
	}

	return nil
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 12
	}
	return c.Character.AnimationStartDelay(k)
}
