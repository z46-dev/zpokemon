package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestVolatileDefenseAbilitiesBlockTheirMatchingEffects checks flinch, mental status, and secondary immunity.
func TestVolatileDefenseAbilitiesBlockTheirMatchingEffects(t *testing.T) {
	var (
		actor    engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Fakeout, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	)

	defender.Ability = abilities.ByID.Innerfocus

	var result engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Fakeout}, fixedRandom{value: 0})
	assert.False(t, result.State.Players[1].Team[0].Flinched)

	actor = mechanicPokemon(species.ByID.Charmander, moves.ByID.Taunt, 500, 500, engine.StatSpread{Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Speed: 50})
	defender.Ability = abilities.ByID.Oblivious
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Taunt}, fixedRandom{value: 0})
	assert.Zero(t, result.State.Players[1].Team[0].Volatile.TauntTurns)

	actor = mechanicPokemon(species.ByID.Charmander, moves.ByID.Firefang, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
	defender = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Shielddust
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Firefang}, fixedRandom{value: 0})
	assert.Empty(t, result.State.Players[1].Team[0].Status)
	assert.False(t, result.State.Players[1].Team[0].Flinched)
}

// TestPriorityBlockingAbilitiesProtectTheirSide covers Dazzling, Queenly Majesty, and Armor Tail.
func TestPriorityBlockingAbilitiesProtectTheirSide(t *testing.T) {
	var priorityAbilities []*abilities.Ability = []*abilities.Ability{abilities.ByID.Dazzling, abilities.ByID.Queenlymajesty, abilities.ByID.Armortail}
	for _, ability := range priorityAbilities {
		t.Run(ability.Name, func(t *testing.T) {
			var (
				actor    engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Quickattack, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
				defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
			)

			defender.Ability = ability

			var result engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Quickattack}, fixedRandom{value: 0})
			assert.Equal(t, 500, result.State.Players[1].Team[0].HP)
			assert.Equal(t, engine.EventMoveBlocked, result.Events[0].Kind)
		})
	}
}
