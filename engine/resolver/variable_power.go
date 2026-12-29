package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// variableBasePower calculates move power from the weight relationship of its combatants.
func variableBasePower(move *moves.Move, attacker, defender *engine.Pokemon) (power int, err error) {
	var attackerWeight float64 = effectiveWeight(attacker)
	var defenderWeight float64 = effectiveWeight(defender)
	switch move.Effects.BasePowerMode {
	case moves.BasePowerModeTargetWeight:
		power = powerForTargetWeight(defenderWeight)
	case moves.BasePowerModeWeightRatio:
		if defenderWeight <= 0 {
			power = 120
		} else {
			power = powerForWeightRatio(attackerWeight / defenderWeight)
		}
	default:
		err = fmt.Errorf("move %q has unsupported variable base-power mode %q", move.Name, move.Effects.BasePowerMode)
	}
	return
}

// effectiveWeight applies Heavy Metal, Light Metal, and Float Stone weight modifiers.
func effectiveWeight(pokemon *engine.Pokemon) (weight float64) {
	if pokemon == nil || pokemon.Species == nil {
		return
	}

	weight = pokemon.Species.WeightKG
	if pokemon.Ability == abilities.ByID.Heavymetal && !abilitySuppressed(pokemon) {
		weight *= 2
	}
	if pokemon.Ability == abilities.ByID.Lightmetal && !abilitySuppressed(pokemon) {
		weight /= 2
	}
	if pokemon.Item == items.ByID.Floatstone && !itemSuppressed(pokemon) {
		weight /= 2
	}
	return
}

// powerForTargetWeight maps a target's weight to Grass Knot and Low Kick power.
func powerForTargetWeight(weight float64) (power int) {
	switch {
	case weight < 10:
		power = 20
	case weight < 25:
		power = 40
	case weight < 50:
		power = 60
	case weight < 100:
		power = 80
	case weight < 200:
		power = 100
	default:
		power = 120
	}
	return
}

// powerForWeightRatio maps the user's-to-target's weight ratio to Heavy Slam and Heat Crash power.
func powerForWeightRatio(ratio float64) (power int) {
	switch {
	case ratio < 2:
		power = 40
	case ratio < 3:
		power = 60
	case ratio < 4:
		power = 80
	case ratio < 5:
		power = 100
	default:
		power = 120
	}
	return
}
