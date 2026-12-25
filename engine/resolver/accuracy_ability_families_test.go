package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestAccuracyAbilityFamiliesCoverConfusionStatusAndAlliedBoosts checks accuracy modifiers in one resolver path.
func TestAccuracyAbilityFamiliesCoverConfusionStatusAndAlliedBoosts(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Tangledfeet
	defender.ConfusionTurns = 2
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 55})
	assert.Equal(t, 500, result.State.Players[1].Team[0].HP)

	defender.Volatile.GastroAcid = true
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 55})
	assert.Less(t, result.State.Players[1].Team[0].HP, 500)

	attacker = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Willowisp, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Wonderskin
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Willowisp}, fixedRandom{value: 55})
	assert.Empty(t, result.State.Players[1].Team[0].Status)

	attacker = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Rockslide, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
	attacker.Ability = abilities.ByID.Victorystar
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Rockslide}, fixedRandom{value: 95})
	assert.Less(t, result.State.Players[1].Team[0].HP, 500)
}

// TestIlluminateProtectsAccuracyAndIgnoresTargetEvasion verifies both battle effects.
func TestIlluminateProtectsAccuracyAndIgnoresTargetEvasion(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Ability = abilities.ByID.Illuminate
	defender.Stages.Evasion = 6
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 99})
	assert.Less(t, result.State.Players[1].Team[0].HP, 500)

	attacker.Volatile.GastroAcid = true
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 99})
	assert.Equal(t, 500, result.State.Players[1].Team[0].HP)

	attacker = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Sandattack, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Illuminate
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Sandattack}, fixedRandom{})
	assert.Equal(t, 0, result.State.Players[1].Team[0].Stages.Accuracy)
}
