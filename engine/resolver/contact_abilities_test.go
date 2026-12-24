package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestContactAbilityFamiliesChecksRecoilStatusAndBoostHandlers checks representative contact reactions.
func TestContactAbilityFamiliesChecksRecoilStatusAndBoostHandlers(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Roughskin
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, &sequenceRandom{values: []int{0, 0, 0}})
	assert.Equal(t, 438, result.State.Players[0].Team[0].HP)

	defender.Ability = abilities.ByID.Static
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, &sequenceRandom{values: []int{0, 0, 0, 0}})
	assert.Equal(t, moves.StatusParalysis, result.State.Players[0].Team[0].Status)

	attacker.Ability = abilities.ByID.Poisontouch
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, &sequenceRandom{values: []int{0, 0, 0, 0}})
	assert.Equal(t, moves.StatusPoison, result.State.Players[1].Team[0].Status)
}

// TestAftermathDamagesAContactAttackerThatKnocksOutItsHolder checks the faint-triggered reaction.
func TestAftermathDamagesAContactAttackerThatKnocksOutItsHolder(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 250, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1, 500, engine.StatSpread{Attack: 100, Defense: 30, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Aftermath
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 1})
	assert.Equal(t, 375, result.State.Players[0].Team[0].HP)
	assert.Equal(t, 0, result.State.Players[1].Team[0].HP)
}

// TestAngerPointSetsAttackToMaximumAfterACriticalHit checks the critical-hit reaction.
func TestAngerPointSetsAttackToMaximumAfterACriticalHit(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 250, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Volatile.FocusEnergy = true
	defender.Ability = abilities.ByID.Angerpoint
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Equal(t, 6, result.State.Players[1].Team[0].Stages.Attack)
}
