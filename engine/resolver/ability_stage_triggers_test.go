package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestSimpleAndContraryTransformAllStatChanges checks the shared stat-stage transformation hook.
func TestSimpleAndContraryTransformAllStatChanges(t *testing.T) {
	var (
		actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Speed: 100})
		foe   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Speed: 50})
	)

	actor.Ability = abilities.ByID.Simple

	var result engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Swordsdance}, fixedRandom{value: 0})
	assert.Equal(t, 4, result.State.Players[0].Team[0].Stages.Attack)
	actor.Ability = abilities.ByID.Contrary
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Swordsdance}, fixedRandom{value: 0})
	assert.Equal(t, -2, result.State.Players[0].Team[0].Stages.Attack)
}

// TestDamageTriggeredStageAbilitiesChecksThresholdAndPhysicalHitTriggers covers five response abilities.
func TestDamageTriggeredStageAbilitiesChecksThresholdAndPhysicalHitTriggers(t *testing.T) {
	var (
		actor    engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 110, 200, engine.StatSpread{Defense: 100, Speed: 50})
	)

	defender.Ability = abilities.ByID.Angershell

	var result engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.LessOrEqual(t, result.State.Players[1].Team[0].HP*2, result.State.Players[1].Team[0].MaxHP)
	assert.Equal(t, 1, result.State.Players[1].Team[0].Stages.Attack)
	assert.Equal(t, -1, result.State.Players[1].Team[0].Stages.Defense)

	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 110, 200, engine.StatSpread{Defense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Berserk
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.Equal(t, 1, result.State.Players[1].Team[0].Stages.SpecialAttack)

	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Weakarmor
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.Equal(t, -1, result.State.Players[1].Team[0].Stages.Defense)
	assert.Equal(t, 2, result.State.Players[1].Team[0].Stages.Speed)

	actor = mechanicPokemon(species.ByID.Gastly, moves.ByID.Shadowball, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Rattled
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Shadowball}, fixedRandom{value: 0})
	assert.Equal(t, 1, result.State.Players[1].Team[0].Stages.Speed)

	actor = mechanicPokemon(species.ByID.Charmander, moves.ByID.Fakeout, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Steadfast
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Fakeout}, fixedRandom{value: 0})
	assert.Equal(t, 1, result.State.Players[1].Team[0].Stages.Speed)
}
