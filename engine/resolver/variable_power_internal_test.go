package resolver

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestVariableBasePowerUsesWeightThresholds checks both weight-based power families.
func TestVariableBasePowerUsesWeightThresholds(t *testing.T) {
	var cases = []struct {
		name           string
		mode           moves.BasePowerMode
		attackerWeight float64
		defenderWeight float64
		move           *moves.Move
		want           int
	}{
		{name: "grass knot below ten kilograms", mode: moves.BasePowerModeTargetWeight, defenderWeight: 9.99, move: moves.ByID.Grassknot, want: 20},
		{name: "grass knot at ten kilograms", mode: moves.BasePowerModeTargetWeight, defenderWeight: 10, move: moves.ByID.Grassknot, want: 40},
		{name: "low kick at twenty five kilograms", mode: moves.BasePowerModeTargetWeight, defenderWeight: 25, move: moves.ByID.Lowkick, want: 60},
		{name: "low kick at fifty kilograms", mode: moves.BasePowerModeTargetWeight, defenderWeight: 50, move: moves.ByID.Lowkick, want: 80},
		{name: "low kick at one hundred kilograms", mode: moves.BasePowerModeTargetWeight, defenderWeight: 100, move: moves.ByID.Lowkick, want: 100},
		{name: "low kick at two hundred kilograms", mode: moves.BasePowerModeTargetWeight, defenderWeight: 200, move: moves.ByID.Lowkick, want: 120},
		{name: "heavy slam under twice target weight", mode: moves.BasePowerModeWeightRatio, attackerWeight: 199, defenderWeight: 100, move: moves.ByID.Heavyslam, want: 40},
		{name: "heavy slam at twice target weight", mode: moves.BasePowerModeWeightRatio, attackerWeight: 200, defenderWeight: 100, move: moves.ByID.Heavyslam, want: 60},
		{name: "heat crash at three times target weight", mode: moves.BasePowerModeWeightRatio, attackerWeight: 300, defenderWeight: 100, move: moves.ByID.Heatcrash, want: 80},
		{name: "heat crash at four times target weight", mode: moves.BasePowerModeWeightRatio, attackerWeight: 400, defenderWeight: 100, move: moves.ByID.Heatcrash, want: 100},
		{name: "heat crash at five times target weight", mode: moves.BasePowerModeWeightRatio, attackerWeight: 500, defenderWeight: 100, move: moves.ByID.Heatcrash, want: 120},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var (
				attackerSpecies species.Species = *species.ByID.Onix
				defenderSpecies species.Species = *species.ByID.Onix
				attacker        engine.Pokemon  = engine.Pokemon{Species: &attackerSpecies}
				defender        engine.Pokemon  = engine.Pokemon{Species: &defenderSpecies}
				move            moves.Move      = *testCase.move
				power           int
				err             error
			)
			attackerSpecies.WeightKG = testCase.attackerWeight
			defenderSpecies.WeightKG = testCase.defenderWeight
			move.Effects.BasePowerMode = testCase.mode

			power, err = variableBasePower(&move, &attacker, &defender)
			if !assert.NoError(t, err) {
				return
			}
			assert.Equal(t, testCase.want, power)
		})
	}
}

// TestVariableBasePowerAppliesWeightAbilitiesAndItems checks effective combatant weight.
func TestVariableBasePowerAppliesWeightAbilitiesAndItems(t *testing.T) {
	var (
		attackerSpecies species.Species = *species.ByID.Onix
		defenderSpecies species.Species = *species.ByID.Onix
		attacker        engine.Pokemon  = engine.Pokemon{Species: &attackerSpecies, Ability: abilities.ByID.Heavymetal}
		defender        engine.Pokemon  = engine.Pokemon{Species: &defenderSpecies}
		power           int
		err             error
	)
	attackerSpecies.WeightKG = 100
	defenderSpecies.WeightKG = 100
	power, err = variableBasePower(moves.ByID.Heavyslam, &attacker, &defender)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 60, power)

	attacker.Ability = abilities.ByID.Lightmetal
	attacker.Item = items.ByID.Floatstone
	power, err = variableBasePower(moves.ByID.Heavyslam, &attacker, &defender)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, 40, power)
}
