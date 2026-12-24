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

// TestTruantAlternatesActionsWithoutSpendingPPOnLoafing verifies its turn-to-turn state.
func TestTruantAlternatesActionsWithoutSpendingPPOnLoafing(t *testing.T) {
	var (
		attacker       engine.Pokemon = mechanicPokemon(species.ByID.Slaking, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender       engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		result         engine.Resolution
		next           engine.Resolution
		actor          engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		battleResolver *resolver.Resolver   = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		err            error
	)

	attacker.Ability = abilities.ByID.Truant
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.True(t, result.State.Players[0].Team[0].TruantLoafing)

	if next, err = battleResolver.Resolve(result.State, []engine.PlayerAction{{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}}}); err != nil {
		t.Fatalf("resolve Truant loafing turn: %v", err)
	}

	assert.Equal(t, engine.EventMoveFailed, next.Events[0].Kind)
	assert.False(t, next.State.Players[0].Team[0].TruantLoafing)
	assert.Equal(t, result.State.Players[0].Team[0].PP[0].Current, next.State.Players[0].Team[0].PP[0].Current)
}
