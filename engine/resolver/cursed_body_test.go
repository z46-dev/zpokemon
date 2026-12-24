package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestCursedBodyCanDisableTheMoveThatHitItsHolder verifies the shared Disable volatile path.
func TestCursedBodyCanDisableTheMoveThatHitItsHolder(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Flamethrower, 500, 500, engine.StatSpread{SpecialAttack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Gastly, moves.ByID.Shadowball, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Cursedbody
	defender.LastMove = moves.ByID.Shadowball
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}, fixedRandom{value: 0})
	assert.Equal(t, moves.ByID.Shadowball, result.State.Players[1].Team[0].Volatile.DisabledMove)
	assert.Equal(t, uint8(4), result.State.Players[1].Team[0].Volatile.DisableTurns)
}
