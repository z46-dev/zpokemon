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

// TestHarvestRestoresConsumedBerriesByChance verifies the shared berry-consumption path.
func TestHarvestRestoresConsumedBerriesByChance(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 200, 500, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Harvest
	defender.Item = items.ByID.Sitrusberry
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.Equal(t, items.ByID.Sitrusberry, result.State.Players[1].Team[0].Item)
	assert.Contains(t, result.Events, engine.Event{Kind: engine.EventItemRestored, Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Target: &engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Item: items.ByID.Sitrusberry})
	defender.Item = items.ByID.Sitrusberry
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 99})
	assert.Nil(t, result.State.Players[1].Team[0].Item)
}
