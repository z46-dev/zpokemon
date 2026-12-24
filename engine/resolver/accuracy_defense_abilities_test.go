package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestWeatherEvasionAbilitiesAndItemsReduceAccuracy checks the shared defender accuracy modifiers.
func TestWeatherEvasionAbilitiesAndItemsReduceAccuracy(t *testing.T) {
	var testCases []struct {
		name    string
		ability *abilities.Ability
		item    *items.Item
		weather moves.Weather
	} = []struct {
		name    string
		ability *abilities.Ability
		item    *items.Item
		weather moves.Weather
	}{
		{name: "Sand Veil", ability: abilities.ByID.Sandveil, weather: moves.WeatherSandstorm},
		{name: "Snow Cloak", ability: abilities.ByID.Snowcloak, weather: moves.WeatherSnow},
		{name: "Bright Powder", item: items.ByID.Brightpowder},
		{name: "Lax Incense", item: items.ByID.Laxincense},
	}

	for _, testCase := range testCases {
		var (
			state  engine.StateSnapshot
			result engine.Resolution
			err    error
		)

		state.Sides = []engine.Side{{ID: "red"}, {ID: "blue"}}
		state.Players = []engine.Player{
			{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 100, Speed: 100})}},
			{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Tyranitar, moves.ByID.Tackle, 100, 100, engine.StatSpread{Defense: 100, Speed: 50})}},
		}
		state.Players[1].Team[0].Ability = testCase.ability
		state.Players[1].Team[0].Item = testCase.item
		state.Field.Weather = engine.WeatherState{Kind: testCase.weather}

		if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: 90}).Resolve(state, []engine.PlayerAction{{
			PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle},
		}}); !assert.NoError(t, err, testCase.name) {
			continue
		}

		assert.Equal(t, 100, result.State.Players[1].Team[0].HP, testCase.name)
	}
}
