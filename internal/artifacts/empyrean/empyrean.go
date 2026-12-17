package empyrean

import (
	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
	"github.com/genshinsim/gcsim/pkg/enemy"
	"github.com/genshinsim/gcsim/pkg/modifier"
)

type Set struct {
	Index int
	Count int
}

func (s *Set) SetIndex(idx int) { s.Index = idx }
func (s *Set) GetCount() int    { return s.Count }
func (s *Set) Init() error      { return nil }

func NewSet(c *core.Core, char *character.CharWrapper, count int, param map[string]int) (info.Set, error) {
	s := Set{Count: count}

	if count < 2 {
		return &s, nil
	}
	m := make([]float64, attributes.EndStatType)
	m[attributes.ER] = 0.20
	char.AddStatMod(character.StatMod{
		Base:         modifier.NewBase("empyrean-2pc", -1),
		AffectedStat: attributes.ER,
		Amount: func() []float64 {
			return m
		},
	})

	if count < 4 {
		return &s, nil
	}

	m2 := make([]float64, attributes.EndStatType)
	m2[attributes.DmgP] = 0.25

	char.AddAttackMod(character.AttackMod{
		Base: modifier.NewBase("empyrean-4pc-self", -1),
		Amount: func(atk *info.AttackEvent, t info.Target) []float64 {
			switch atk.Info.AttackTag {
			case attacks.AttackTagElementalBurst:
			case attacks.AttackTagElementalArt:
			case attacks.AttackTagElementalArtHold:
			default:
				return nil
			}
			return m2
		},
	})

	m3 := make([]float64, attributes.EndStatType)
	for _, i := range []attributes.Stat{
		attributes.PyroP,
		attributes.HydroP,
		attributes.CryoP,
		attributes.ElectroP,
		attributes.AnemoP,
		attributes.GeoP,
		attributes.DendroP,
	} {
		m3[i] = 0.30
	}

	c.Events.Subscribe(event.OnEnemyHit, func(args ...any) {
		_, ok := args[0].(*enemy.Enemy)
		if !ok {
			return
		}

		atk, ok := args[1].(*info.AttackEvent)
		if !ok {
			return
		}

		if atk.Info.ActorIndex != char.Index() {
			return
		}

		switch atk.Info.AttackTag {
		case attacks.AttackTagElementalBurst:
		case attacks.AttackTagElementalArt:
		case attacks.AttackTagElementalArtHold:
		default:
			return
		}

		for _, ch := range c.Player.Chars() {
			if ch.Enlightened.IsNone() {
				continue
			}
			ch.AddStatMod(character.StatMod{
				Base: modifier.NewBaseWithHitlag("empyrean-4pc", 10*60),
				Amount: func() []float64 {
					return m3
				},
			})
		}
	}, "subscription")

	return &s, nil
}
