package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestSwitchInStatBoostAbilities checks Download and the two entry stat boosts.
func TestSwitchInStatBoostAbilities(t *testing.T) {
	var testCases []struct {
		ability *abilities.Ability
		stages  moves.StatStages
	} = []struct {
		ability *abilities.Ability
		stages  moves.StatStages
	}{
		{ability: abilities.ByID.Download, stages: moves.StatStages{Attack: 1}},
		{ability: abilities.ByID.Intrepidsword, stages: moves.StatStages{Attack: 1}},
		{ability: abilities.ByID.Dauntlessshield, stages: moves.StatStages{Defense: 1}},
	}

	for _, testCase := range testCases {
		var (
			state  engine.StateSnapshot
			result engine.Resolution
			err    error
		)

		state.Sides = []engine.Side{{ID: "red"}, {ID: "blue"}}
		state.Players = []engine.Player{
			{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{
				{Species: species.ByID.Bulbasaur, HP: 50, MaxHP: 50},
				{Species: species.ByID.Squirtle, Ability: testCase.ability, HP: 50, MaxHP: 50},
			}},
			{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Charmander, Stats: engine.StatSpread{Defense: 100, SpecialDefense: 200}, HP: 50, MaxHP: 50}}},
		}

		if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{{
			PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1},
		}}); !assert.NoError(t, err, testCase.ability.Name) {
			continue
		}

		assert.Equal(t, testCase.stages, result.State.Players[0].Team[1].Stages, testCase.ability.Name)
	}
}
