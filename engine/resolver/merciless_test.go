package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestMercilessAlwaysCritsPoisonedTargets checks poison and ability suppression.
func TestMercilessAlwaysCritsPoisonedTargets(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Toxapex, moves.ByID.Surf, 500, 500, engine.StatSpread{SpecialAttack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Ability = abilities.ByID.Merciless
	defender.Status = moves.StatusPoison
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Surf}, fixedRandom{value: 1})
	assert.True(t, result.Events[0].Critical)

	attacker.Volatile.GastroAcid = true
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Surf}, fixedRandom{value: 1})
	assert.False(t, result.Events[0].Critical)
}
