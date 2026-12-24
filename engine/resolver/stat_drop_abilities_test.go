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

// TestStatDropProtectionAbilitiesBlockDropsAndRespectSuppression checks the shared protection path.
func TestStatDropProtectionAbilitiesBlockDropsAndRespectSuppression(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Growl, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Clearbody

	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Growl}, fixedRandom{})
	assert.Equal(t, 0, result.State.Players[1].Team[0].Stages.Attack)
	assert.Equal(t, engine.EventMoveBlocked, result.Events[0].Kind)

	defender.Volatile.GastroAcid = true
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Growl}, fixedRandom{})
	assert.Equal(t, -1, result.State.Players[1].Team[0].Stages.Attack)
}

// TestDefiantAndCompetitiveRespondToOpponentStatDrops checks shared stage-drop reactions.
func TestDefiantAndCompetitiveRespondToOpponentStatDrops(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Growl, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Defiant
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Growl}, fixedRandom{})
	assert.Equal(t, 1, result.State.Players[1].Team[0].Stages.Attack)

	defender.Ability = abilities.ByID.Competitive
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Growl}, fixedRandom{})
	assert.Equal(t, -1, result.State.Players[1].Team[0].Stages.Attack)
	assert.Equal(t, 2, result.State.Players[1].Team[0].Stages.SpecialAttack)
}

// TestClearAmuletPreventsOpponentStatDrops checks the held item uses the shared stage path.
func TestClearAmuletPreventsOpponentStatDrops(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Growl, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Item = items.ByID.Clearamulet
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Growl}, fixedRandom{})
	assert.Equal(t, 0, result.State.Players[1].Team[0].Stages.Attack)

	defender.Volatile.EmbargoTurns = 1
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Growl}, fixedRandom{})
	assert.Equal(t, -1, result.State.Players[1].Team[0].Stages.Attack)
}

// TestWhiteHerbRestoresAllNegativeStagesWhenOneIsLowered checks item behavior after a stat drop.
func TestWhiteHerbRestoresAllNegativeStagesWhenOneIsLowered(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Growl, 500, 500, engine.StatSpread{Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Speed: 50})
	)

	defender.Stages.Defense = -1
	defender.Item = items.ByID.Whiteherb

	var result engine.Resolution = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Growl}, fixedRandom{})
	assert.Equal(t, moves.StatStages{}, result.State.Players[1].Team[0].Stages)
	assert.Nil(t, result.State.Players[1].Team[0].Item)
}

// TestWhiteHerbRestoresSelfInflictedDrops checks that self-lowering moves also consume it.
func TestWhiteHerbRestoresSelfInflictedDrops(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Closecombat, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 50, Defense: 100, SpecialAttack: 50, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Item = items.ByID.Whiteherb
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Closecombat}, fixedRandom{})
	assert.Equal(t, moves.StatStages{}, result.State.Players[0].Team[0].Stages)
	assert.Nil(t, result.State.Players[0].Team[0].Item)
}
