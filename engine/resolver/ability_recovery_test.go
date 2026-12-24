package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestStatusRecoveryAbilitiesCoverRainChanceAndSleep checks shared end-turn and sleep timing.
func TestStatusRecoveryAbilitiesCoverRainChanceAndSleep(t *testing.T) {
	var (
		state         engine.StateSnapshot
		result        engine.Resolution
		err           error
		statusChanged bool
	)

	state.Sides = []engine.Side{{ID: "red"}}
	state.Players = []engine.Player{{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{
		{Species: species.ByID.Bulbasaur, Ability: abilities.ByID.Hydration, Status: moves.StatusBurn, HP: 50, MaxHP: 50},
	}}}

	state.Field.Weather = engine.WeatherState{Kind: moves.WeatherRain, Turns: 3}
	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, nil); !assert.NoError(t, err) {
		return
	}

	assert.Empty(t, result.State.Players[0].Team[0].Status)
	for _, event := range result.Events {
		statusChanged = statusChanged || event.Kind == engine.EventStatusChanged
	}

	assert.True(t, statusChanged)

	state.Field.Weather.Kind = moves.WeatherNone
	state.Players[0].Team[0].Ability = abilities.ByID.Shedskin
	state.Players[0].Team[0].Status = moves.StatusPoison
	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, nil); !assert.NoError(t, err) {
		return
	}

	assert.Empty(t, result.State.Players[0].Team[0].Status)

	state.Players[0].Team[0].Ability = abilities.ByID.Earlybird
	state.Players[0].Team[0].Status = moves.StatusSleep
	state.Players[0].Team[0].SleepTurns = 2
	state.Players[0].Team[0].Moves = []*moves.Move{moves.ByID.Tackle}
	state.Players = append(state.Players, engine.Player{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Squirtle, HP: 50, MaxHP: 50}}})
	state.Sides = append(state.Sides, engine.Side{ID: "blue"})

	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle},
	}}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, uint8(0), result.State.Players[0].Team[0].SleepTurns)
	assert.Equal(t, engine.EventMoveFailed, result.Events[0].Kind)
}
