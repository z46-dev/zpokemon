package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

const (
	fieldPriorityStandard int   = 0
	fieldPriorityPrimal   int   = 100
	fieldDurationStandard uint8 = 5
	fieldDurationExtended uint8 = 8
)

// Initialize applies field-setting abilities of starting active combatants once.
func (resolver *Resolver) Initialize(state engine.StateSnapshot) (initialized engine.StateSnapshot, err error) {
	if resolver == nil {
		err = fmt.Errorf("resolver is nil")
		return
	}

	initialized = state
	if initialized.Field.Initialized {
		return
	}

	var events []engine.Event
	for playerIndex := range initialized.Players {
		var player *engine.Player = &initialized.Players[playerIndex]
		for _, teamIndex := range player.ActiveIndices {
			var (
				pokemon *engine.Pokemon      = &player.Team[teamIndex]
				source  engine.PokemonTarget = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
			)

			if pokemon.Ability == abilities.ByID.Slowstart && !abilitySuppressed(pokemon) {
				pokemon.SlowStartTurns = 5
			}

			applyWeatherAbility(&initialized, pokemon, source, &events)
			applyTerrainAbility(&initialized, pokemon, source, &events)
		}
	}

	initialized.Field.Initialized = true
	return
}

// applyFieldMove sets weather or terrain once for a field-targeting move.
func applyFieldMove(state *engine.StateSnapshot, actor *engine.Pokemon, action engine.PlayerAction, events *[]engine.Event) (changed bool) {
	if action.Action.Move.Effects.Weather != moves.WeatherNone {
		changed = setWeather(state, action.Action.Move.Effects.Weather, weatherDuration(actor, action.Action.Move.Effects.Weather), fieldPriorityStandard, action.Actor, nil, events) || changed
	}

	if action.Action.Move.Effects.Terrain != moves.TerrainNone {
		changed = setTerrain(state, action.Action.Move.Effects.Terrain, terrainDuration(actor), fieldPriorityStandard, action.Actor, nil, events) || changed
	}

	return
}

// setWeather applies a weather setter unless an equal condition or stronger priority blocks it.
func setWeather(state *engine.StateSnapshot, weather moves.Weather, turns uint8, priority int, source engine.PokemonTarget, sourceAbility *abilities.Ability, events *[]engine.Event) (changed bool) {
	if weather == moves.WeatherNone || (state.Field.Weather.Kind == weather && state.Field.Weather.Priority >= priority) || state.Field.Weather.Priority > priority {
		return
	}

	state.Field.Weather = engine.WeatherState{Kind: weather, Turns: turns, Priority: priority, Source: source, SourceAbility: sourceAbility}
	*events = append(*events, engine.Event{Kind: engine.EventFieldChanged, Actor: source, Weather: weather, WeatherChanged: true})
	changed = true
	return
}

// setTerrain applies a terrain setter unless an equal condition or stronger priority blocks it.
func setTerrain(state *engine.StateSnapshot, terrain moves.Terrain, turns uint8, priority int, source engine.PokemonTarget, sourceAbility *abilities.Ability, events *[]engine.Event) (changed bool) {
	if terrain == moves.TerrainNone || (state.Field.Terrain.Kind == terrain && state.Field.Terrain.Priority >= priority) || state.Field.Terrain.Priority > priority {
		return
	}

	state.Field.Terrain = engine.TerrainState{Kind: terrain, Turns: turns, Priority: priority, Source: source, SourceAbility: sourceAbility}
	*events = append(*events, engine.Event{Kind: engine.EventFieldChanged, Actor: source, Terrain: terrain, TerrainChanged: true})
	changed = true
	return
}

// applyWeatherAbility maps weather-setting abilities onto the shared field state.
func applyWeatherAbility(state *engine.StateSnapshot, pokemon *engine.Pokemon, source engine.PokemonTarget, events *[]engine.Event) {
	var (
		weather  moves.Weather
		priority int = fieldPriorityStandard
		turns    uint8
	)

	switch pokemon.Ability {
	case abilities.ByID.Drizzle:
		weather, turns = moves.WeatherRain, weatherDuration(pokemon, moves.WeatherRain)
	case abilities.ByID.Drought:
		weather, turns = moves.WeatherSun, weatherDuration(pokemon, moves.WeatherSun)
	case abilities.ByID.Sandstream:
		weather, turns = moves.WeatherSandstorm, weatherDuration(pokemon, moves.WeatherSandstorm)
	case abilities.ByID.Snowwarning:
		weather, turns = moves.WeatherSnow, weatherDuration(pokemon, moves.WeatherSnow)
	case abilities.ByID.Desolateland:
		weather, priority = moves.WeatherHarshSun, fieldPriorityPrimal
	case abilities.ByID.Primordialsea:
		weather, priority = moves.WeatherHeavyRain, fieldPriorityPrimal
	case abilities.ByID.Deltastream:
		weather, priority = moves.WeatherStrongWinds, fieldPriorityPrimal
	}

	if weather != moves.WeatherNone {
		setWeather(state, weather, turns, priority, source, pokemon.Ability, events)
	}
}

// applyTerrainAbility maps terrain-setting abilities onto the shared field state.
func applyTerrainAbility(state *engine.StateSnapshot, pokemon *engine.Pokemon, source engine.PokemonTarget, events *[]engine.Event) {
	var terrain moves.Terrain
	switch pokemon.Ability {
	case abilities.ByID.Electricsurge:
		terrain = moves.TerrainElectric
	case abilities.ByID.Grassysurge:
		terrain = moves.TerrainGrassy
	case abilities.ByID.Mistysurge:
		terrain = moves.TerrainMisty
	case abilities.ByID.Psychicsurge:
		terrain = moves.TerrainPsychic
	}

	if terrain != moves.TerrainNone {
		setTerrain(state, terrain, terrainDuration(pokemon), fieldPriorityStandard, source, pokemon.Ability, events)
	}
}

// weatherDuration extends weather from a held matching rock.
func weatherDuration(pokemon *engine.Pokemon, weather moves.Weather) (turns uint8) {
	turns = fieldDurationStandard

	var extends bool
	if pokemon != nil && !itemSuppressed(pokemon) {
		switch weather {
		case moves.WeatherRain:
			extends = pokemon.Item == items.ByID.Damprock
		case moves.WeatherSun:
			extends = pokemon.Item == items.ByID.Heatrock
		case moves.WeatherSandstorm:
			extends = pokemon.Item == items.ByID.Smoothrock
		case moves.WeatherSnow, moves.WeatherHail:
			extends = pokemon.Item == items.ByID.Icyrock
		}
	}
	if extends {
		turns = fieldDurationExtended
	}

	return
}

// terrainDuration extends terrain while its holder has Terrain Extender.
func terrainDuration(pokemon *engine.Pokemon) (turns uint8) {
	turns = fieldDurationStandard
	if pokemon != nil && !itemSuppressed(pokemon) && pokemon.Item == items.ByID.Terrainextender {
		turns = fieldDurationExtended
	}

	return
}

// clearPermanentFieldOnSwitch removes permanent weather or terrain set by the leaving ability.
func clearPermanentFieldOnSwitch(state *engine.StateSnapshot, source engine.PokemonTarget, events *[]engine.Event) {
	if state.Field.Weather.Source == source && state.Field.Weather.SourceAbility != nil && state.Field.Weather.Turns == 0 {
		state.Field.Weather = engine.WeatherState{}
		*events = append(*events, engine.Event{Kind: engine.EventFieldChanged, Actor: source, WeatherChanged: true})
	}

	if state.Field.Terrain.Source == source && state.Field.Terrain.SourceAbility != nil && state.Field.Terrain.Turns == 0 {
		state.Field.Terrain = engine.TerrainState{}
		*events = append(*events, engine.Event{Kind: engine.EventFieldChanged, Actor: source, TerrainChanged: true})
	}
}

// advanceFieldTimers decrements finite field durations and emits expiration events.
func advanceFieldTimers(state *engine.StateSnapshot, events *[]engine.Event) {
	if state.Field.Weather.Turns > 0 {
		state.Field.Weather.Turns--
		if state.Field.Weather.Turns == 0 {
			state.Field.Weather = engine.WeatherState{}
			*events = append(*events, engine.Event{Kind: engine.EventFieldChanged, Weather: moves.WeatherNone, WeatherChanged: true})
		}
	}

	if state.Field.Terrain.Turns > 0 {
		state.Field.Terrain.Turns--
		if state.Field.Terrain.Turns == 0 {
			state.Field.Terrain = engine.TerrainState{}
			*events = append(*events, engine.Event{Kind: engine.EventFieldChanged, Terrain: moves.TerrainNone, TerrainChanged: true})
		}
	}
}

// isGrounded reports whether a combatant receives terrain effects.
func isGrounded(pokemon *engine.Pokemon) (grounded bool) {
	if pokemon == nil {
		return
	}

	grounded = pokemon.Grounded || (!speciesHasType(pokemon, types.Flying) && pokemon.MagnetRiseTurns == 0 && pokemon.TelekinesisTurns == 0 && (pokemon.Ability != abilities.ByID.Levitate || abilitySuppressed(pokemon)))
	return
}
