package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestKnockoutBoostAbilitiesApplyTheirStatStage checks Moxie and Beast Boost shared KO handling.
func TestKnockoutBoostAbilitiesApplyTheirStatStage(t *testing.T) {
	var (
		actor    engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 200, SpecialAttack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 1, 500, engine.StatSpread{Defense: 100, Speed: 50})
	)

	actor.Ability = abilities.ByID.Moxie

	var result engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.Equal(t, 1, result.State.Players[0].Team[0].Stages.Attack)

	actor.Ability = abilities.ByID.Beastboost
	actor.Stats = engine.StatSpread{Attack: 100, SpecialAttack: 150, Speed: 80}
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.Equal(t, 1, result.State.Players[0].Team[0].Stages.SpecialAttack)
}
