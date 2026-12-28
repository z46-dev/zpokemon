package neural

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
)

// BattleFeatureNames returns the ordered names for the default numeric input schema.
func BattleFeatureNames() (names []string) {
	names = append(names, "action.move", "action.switch", "action.mega", "action.zmove")
	names = append(names, "actor.hp_ratio", "targets.mean_hp_ratio")
	names = appendStatNames(names, "actor.stat_or_base")
	names = appendStatNames(names, "targets.mean_base")
	names = append(names, "actor.stage.attack", "actor.stage.defense", "actor.stage.special_attack", "actor.stage.special_defense", "actor.stage.speed", "actor.stage.accuracy", "actor.stage.evasion")
	names = appendTypeNames(names, "actor.type")
	names = appendTypeNames(names, "targets.type")
	names = appendCategoryNames(names, "weather", []moves.Weather{
		moves.WeatherNone, moves.WeatherRain, moves.WeatherSun, moves.WeatherSandstorm,
		moves.WeatherHail, moves.WeatherSnow, moves.WeatherHarshSun, moves.WeatherHeavyRain,
		moves.WeatherStrongWinds,
	})
	names = appendCategoryNames(names, "terrain", []moves.Terrain{
		moves.TerrainNone, moves.TerrainElectric, moves.TerrainGrassy, moves.TerrainMisty, moves.TerrainPsychic,
	})
	names = appendTypeNames(names, "move.type")
	names = appendCategoryNames(names, "move.category", []moves.Category{
		moves.CategoryPhysical, moves.CategorySpecial, moves.CategoryStatus,
	})
	names = append(names, "move.base_power", "move.accuracy", "move.priority", "move.pp_ratio", "move.mean_effectiveness", "move.stab")
	names = appendTypeNames(names, "moveset.type_share")
	names = appendCategoryNames(names, "moveset.category_share", []moves.Category{
		moves.CategoryPhysical, moves.CategorySpecial, moves.CategoryStatus,
	})

	return
}

// appendStatNames adds the same ordered stat profile used by the battle encoder.
func appendStatNames(names []string, prefix string) (updated []string) {
	updated = append(names,
		fmt.Sprintf("%s.hp", prefix), fmt.Sprintf("%s.attack", prefix), fmt.Sprintf("%s.defense", prefix),
		fmt.Sprintf("%s.special_attack", prefix), fmt.Sprintf("%s.special_defense", prefix), fmt.Sprintf("%s.speed", prefix),
	)

	return
}

// appendTypeNames adds one named feature for every dex type in canonical order.
func appendTypeNames(names []string, prefix string) (updated []string) {
	updated = appendCategoryNames(names, prefix, types.All())
	return
}

// appendCategoryNames adds one named feature for each explicitly ordered category.
func appendCategoryNames[T ~string](names []string, prefix string, categories []T) (updated []string) {
	updated = append(updated, names...)
	for _, category := range categories {
		var label string = string(category)
		if label == "" {
			label = "none"
		}

		updated = append(updated, fmt.Sprintf("%s.%s", prefix, label))
	}

	return
}
