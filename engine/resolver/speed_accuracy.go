package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// effectiveSpeed applies stat stages and the paralysis speed reduction.
func effectiveSpeed(pokemon engine.Pokemon) (speed int) {
	speed = modifiedStat(pokemon.Stats.Speed, pokemon.Stages.Speed)
	if pokemon.Status == moves.StatusParalysis {
		speed /= 2
	}

	return
}

// effectiveSpeedInField applies field, status, and item speed multipliers.
func effectiveSpeedInField(pokemon engine.Pokemon, field engine.FieldState) (speed int) {
	speed = effectiveSpeed(pokemon)
	if pokemon.Ability == abilities.ByID.Quickfeet && pokemon.Status != "" && !abilitySuppressed(&pokemon) {
		speed = modifiedStat(pokemon.Stats.Speed, pokemon.Stages.Speed) * 3 / 2
	}

	if pokemon.Item == items.ByID.Choicescarf && !itemSuppressed(&pokemon) {
		speed = speed * 3 / 2
	}

	if abilitySuppressed(&pokemon) {
		return
	}

	switch pokemon.Ability {
	case abilities.ByID.Swiftswim:
		if field.Weather.Kind == moves.WeatherRain || field.Weather.Kind == moves.WeatherHeavyRain {
			speed *= 2
		}
	case abilities.ByID.Chlorophyll:
		if field.Weather.Kind == moves.WeatherSun || field.Weather.Kind == moves.WeatherHarshSun {
			speed *= 2
		}
	case abilities.ByID.Sandrush:
		if field.Weather.Kind == moves.WeatherSandstorm {
			speed *= 2
		}
	case abilities.ByID.Slushrush:
		if field.Weather.Kind == moves.WeatherSnow || field.Weather.Kind == moves.WeatherHail {
			speed *= 2
		}
	case abilities.ByID.Surgesurfer:
		if field.Terrain.Kind == moves.TerrainElectric && isGrounded(&pokemon) {
			speed *= 2
		}
	case abilities.ByID.Unburden:
		if pokemon.UnburdenActive {
			speed *= 2
		}
	case abilities.ByID.Slowstart:
		if pokemon.SlowStartTurns > 0 {
			speed /= 2
		}
	}

	return
}

// modifiedAccuracy applies stat stages and accuracy-related abilities and items.
func modifiedAccuracy(accuracy int, attacker, defender engine.Pokemon, ignoreEvasion bool) (modified int) {
	var evasion int = defender.Stages.Evasion
	if ignoreEvasion {
		evasion = 0
	}

	if attacker.Ability == abilities.ByID.Illuminate && !abilitySuppressed(&attacker) {
		evasion = 0
	}

	var stage int = attacker.Stages.Accuracy - evasion
	stage = clampStage(stage)
	if stage >= 0 {
		modified = accuracy * (3 + stage) / 3
	} else {
		modified = accuracy * 3 / (3 - stage)
	}

	modified = max(1, min(100, modified))
	if attacker.Ability == abilities.ByID.Compoundeyes && !abilitySuppressed(&attacker) {
		modified = min(100, modified*13/10)
	}

	if attacker.Ability == abilities.ByID.Hustle && !abilitySuppressed(&attacker) {
		modified = max(1, modified*4/5)
	}

	if attacker.Item == items.ByID.Widelens && !itemSuppressed(&attacker) {
		modified = min(100, modified*11/10)
	}

	if (defender.Item == items.ByID.Brightpowder || defender.Item == items.ByID.Laxincense) && !itemSuppressed(&defender) {
		modified = max(1, modified*9/10)
	}

	return
}
