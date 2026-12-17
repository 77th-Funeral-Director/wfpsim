package hutao

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

type char struct {
	*tmpl.Character
	hasAccord bool

	a1buff    []float64
	a4buff    []float64
	ppbuff    []float64
	c1Stacks  int
	c1CaCount int
	c4buff    []float64
	c6buff    []float64
	c6CDbuff  []float64
	applyA1   bool

	burstHealCount  int
	burstHealAmount info.HealInfo
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 60
	c.NormalHitNum = normalHitNum
	c.SkillCon = 3
	c.BurstCon = 5

	enlightened, ok := p.Params["enlightened"]
	if !ok {
		// default enlightened is enabled
		enlightened = 1
	}
	if enlightened != 0 {
		c.Enlightened = character.EnlightenedYang
	}

	w.Character = &c

	return nil
}

func (c *char) Init() error {
	c.enlightenedInit()

	c.onExitField()

	c.a1Init()

	c.ppbuff = make([]float64, attributes.EndStatType)

	c.a4()

	c.c1AccordInit()
	if c.Base.Cons > 4 {
		c.c4()
	}

	if c.Base.Cons >= 6 {
		c.c6()
	}
	return nil
}

func (c *char) onExitField() {
	c.Core.Events.Subscribe(event.OnCharacterSwap, func(_ ...any) {
		if c.StatModIsActive(paramitaBuff) {
			c.a1OnSkillEnd()
			c.DeleteStatMod(paramitaBuff)
		}
	}, "hutao-exit")
}

func (c *char) ActionStam(a action.Action, p map[string]int) float64 {
	if a == action.ActionCharge {
		if c.StatModIsActive(paramitaBuff) && c.Base.Cons >= 1 {
			return 0
		}
		return 25
	}
	return c.Character.ActionStam(a, p)
}

func (c *char) Snapshot(ai *info.AttackInfo) info.Snapshot {
	ds := c.Character.Snapshot(ai)

	if c.StatModIsActive(paramitaBuff) {
		switch ai.AttackTag {
		case attacks.AttackTagNormal:
		case attacks.AttackTagExtra:
		case attacks.AttackTagPlunge:
		default:
			return ds
		}
		ai.Element = attributes.Pyro
	}
	return ds
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 10
	}
	return c.Character.AnimationStartDelay(k)
}
