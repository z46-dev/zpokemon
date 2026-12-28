package neural

import (
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// averageHealth reports the mean normalized HP of the visible targets.
func averageHealth(targets []engine.PokemonView) (average float64) {
	for _, target := range targets {
		average += healthReadingRatio(target.Health)
	}

	if len(targets) > 0 {
		average /= float64(len(targets))
	}

	return
}

// averageBaseStats reports the mean public base-stat profile for visible targets.
func averageBaseStats(targets []engine.PokemonView) (average engine.StatSpread) {
	var count int
	for _, target := range targets {
		if target.Species == nil {
			continue
		}

		average.HP += target.Species.BaseStats.HP
		average.Attack += target.Species.BaseStats.Attack
		average.Defense += target.Species.BaseStats.Defense
		average.SpecialAttack += target.Species.BaseStats.SpecialAttack
		average.SpecialDefense += target.Species.BaseStats.SpecialDefense
		average.Speed += target.Species.BaseStats.Speed
		count++
	}

	if count > 0 {
		average.HP /= count
		average.Attack /= count
		average.Defense /= count
		average.SpecialAttack /= count
		average.SpecialDefense /= count
		average.Speed /= count
	}

	return
}

// healthRatio normalizes raw own HP without integer division.
func healthRatio(current, maximum int) (ratio float64) {
	if maximum > 0 {
		ratio = float64(current) / float64(maximum)
	}

	return
}

// healthReadingRatio normalizes a player-facing HP reading of either unit.
func healthReadingRatio(health engine.HealthReading) (ratio float64) {
	if health.Maximum > 0 {
		ratio = health.Value / health.Maximum
	}

	return
}

// normalizeStat scales a stat into the public base-stat range.
func normalizeStat(value int) (normalized float64) {
	normalized = float64(value) / 255
	return
}

// containsType checks typed elemental values without converting through names.
func containsType(elements []types.Type, wanted types.Type) (found bool) {
	for _, element := range elements {
		if element == wanted {
			found = true
			return
		}
	}

	return
}

// boolValue converts a condition into a numeric model feature.
func boolValue(value bool) (number float64) {
	if value {
		number = 1
	}

	return
}
