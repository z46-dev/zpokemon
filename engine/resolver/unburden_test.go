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

// TestUnburdenActivatesAfterItemRemovalAndChangesActionOrder verifies persistent speed activation.
func TestUnburdenActivatesAfterItemRemovalAndChangesActionOrder(t *testing.T) {
	var (
		holder engine.Pokemon       = mechanicPokemon(species.ByID.Drifblim, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, Speed: 100})
		foe    engine.Pokemon       = mechanicPokemon(species.ByID.Meowscarada, moves.ByID.Knockoff, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, Speed: 150})
		state  engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{holder}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
		}
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		result         engine.Resolution
		err            error
	)

	state.Players[0].Team[0].Ability = abilities.ByID.Unburden
	state.Players[0].Team[0].Item = items.ByID.Leftovers

	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Knockoff, Target: &engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}}}}); err != nil {
		t.Fatalf("remove Unburden holder item: %v", err)
	}

	assert.True(t, result.State.Players[0].Team[0].UnburdenActive)

	if result, err = battleResolver.Resolve(result.State, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
	}); err != nil {
		t.Fatalf("resolve actions after Unburden activation: %v", err)
	}

	for _, event := range result.Events {
		if event.Kind == engine.EventMoveUsed {
			assert.Equal(t, "p1", event.PlayerID)
			return
		}
	}

	t.Fatal("expected an action to resolve")
}
