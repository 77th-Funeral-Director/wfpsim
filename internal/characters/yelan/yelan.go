package yelan

import (
	tmpl "github.com/genshinsim/gcsim/internal/template/character"
	"github.com/genshinsim/gcsim/internal/template/minazuki"
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

const (
	breakthroughStatus = "yelan_breakthrough"
	c6Status           = "yelan_c6"
	burstKey           = "yelanburst"
	burstICDKey        = "yelanburstICD"
)

type char struct {
	*tmpl.Character
	a4buff          []float64
	breakthrough    bool // tracks breakthrough state
	breakthroughSrc int
	c1OnSkillHitCb  func(a info.AttackCB)
	c2icd           int
	c6count         int
	c4count         int // keep track of number of enemies tagged
	burstWatcher    *minazuki.Watcher
	burstTravel     int
	hasAccord       bool
	c2A4BonusDmg    float64
}

func NewChar(s *core.Core, w *character.CharWrapper, p info.CharacterProfile) error {
	c := char{}
	c.Character = tmpl.NewWithWrapper(s, w)

	c.EnergyMax = 70
	c.NormalHitNum = normalHitNum
	c.BurstCon = 3
	c.SkillCon = 5

	c.c2icd = 0
	c.c6count = 0

	c.burstTravel = 20

	breakthrough, ok := p.Params["breakthrough"]
	if !ok || breakthrough > 0 {
		c.addBreakthrough()
	} else {
		c.removeBreakthrough()
	}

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
	c.a4buff = make([]float64, attributes.EndStatType)
	c.a1()

	w, err := minazuki.New(
		minazuki.WithMandatory(keys.Yelan, "yelan burst", burstKey, burstICDKey, 60, c.burstWaveWrapper, c.Core),
		minazuki.WithAnimationDelayCheck(info.AnimationYelanN0StartDelay, c.shouldDelay),
	)
	if err != nil {
		return err
	}
	c.burstWatcher = w

	c.enlightenedInit()
	c.c1Init()
	c.c2Init()
	c.c6Init()
	return nil
}

func (c *char) Condition(fields []string) (any, error) {
	switch fields[0] {
	case "breakthrough":
		return c.breakthrough, nil
	default:
		return c.Character.Condition(fields)
	}
}

func (c *char) AnimationStartDelay(k info.AnimationDelayKey) int {
	if k == info.AnimationXingqiuN0StartDelay {
		return 9
	}
	if k == info.AnimationYelanN0StartDelay {
		return 6
	}
	return c.Character.AnimationStartDelay(k)
}

func (c *char) shouldDelay() bool {
	return c.Core.Player.ActiveChar().NormalCounter == 1
}
