package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// TestKnockOffRemovesHeldItemsAndGetsItsPowerBoost verifies the shared item-removal behavior.
func TestKnockOffRemovesHeldItemsAndGetsItsPowerBoost(t *testing.T) {
	var (
		attacker   engine.Pokemon = mechanicPokemon(species.ByID.Meowscarada, moves.ByID.Knockoff, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
		defender   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		result     engine.Resolution
		baseline   engine.Resolution
		stone      engine.Resolution
		damage     int
		baseDamage int
	)

	defender.Item = items.ByID.Leftovers
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Knockoff}, fixedRandom{})
	defender.Item = nil
	baseline = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Knockoff}, fixedRandom{})
	assert.Nil(t, result.State.Players[1].Team[0].Item)
	assert.Contains(t, result.Events, engine.Event{Kind: engine.EventItemRemoved, Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Target: &engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Move: moves.ByID.Knockoff, Item: items.ByID.Leftovers})

	for _, event := range result.Events {
		if event.Kind == engine.EventMoveUsed {
			damage = event.Amount
		}
	}

	for _, event := range baseline.Events {
		if event.Kind == engine.EventMoveUsed {
			baseDamage = event.Amount
		}
	}

	assert.Greater(t, damage, baseDamage)
	defender.Species = species.ByID.Garchomp
	defender.Item = items.ByID.Garchompite
	stone = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Knockoff}, fixedRandom{})
	assert.Equal(t, baseDamage, moveDamage(stone))
}

// TestKnockOffRestoresArceusFormAfterRemovingItsPlate checks Multitype tracks its held Plate.
func TestKnockOffRestoresArceusFormAfterRemovingItsPlate(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Meowscarada, moves.ByID.Knockoff, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Arceuswater, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	)

	defender.Ability = abilities.ByID.Multitype
	defender.Item = items.ByID.Splashplate
	defender.Types = []types.Type{types.Water}

	var (
		result engine.Resolution = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Knockoff}, fixedRandom{})
		arceus engine.Pokemon    = result.State.Players[1].Team[0]
	)

	assert.Nil(t, arceus.Item)
	assert.Equal(t, species.ByID.Arceus, arceus.Species)
	assert.Equal(t, []types.Type{types.Normal}, arceus.Types)
}

// moveDamage returns the direct damage amount reported for the resolved move.
func moveDamage(result engine.Resolution) (damage int) {
	for _, event := range result.Events {
		if event.Kind == engine.EventMoveUsed {
			damage = event.Amount
			return
		}
	}

	return
}

// TestKnockOffRespectsStickyHoldAndUnremovableItems verifies item-removal protections.
func TestKnockOffRespectsStickyHoldAndUnremovableItems(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Meowscarada, moves.ByID.Knockoff, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution
	)

	assert.False(t, items.ByID.Garchompite.CannotBeRemoved)
	assert.True(t, items.ByID.Wateriumz.CannotBeRemoved)
	defender.Ability = abilities.ByID.Stickyhold
	defender.Item = items.ByID.Leftovers
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Knockoff}, fixedRandom{})
	assert.Equal(t, items.ByID.Leftovers, result.State.Players[1].Team[0].Item)
	assert.NotContains(t, result.Events, engine.Event{Kind: engine.EventItemRemoved})
	defender.Ability = nil
	defender.Species = species.ByID.Garchomp
	defender.Item = items.ByID.Garchompite
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Knockoff}, fixedRandom{})
	assert.Equal(t, items.ByID.Garchompite, result.State.Players[1].Team[0].Item)
	defender.Species = species.ByID.Squirtle
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Knockoff}, fixedRandom{})
	assert.Nil(t, result.State.Players[1].Team[0].Item)
	defender.Item = items.ByID.Wateriumz
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Knockoff}, fixedRandom{})
	assert.Equal(t, items.ByID.Wateriumz, result.State.Players[1].Team[0].Item)
}

// TestKnockOffDoesNotRemoveItemsFromPokemonThatFaint verifies after-hit removal timing.
func TestKnockOffDoesNotRemoveItemsFromPokemonThatFaint(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Meowscarada, moves.ByID.Knockoff, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1, 500, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Item = items.ByID.Leftovers
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Knockoff}, fixedRandom{})
	assert.Equal(t, items.ByID.Leftovers, result.State.Players[1].Team[0].Item)
}
