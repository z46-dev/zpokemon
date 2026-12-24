package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestInfiltratorBypassesSubstituteForDamageAndStatus verifies both shared substitute paths.
func TestInfiltratorBypassesSubstituteForDamageAndStatus(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, SpecialAttack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Ability = abilities.ByID.Infiltrator
	defender.SubstituteHP = 100

	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Less(t, result.State.Players[1].Team[0].HP, 500)
	assert.Equal(t, 100, result.State.Players[1].Team[0].SubstituteHP)

	attacker.Moves = []*moves.Move{moves.ByID.Toxic}
	defender.Status = ""
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Toxic}, fixedRandom{})
	assert.Equal(t, moves.StatusToxic, result.State.Players[1].Team[0].Status)
	assert.Equal(t, 100, result.State.Players[1].Team[0].SubstituteHP)
}
