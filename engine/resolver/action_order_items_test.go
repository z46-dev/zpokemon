package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestQuickClawAndQuickDrawPrecedeSpeedButRespectMovePriority checks action-order modifiers.
func TestQuickClawAndQuickDrawPrecedeSpeedButRespectMovePriority(t *testing.T) {
	var (
		player  engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		trainer engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		state   engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Tackle, moves.ByID.Quickattack}, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, Speed: 10}, HP: 1000, MaxHP: 1000, Item: items.ByID.Quickclaw}}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Squirtle, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, Speed: 500}, HP: 1000, MaxHP: 1000}}},
			},
		}
		actions []engine.PlayerAction = []engine.PlayerAction{
			{PlayerID: "p1", Actor: player, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
			{PlayerID: "p2", Actor: trainer, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
		}
		result engine.Resolution
		err    error
	)

	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, actions); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, "p1", result.Events[0].PlayerID)
	state.Players[0].Team[0].Item = nil
	state.Players[0].Team[0].Ability = abilities.ByID.Quickdraw
	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, actions); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, "p1", result.Events[0].PlayerID)
	actions[1].Action.Move = moves.ByID.Quickattack
	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, actions); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, "p2", result.Events[0].PlayerID)
}
