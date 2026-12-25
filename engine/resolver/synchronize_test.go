package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestSynchronizeReflectsBurnAndHonorsSuppression checks its battle status path.
func TestSynchronizeReflectsBurnAndHonorsSuppression(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Willowisp, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Synchronize
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Willowisp}, fixedRandom{})
	assert.Equal(t, moves.StatusBurn, result.State.Players[1].Team[0].Status)
	assert.Equal(t, moves.StatusBurn, result.State.Players[0].Team[0].Status)

	defender.Volatile.GastroAcid = true
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Willowisp}, fixedRandom{})
	assert.Equal(t, moves.StatusBurn, result.State.Players[1].Team[0].Status)
	assert.Empty(t, result.State.Players[0].Team[0].Status)
}
