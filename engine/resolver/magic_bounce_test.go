package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestMagicBounceReflectsTargetedStatusMoves verifies reflected effects apply to the original user.
func TestMagicBounceReflectsTargetedStatusMoves(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Toxic, 500, 500, engine.StatSpread{Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Meowscarada, moves.ByID.Tackle, 500, 500, engine.StatSpread{Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Magicbounce
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Toxic}, fixedRandom{})
	assert.Equal(t, moves.StatusToxic, result.State.Players[0].Team[0].Status)
	assert.Empty(t, result.State.Players[1].Team[0].Status)
	assert.Contains(t, result.Events, engine.Event{Kind: engine.EventMoveReflected, Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Move: moves.ByID.Toxic, Target: &engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}})
}
