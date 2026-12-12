package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestResolveChargeAndTarShotApplyTheirDamageModifiers checks two volatile damage changes.
func TestResolveChargeAndTarShotApplyTheirDamageModifiers(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Charge, 100, 100, engine.StatSpread{SpecialAttack: 100, Speed: 50})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 40})
		result   engine.Resolution
	)

	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Charge}, &sequenceRandom{values: []int{0}})
	assert.True(t, result.State.Players[0].Team[0].Charged)
	attacker = result.State.Players[0].Team[0]
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Thunderbolt}, &sequenceRandom{values: []int{0, 0}})
	assert.False(t, result.State.Players[0].Team[0].Charged)
	assert.Greater(t, result.Events[0].Amount, 1)
	attacker = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tarshot, 100, 100, engine.StatSpread{Speed: 50})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Speed: 40, SpecialDefense: 100})
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tarshot}, &sequenceRandom{values: []int{0}})
	assert.True(t, result.State.Players[1].Team[0].Tarred)
	assert.Equal(t, -1, result.State.Players[1].Team[0].Stages.Speed)
}

// TestResolveGroundingAndLiftEffectsChangeGroundMoveInteractions verifies Magnet Rise, Telekinesis, and Smack Down.
func TestResolveGroundingAndLiftEffectsChangeGroundMoveInteractions(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Mudshot, 100, 100, engine.StatSpread{SpecialAttack: 100, Speed: 50})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 40})
		result   engine.Resolution
	)

	defender.MagnetRiseTurns = 3
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Mudshot}, &sequenceRandom{values: []int{0}})
	assert.Equal(t, 500, result.State.Players[1].Team[0].HP)
	defender = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 40})
	defender.TelekinesisTurns = 3
	attacker = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Thunderbolt, 100, 100, engine.StatSpread{SpecialAttack: 100, Speed: 50})
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Thunderbolt}, &sequenceRandom{values: []int{99, 0}})
	assert.Less(t, result.State.Players[1].Team[0].HP, 500)
	attacker = mechanicPokemon(species.ByID.Rhydon, moves.ByID.Smackdown, 500, 500, engine.StatSpread{Attack: 100, Speed: 50})
	defender = mechanicPokemon(species.ByID.Charizard, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 40})
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Smackdown}, &sequenceRandom{values: []int{0, 0}})
	assert.True(t, result.State.Players[1].Team[0].Grounded)
}
