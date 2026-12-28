package neural

import (
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// appendActionKind encodes move and switch choices as a two-value one-hot feature.
func appendActionKind(features []float64, kind engine.ActionKind) (updated []float64) {
	updated = append(features, boolValue(kind == engine.ActionUseMove), boolValue(kind == engine.ActionSwitch))
	return
}

// appendStats normalizes public or own combat stats to the base-stat range.
func appendStats(features []float64, stats engine.StatSpread) (updated []float64) {
	updated = append(features,
		normalizeStat(stats.HP), normalizeStat(stats.Attack), normalizeStat(stats.Defense),
		normalizeStat(stats.SpecialAttack), normalizeStat(stats.SpecialDefense), normalizeStat(stats.Speed),
	)

	return
}

// appendStages scales each visible combat stage into its legal range.
func appendStages(features []float64, stages moves.StatStages) (updated []float64) {
	updated = append(features, float64(stages.Attack)/6, float64(stages.Defense)/6, float64(stages.SpecialAttack)/6, float64(stages.SpecialDefense)/6, float64(stages.Speed)/6, float64(stages.Accuracy)/6, float64(stages.Evasion)/6)
	return
}

// appendTypeSet encodes a set of elemental types in dex type order.
func appendTypeSet(features []float64, elements []types.Type) (updated []float64) {
	updated = append(updated, features...)
	for _, element := range types.All() {
		updated = append(updated, boolValue(containsType(elements, element)))
	}

	return
}

// appendTargetTypeSet encodes the union of visible target types.
func appendTargetTypeSet(features []float64, targets []engine.PokemonView) (updated []float64) {
	var elements []types.Type
	for _, target := range targets {
		if target.Species != nil {
			elements = append(elements, target.Species.Types...)
		}
	}

	updated = appendTypeSet(features, elements)
	return
}

// appendWeather encodes the current weather as a one-hot feature.
func appendWeather(features []float64, weather moves.Weather) (updated []float64) {
	var all []moves.Weather = []moves.Weather{
		moves.WeatherNone, moves.WeatherRain, moves.WeatherSun, moves.WeatherSandstorm,
		moves.WeatherHail, moves.WeatherSnow, moves.WeatherHarshSun, moves.WeatherHeavyRain,
		moves.WeatherStrongWinds,
	}

	updated = appendCategory(features, all, weather)
	return
}

// appendTerrain encodes the current terrain as a one-hot feature.
func appendTerrain(features []float64, terrain moves.Terrain) (updated []float64) {
	var all []moves.Terrain = []moves.Terrain{
		moves.TerrainNone, moves.TerrainElectric, moves.TerrainGrassy, moves.TerrainMisty, moves.TerrainPsychic,
	}

	updated = appendCategory(features, all, terrain)
	return
}

// appendMoveType encodes the selected move type or zeros for a switch choice.
func appendMoveType(features []float64, move *moves.Move) (updated []float64) {
	var selected []types.Type
	if move != nil {
		selected = []types.Type{move.Type}
	}

	updated = appendTypeSet(features, selected)
	return
}

// appendMoveCategory encodes physical, special, or status move category.
func appendMoveCategory(features []float64, move *moves.Move) (updated []float64) {
	var category moves.Category
	if move != nil {
		category = move.Category
	}

	updated = appendCategory(features, []moves.Category{moves.CategoryPhysical, moves.CategorySpecial, moves.CategoryStatus}, category)
	return
}

// appendMoveValues encodes numeric move features and baseline type effectiveness.
func appendMoveValues(features []float64, request engine.ActionRequest, actorTypes []types.Type, actorMoves []*moves.Move, targets []engine.PokemonView, action engine.Action) (updated []float64) {
	if action.Move == nil {
		updated = append(features, 0, 0, 0, 0, bestMovesetEffectiveness(actorMoves, targets), 0)
		return
	}

	var (
		move     *moves.Move = action.Move
		accuracy float64     = float64(move.Accuracy) / 100
		ppRatio  float64
	)

	if move.AlwaysHits {
		accuracy = 1
	}

	for _, option := range request.Options {
		if option.Move == move && option.PP.Maximum > 0 {
			ppRatio = float64(option.PP.Current) / float64(option.PP.Maximum)
			break
		}
	}

	var sameType float64
	if containsType(actorTypes, move.Type) {
		sameType = 1
	}

	updated = append(features, float64(move.BasePower)/200, accuracy, float64(move.Priority)/7, ppRatio, moveEffectiveness(move, targets), sameType)
	return
}

// appendMovesetTypes encodes the acting combatant's available move-type coverage.
func appendMovesetTypes(features []float64, available []*moves.Move) (updated []float64) {
	updated = append(updated, features...)

	var counts []float64 = make([]float64, len(types.All()))
	for _, move := range available {
		if move == nil {
			continue
		}

		for index, element := range types.All() {
			if move.Type == element {
				counts[index]++
				break
			}
		}
	}

	var denominator float64 = max(1, float64(len(available)))
	for _, count := range counts {
		updated = append(updated, count/denominator)
	}

	return
}

// appendMovesetCategories encodes the acting combatant's physical/special/status move mix.
func appendMovesetCategories(features []float64, available []*moves.Move) (updated []float64) {
	var counts [3]float64
	for _, move := range available {
		if move == nil {
			continue
		}
		switch move.Category {
		case moves.CategoryPhysical:
			counts[0]++
		case moves.CategorySpecial:
			counts[1]++
		case moves.CategoryStatus:
			counts[2]++
		}
	}

	var denominator float64 = max(1, float64(len(available)))
	updated = append(features, counts[0]/denominator, counts[1]/denominator, counts[2]/denominator)
	return
}

// appendCategory encodes one value against an explicitly ordered set.
func appendCategory[T comparable](features []float64, all []T, selected T) (updated []float64) {
	updated = append(updated, features...)
	for _, value := range all {
		updated = append(updated, boolValue(value == selected))
	}

	return
}

// moveEffectiveness averages type-chart multipliers against visible targets.
func moveEffectiveness(move *moves.Move, targets []engine.PokemonView) (average float64) {
	if move == nil || len(targets) == 0 {
		return
	}

	var count int
	for _, target := range targets {
		if target.Species == nil {
			continue
		}

		var multiplier float64
		if value, err := types.EffectivenessIgnoringImmunity(move.Type, move.IgnoresImmunityOf(move.Type), target.Species.Types...); err == nil {
			multiplier = value
		}

		average += multiplier
		count++
	}

	if count > 0 {
		average /= float64(count)
	}

	return
}

// bestMovesetEffectiveness evaluates switch-in coverage without exposing species identity.

func bestMovesetEffectiveness(available []*moves.Move, targets []engine.PokemonView) (best float64) {
	for _, move := range available {
		if multiplier := moveEffectiveness(move, targets); multiplier > best {
			best = multiplier
		}
	}

	return
}
