package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestSkillLinkGuaranteesTheMaximumHitCount verifies the shared multi-hit roll path.
func TestSkillLinkGuaranteesTheMaximumHitCount(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Bulletseed, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Ability = abilities.ByID.Skilllink
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bulletseed}, fixedRandom{value: 0})
	assert.Equal(t, 5, result.Events[0].HitCount)
}
