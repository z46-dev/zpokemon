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

// TestGrassKnotResolvesWithItsVariablePower verifies a zero-base-power dex record reaches damage resolution.
func TestGrassKnotResolvesWithItsVariablePower(t *testing.T) {
	assert.True(t, moves.ByID.Grassknot.BasePowerCallback)
	assert.Equal(t, moves.BasePowerModeTargetWeight, moves.ByID.Grassknot.Effects.BasePowerMode)
	assert.Equal(t, 160, moves.ByID.Grassknot.Effects.ZMoveBasePower)

	var (
		actorTarget engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		state       engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Grassknot}, Level: 50, Stats: engine.StatSpread{SpecialAttack: 120}, HP: 500, MaxHP: 500}}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Snorlax, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50, Stats: engine.StatSpread{SpecialDefense: 100}, HP: 1000, MaxHP: 1000}}},
			},
		}
		result engine.Resolution
		err    error
	)

	result, err = resolver.NewSeeded(regulation.Champions(), 1).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: actorTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Grassknot},
	}})
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, engine.EventMoveUsed, result.Events[0].Kind)
	assert.Greater(t, result.Events[0].Amount, 0)
}
