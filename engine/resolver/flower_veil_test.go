package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestFlowerVeilProtectsGrassTypesFromStatusAndStatDrops checks both shared protection paths.
func TestFlowerVeilProtectsGrassTypesFromStatusAndStatDrops(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Toxic, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Flowerveil
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Toxic}, fixedRandom{})
	assert.Empty(t, result.State.Players[1].Team[0].Status)

	attacker.Moves = []*moves.Move{moves.ByID.Growl}
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Growl}, fixedRandom{})
	assert.Equal(t, 0, result.State.Players[1].Team[0].Stages.Attack)

	defender.Volatile.GastroAcid = true
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Growl}, fixedRandom{})
	assert.Equal(t, -1, result.State.Players[1].Team[0].Stages.Attack)
}
