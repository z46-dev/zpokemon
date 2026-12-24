package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestStarfBerryRaisesOneEligibleStatAndRipenDoublesIt checks random stat selection and berry scaling.
func TestStarfBerryRaisesOneEligibleStatAndRipenDoublesIt(t *testing.T) {
	var testCases []struct {
		ability *abilities.Ability
		stage   int
	} = []struct {
		ability *abilities.Ability
		stage   int
	}{
		{stage: 2},
		{ability: abilities.ByID.Ripen, stage: 4},
	}

	for _, testCase := range testCases {
		var (
			state  engine.StateSnapshot
			result engine.Resolution
			err    error
		)

		state.Sides = []engine.Side{{ID: "red"}}
		state.Players = []engine.Player{{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{
			Species: species.ByID.Bulbasaur, Ability: testCase.ability, Item: items.ByID.Starfberry, HP: 20, MaxHP: 100,
		}}}}

		if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: 0}).Resolve(state, nil); !assert.NoError(t, err) {
			continue
		}

		var stages int = result.State.Players[0].Team[0].Stages.Attack + result.State.Players[0].Team[0].Stages.Defense + result.State.Players[0].Team[0].Stages.SpecialAttack + result.State.Players[0].Team[0].Stages.SpecialDefense + result.State.Players[0].Team[0].Stages.Speed
		assert.Equal(t, testCase.stage, stages)
		assert.Nil(t, result.State.Players[0].Team[0].Item)
	}
}
