package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestHitResponseAbilitiesApplyTheirBoostOrCharge checks shared post-hit ability handling.
func TestHitResponseAbilitiesApplyTheirBoostOrCharge(t *testing.T) {
	var (
		actor    engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Surf, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Watercompaction
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Surf}, fixedRandom{value: 0})
	assert.Equal(t, 2, result.State.Players[1].Team[0].Stages.Defense)

	defender.Ability = abilities.ByID.Steamengine
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Surf}, fixedRandom{value: 0})
	assert.Equal(t, 6, result.State.Players[1].Team[0].Stages.Speed)

	actor = mechanicPokemon(species.ByID.Charmander, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Stamina
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.Equal(t, 1, result.State.Players[1].Team[0].Stages.Defense)

	actor = mechanicPokemon(species.ByID.Charmander, moves.ByID.Bite, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Justified
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bite}, fixedRandom{value: 0})
	assert.Equal(t, 1, result.State.Players[1].Team[0].Stages.Attack)

	actor = mechanicPokemon(species.ByID.Charmander, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Electromorphosis
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.True(t, result.State.Players[1].Team[0].Charged)
}

// TestWindPowerAndWindRiderShareWindMoveDetection checks charge and immunity effects.
func TestWindPowerAndWindRiderShareWindMoveDetection(t *testing.T) {
	var (
		actor    engine.Pokemon = mechanicPokemon(species.ByID.Pidgey, moves.ByID.Aeroblast, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 50})
	)

	defender.Ability = abilities.ByID.Windpower

	var result engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Aeroblast}, fixedRandom{value: 0})
	assert.True(t, result.State.Players[1].Team[0].Charged)

	defender.Ability = abilities.ByID.Windrider
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Aeroblast}, fixedRandom{value: 0})
	assert.Equal(t, 500, result.State.Players[1].Team[0].HP)
	assert.Equal(t, 1, result.State.Players[1].Team[0].Stages.Attack)
}
