package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestSpreadMoveWithNoActiveOpposingTargetsFailsWithoutAbortingTheBattle checks a fainted opposing slot cleanly.
func TestSpreadMoveWithNoActiveOpposingTargetsFailsWithoutAbortingTheBattle(t *testing.T) {
	var (
		actor engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Rockslide}, Level: 50, Stats: engine.StatSpread{Attack: 100}, HP: 100, MaxHP: 100}}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Squirtle, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50, Stats: engine.StatSpread{Defense: 100}, HP: 0, MaxHP: 100}}},
			},
		}
		result engine.Resolution
		err    error
	)

	result, err = resolver.NewSeeded(regulation.Champions(), 1).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Rockslide},
	}})
	if !assert.NoError(t, err) {
		return
	}
	if assert.NotEmpty(t, result.Events) {
		assert.Equal(t, engine.EventMoveFailed, result.Events[0].Kind)
	}
}
