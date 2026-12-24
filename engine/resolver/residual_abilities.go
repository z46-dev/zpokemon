package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// applyHarvest restores a previously consumed berry based on weather and resolver randomness.
func (resolver *Resolver) applyHarvest(state *engine.StateSnapshot, pokemon *engine.Pokemon, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	if pokemon.Ability != abilities.ByID.Harvest || abilitySuppressed(pokemon) || pokemon.Item != nil || pokemon.LastEatenBerry == nil {
		return
	}

	if effectiveWeather(state) != moves.WeatherSun && effectiveWeather(state) != moves.WeatherHarshSun {
		var roll int
		if roll, err = resolver.randomIntn(100); err != nil {
			return
		}

		if roll >= 50 {
			return
		}
	}

	pokemon.Item = pokemon.LastEatenBerry
	pokemon.LastEatenBerry = nil
	*events = append(*events, engine.Event{Kind: engine.EventItemRestored, Actor: target, Target: &target, Item: pokemon.Item})
	return
}

// applyResidualAbility resolves abilities that heal or cure status at turn end.
func applyResidualAbility(context *effectContext) {
	var healed int
	switch context.pokemon.Ability {
	case abilities.ByID.Raindish:
		if effectiveWeather(context.state) == moves.WeatherRain {
			healed = healPokemon(context.pokemon, moves.EffectRatio{Numerator: 1, Denominator: 16})
		}
	case abilities.ByID.Icebody:
		if effectiveWeather(context.state) == moves.WeatherHail || effectiveWeather(context.state) == moves.WeatherSnow {
			healed = healPokemon(context.pokemon, moves.EffectRatio{Numerator: 1, Denominator: 16})
		}
	case abilities.ByID.Poisonheal:
		if context.pokemon.Status == moves.StatusPoison || context.pokemon.Status == moves.StatusToxic {
			healed = healPokemon(context.pokemon, moves.EffectRatio{Numerator: 1, Denominator: 8})
		}
	case abilities.ByID.Dryskin:
		if effectiveWeather(context.state) == moves.WeatherRain {
			healed = healPokemon(context.pokemon, moves.EffectRatio{Numerator: 1, Denominator: 8})
		} else if effectiveWeather(context.state) == moves.WeatherSun || effectiveWeather(context.state) == moves.WeatherHarshSun {
			applyWeatherResidualHit(context.pokemon, context.target, max(1, context.pokemon.MaxHP/8), effectiveWeather(context.state), context.events)
		}
	case abilities.ByID.Solarpower:
		if effectiveWeather(context.state) == moves.WeatherSun || effectiveWeather(context.state) == moves.WeatherHarshSun {
			applyWeatherResidualHit(context.pokemon, context.target, max(1, context.pokemon.MaxHP/8), effectiveWeather(context.state), context.events)
		}
	}

	if healed > 0 {
		*context.events = append(*context.events, engine.Event{Kind: engine.EventHealed, Actor: context.target, Target: &context.target})
	}
}

// applySpeedBoost raises Speed by one stage after each completed turn.
func applySpeedBoost(context *effectContext) {
	if applied := applyStatStages(context.pokemon, moves.StatStages{Speed: 1}); applied.Speed != 0 {
		*context.events = append(*context.events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: context.target, Target: &context.target, Stages: applied})
	}
}

// applyPowderImmunity rejects powder moves against Overcoat holders.
func applyPowderImmunity(context *effectContext) {
	context.immune = context.move != nil && context.move.Flags.Has(moves.FlagPowder)
}
