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
	assert.Len(t, view.Requests[0].Options, 1)
	assert.Equal(t, 20, view.Requests[0].Options[0].PP.Maximum)
	assert.Equal(t, HealthPoints, view.Player.Team[0].Health.Unit)
	assert.Equal(t, 20, view.Player.Team[0].MoveOptions[0].PP.Current)
	assert.Equal(t, HealthPercentage, view.Opponents[0].Team[0].Health.Unit)
	assert.Equal(t, float64(100), view.Opponents[0].Team[0].Health.Maximum)
	assert.Empty(t, view.Opponents[0].Team[0].Moves)
	assert.NotEqual(t, float64(battle.state.Players[1].Team[0].MaxHP), view.Opponents[0].Team[0].Health.Maximum)
}

// TestViewForKeepsOpponentPPChangesPrivate checks PP-change details only reach the affected side.
func TestViewForKeepsOpponentPPChangesPrivate(t *testing.T) {
	var (
		config Config = testConfig(&fakeClock{now: time.Now()}, TurnResolverFunc(noOpResolver))
		battle *Battle
		err    error
		target PokemonTarget = PokemonTarget{SideID: "player-two", PlayerID: "player-two", TeamIndex: 0}
	)

	if battle, err = NewBattle(config); !assert.NoError(t, err) {
		return
	}

	battle.result = &TurnResult{Events: []Event{{Kind: EventPPChanged, Target: &target, Move: battle.state.Players[1].Team[0].Moves[0], Amount: -2}}}

	var opponentView PlayerView
	if opponentView, err = battle.ViewFor("player-one"); !assert.NoError(t, err) {
		return
	}

	assert.Empty(t, opponentView.Events)

	var ownerView PlayerView
	if ownerView, err = battle.ViewFor("player-two"); !assert.NoError(t, err) {
		return
	}

	assert.Len(t, ownerView.Events, 1)
	assert.Equal(t, -2, ownerView.Events[0].Amount)
}
