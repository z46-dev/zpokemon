package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestShadowShieldReducesDamageOnlyAtFullHP verifies its shared Multiscale behavior.
func TestShadowShieldReducesDamageOnlyAtFullHP(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		fullHP   engine.Resolution
		damaged  engine.Resolution
	)

	defender.Ability = abilities.ByID.Shadowshield
	fullHP = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	defender.HP = 250
	damaged = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Less(t, moveDamage(fullHP), moveDamage(damaged))
}
