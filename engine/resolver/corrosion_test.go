package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestCorrosionAllowsPoisoningSteelTypes checks the ability bypasses only type-based poison immunity.
func TestCorrosionAllowsPoisoningSteelTypes(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Toxic, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Steelix, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution
	)

	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Toxic}, fixedRandom{})
	assert.Empty(t, result.State.Players[1].Team[0].Status)

	attacker.Ability = abilities.ByID.Corrosion
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Toxic}, fixedRandom{})
	assert.Equal(t, moves.StatusToxic, result.State.Players[1].Team[0].Status)

	attacker.Volatile.GastroAcid = true
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Toxic}, fixedRandom{})
	assert.Empty(t, result.State.Players[1].Team[0].Status)
}
