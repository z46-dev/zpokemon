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

// TestUnsupportedMoveDataFailsTheMoveWithoutAbortingTheTurn checks static move-data gaps at the action boundary.
func TestUnsupportedMoveDataFailsTheMoveWithoutAbortingTheTurn(t *testing.T) {
	var (
		move     moves.Move           = *moves.ByID.Tackle
		actor    engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, &move, 500, 500, engine.StatSpread{Attack: 100, Defense: 100})
		defender engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100})
		state    engine.StateSnapshot = mechanicState(actor, defender)
		result   engine.Resolution
		err      error
	)
	move.Effects.Secondaries = []moves.SecondaryEffect{{Chance: 50, VolatileStatus: moves.VolatileStatus("unsupported-test-effect")}}

	result, err = resolver.NewSeeded(regulation.Champions(), 5).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1",
		Actor:    engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0},
		Action:   engine.Action{Kind: engine.ActionUseMove, Move: &move},
	}})
	if !assert.NoError(t, err) {
		return
	}
	if assert.NotEmpty(t, result.Events) {
		assert.Equal(t, engine.EventMoveFailed, result.Events[len(result.Events)-1].Kind)
	}
}

// TestUnsupportedMoveAccuracyFailsTheMoveWithoutAbortingTheTurn checks malformed accuracy metadata safely.
func TestUnsupportedMoveAccuracyFailsTheMoveWithoutAbortingTheTurn(t *testing.T) {
	var (
		move     moves.Move           = *moves.ByID.Tackle
		actor    engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, &move, 500, 500, engine.StatSpread{Attack: 100, Defense: 100})
		defender engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100})
		state    engine.StateSnapshot = mechanicState(actor, defender)
		result   engine.Resolution
		err      error
	)
	move.Accuracy = 0

	result, err = resolver.NewSeeded(regulation.Champions(), 5).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1",
		Actor:    engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0},
		Action:   engine.Action{Kind: engine.ActionUseMove, Move: &move},
	}})
	if !assert.NoError(t, err) {
		return
	}
	if assert.NotEmpty(t, result.Events) {
		assert.Equal(t, engine.EventMoveFailed, result.Events[len(result.Events)-1].Kind)
	}
}
