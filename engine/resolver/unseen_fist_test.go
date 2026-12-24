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

// TestUnseenFistBypassesProtectForContactMoves verifies contact-only protection bypass.
func TestUnseenFistBypassesProtectForContactMoves(t *testing.T) {
	var (
		attacker engine.Pokemon       = mechanicPokemon(species.ByID.Urshifu, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 50})
		defender engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Protect, 500, 500, engine.StatSpread{Defense: 100, Speed: 100})
		state    engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
			},
		}
		attackerTarget engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		defenderTarget engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		battleResolver *resolver.Resolver   = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		result         engine.Resolution
		err            error
	)

	state.Players[0].Team[0].Ability = abilities.ByID.Unseenfist

	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: attackerTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &defenderTarget}},
		{PlayerID: "p2", Actor: defenderTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Protect}},
	}); err != nil {
		t.Fatalf("resolve Unseen Fist turn: %v", err)
	}

	assert.Less(t, result.State.Players[1].Team[0].HP, 500)
	assert.NotContains(t, result.Events, engine.Event{Kind: engine.EventMoveBlocked})
}
