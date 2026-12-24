package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestLongReachPreventsContactTriggeredItemDamage verifies Long Reach suppresses contact effects.
func TestLongReachPreventsContactTriggeredItemDamage(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Decidueye, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 150, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Ability = abilities.ByID.Longreach
	defender.Item = items.ByID.Rockyhelmet
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Equal(t, 500, result.State.Players[0].Team[0].HP)
	assert.Less(t, result.State.Players[1].Team[0].HP, 500)
}
