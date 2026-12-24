package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestFlingUsesGeneratedPowerAndSecondaryMetadata checks generic item-backed Fling behavior.
func TestFlingUsesGeneratedPowerAndSecondaryMetadata(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Fling, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Item = items.ByID.Lightball
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Fling}, &sequenceRandom{values: []int{0, 0, 0}})
	assert.Nil(t, result.State.Players[0].Team[0].Item)
	assert.Equal(t, moves.StatusParalysis, result.State.Players[1].Team[0].Status)
	assert.Equal(t, items.ByID.Lightball, result.Events[0].Item)

	attacker.Item = items.ByID.Kingsrock
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Fling}, &sequenceRandom{values: []int{0, 0, 0}})
	for _, event := range result.Events {
		if event.Kind == engine.EventVolatileChanged && event.Volatile == moves.VolatileFlinch {
			return
		}
	}

	t.Fatal("expected King's Rock Fling to flinch the target")
}

// TestFlingChecksCrystalAndSpeciesMatchedMegaStoneRestrictions verifies dynamic Fling restrictions.
func TestFlingChecksCrystalAndSpeciesMatchedMegaStoneRestrictions(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Garchomp, moves.ByID.Fling, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Item = items.ByID.Garchompite
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Fling}, fixedRandom{})
	assert.Equal(t, items.ByID.Garchompite, result.State.Players[0].Team[0].Item)
	assert.Equal(t, engine.EventMoveFailed, result.Events[0].Kind)

	attacker.Species = species.ByID.Squirtle
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Fling}, fixedRandom{})
	assert.Nil(t, result.State.Players[0].Team[0].Item)

	attacker.Item = items.ByID.Wateriumz
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Fling}, fixedRandom{})
	assert.Equal(t, items.ByID.Wateriumz, result.State.Players[0].Team[0].Item)
}
