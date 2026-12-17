package hutao

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
)

func (c *char) Walk(p map[string]int) (action.Info, error) {
	if c.Core.Player.CurrentState() != action.PlungeAttackState {
		return action.Info{}, fmt.Errorf("%v: No action followed by walk (except low_plunge and high_plunge) has proper frames.", c.Base.Key)
	}
	return c.Character.Walk(p)
}
