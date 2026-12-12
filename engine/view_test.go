package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestViewForLimitsDataToTheRequestingPlayer verifies hidden opponent state is redacted.
func TestViewForLimitsDataToTheRequestingPlayer(t *testing.T) {
	var (
		config Config = testConfig(&fakeClock{now: time.Now()}, TurnResolverFunc(noOpResolver))
		battle *Battle
		err    error
	)

	config.Regulation = regulation.Champions()
	if battle, err = NewBattle(config); !assert.NoError(t, err) {
		return
	}

	var view PlayerView
	if view, err = battle.ViewFor("player-one"); !assert.NoError(t, err) {
		return
	}

	if !assert.Len(t, view.Requests, 1) || !assert.Len(t, view.Opponents, 1) {
		return
	}

	assert.Equal(t, "player-one", view.Requests[0].PlayerID)
	assert.Equal(t, HealthPoints, view.Player.Team[0].Health.Unit)
	assert.Equal(t, HealthPercentage, view.Opponents[0].Team[0].Health.Unit)
	assert.Equal(t, float64(100), view.Opponents[0].Team[0].Health.Maximum)
	assert.Empty(t, view.Opponents[0].Team[0].Moves)
	assert.NotEqual(t, float64(battle.state.Players[1].Team[0].MaxHP), view.Opponents[0].Team[0].Health.Maximum)
}
