package yelan

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

var (
	aimedFrames     [][]int
	aimedBarbFrames []int
)

var aimedHitmarks = []int{15, 86}

const (
	aimedBarbHitmark = 32
	breakthroughAbil = "Breakthrough Barb"
)

func init() {
	aimedFrames = make([][]int, 2)

	// Aimed Shot
	aimedFrames[0] = frames.InitAbilSlice(25)
	aimedFrames[0][action.ActionDash] = aimedHitmarks[0]
	aimedFrames[0][action.ActionJump] = aimedHitmarks[0]

	// Fully-Charged Aimed Shot
	aimedFrames[1] = frames.InitAbilSlice(96)
	aimedFrames[1][action.ActionDash] = aimedHitmarks[1]
	aimedFrames[1][action.ActionJump] = aimedHitmarks[1]

	// Breakthrough Barb
	aimedBarbFrames = frames.InitAbilSlice(42)
	aimedBarbFrames[action.ActionDash] = aimedBarbHitmark
	aimedBarbFrames[action.ActionJump] = aimedBarbHitmark
}

// Aimed charge attack damage queue generator
func (c *char) Aimed(p map[string]int) (action.Info, error) {
	hold, ok := p["hold"]
	if !ok {
		hold = attacks.AimParamLv1
	}
	switch hold {
	case attacks.AimParamPhys:
	case attacks.AimParamLv1:
	default:
		return action.Info{}, fmt.Errorf("invalid hold param supplied, got %v", hold)
	}
	travel, ok := p["travel"]
	if !ok {
		travel = 10
	}
	weakspot := p["weakspot"]

	if c.breakthrough && hold == attacks.AimParamLv1 {
		c.removeBreakthrough()
		c.Core.Log.NewEvent("breakthrough state deleted", glog.LogCharacterEvent, c.Index())

		ai := info.AttackInfo{
			ActorIndex:     c.Index(),
			Abil:           breakthroughAbil,
			AttackTag:      attacks.AttackTagExtra,
			AdditionalTags: []attacks.AttackTag{attacks.AttackTagYelanBreakthrough},
			ICDTag:         attacks.ICDTagYelanBreakthrough,
			ICDGroup:       attacks.ICDGroupYelanBreakthrough,
			StrikeType:     attacks.StrikeTypePierce,
			Element:        attributes.Hydro,
			Durability:     25,
			FlatDmg:        barb[c.TalentLvlAttack()] * c.MaxHP(),
			HitWeakPoint:   weakspot == 1,
		}
		c.Core.QueueAttack(
			ai,
			combat.NewCircleHit(
				c.Core.Combat.Player(),
				c.Core.Combat.PrimaryTarget(),
				nil,
				6,
			),
			aimedBarbHitmark,
			aimedBarbHitmark+travel,
		)

		return action.Info{
			Frames:          frames.NewAbilFunc(aimedBarbFrames),
			AnimationLength: aimedBarbFrames[action.InvalidAction],
			CanQueueAfter:   aimedBarbHitmark,
			State:           action.AimState,
		}, nil
	}

	ai := info.AttackInfo{
		ActorIndex:   c.Index(),
		Abil:         "Fully-Charged Aimed Shot",
		AttackTag:    attacks.AttackTagExtra,
		ICDTag:       attacks.ICDTagNone,
		ICDGroup:     attacks.ICDGroupDefault,
		StrikeType:   attacks.StrikeTypePierce,
		Element:      attributes.Hydro,
		Durability:   25,
		Mult:         fullaim[c.TalentLvlAttack()],
		HitWeakPoint: weakspot == 1,
	}
	if hold < attacks.AimParamLv1 {
		ai.Abil = "Aimed Shot"
		ai.Element = attributes.Physical
		ai.Mult = aim[c.TalentLvlAttack()]
	}
	c.Core.QueueAttack(
		ai,
		combat.NewBoxHit(
			c.Core.Combat.Player(),
			c.Core.Combat.PrimaryTarget(),
			info.Point{Y: -0.5},
			0.1,
			1,
		),
		aimedHitmarks[hold],
		aimedHitmarks[hold]+travel,
	)

	return action.Info{
		Frames:          frames.NewAbilFunc(aimedFrames[hold]),
		AnimationLength: aimedFrames[hold][action.InvalidAction],
		CanQueueAfter:   aimedHitmarks[hold],
		State:           action.AimState,
	}, nil
}

// Breakthrough
// Yelan will enter a "Breakthrough" state after 4 seconds of not being affected by Breakthrough,
// which will cause her next Charged Aimed Shot to have 80% decreased charge time,
// and once charged, she can fire a "Breakthrough Barb" that will deal AoE Hydro DMG based on Yelan's Max HP.
func (c *char) addBreakthrough() {
	c.breakthrough = true
	c.Core.Log.NewEvent("breakthrough state added", glog.LogCharacterEvent, c.Index())
	c.breakthroughSrc = -1
}

func (c *char) removeBreakthrough() {
	c.breakthrough = false
	c.Core.Log.NewEvent("breakthrough state deleted", glog.LogCharacterEvent, c.Index())
	c.breakthroughSrc = c.Core.F
	src := c.breakthroughSrc
	c.QueueCharTask(func() {
		if src != c.breakthroughSrc {
			return
		}
		c.addBreakthrough()
	}, 4*60)
}
