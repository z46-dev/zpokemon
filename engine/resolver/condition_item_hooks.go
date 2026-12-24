package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// applyStatusImmunity blocks the major status matched by a defensive ability.
func applyStatusImmunity(context *effectContext) {
	switch context.pokemon.Ability {
	case abilities.ByID.Limber:
		context.immune = context.status == moves.StatusParalysis
	case abilities.ByID.Insomnia, abilities.ByID.Vitalspirit:
		context.immune = context.status == moves.StatusSleep
	case abilities.ByID.Immunity:
		context.immune = context.status == moves.StatusPoison || context.status == moves.StatusToxic
	case abilities.ByID.Waterveil:
		context.immune = context.status == moves.StatusBurn
	case abilities.ByID.Magmaarmor:
		context.immune = context.status == moves.StatusFreeze
	case abilities.ByID.Pastelveil:
		context.immune = context.status == moves.StatusPoison || context.status == moves.StatusToxic
	case abilities.ByID.Leafguard:
		context.immune = context.status != "" && (effectiveWeather(context.state) == moves.WeatherSun || effectiveWeather(context.state) == moves.WeatherHarshSun)
	case abilities.ByID.Sweetveil:
		context.immune = context.status == moves.StatusSleep
	}
}

// applyConfusionImmunity blocks confusion for a holder with Own Tempo.
func applyConfusionImmunity(context *effectContext) {
	context.immune = context.volatile == moves.VolatileConfusion
}

// applyVolatileAbilityImmunity blocks volatile effects prevented by specific abilities.
func applyVolatileAbilityImmunity(context *effectContext) {
	switch context.pokemon.Ability {
	case abilities.ByID.Innerfocus:
		context.immune = context.volatile == moves.VolatileFlinch
	case abilities.ByID.Oblivious:
		context.immune = context.volatile == moves.VolatileAttract || context.volatile == moves.VolatileTaunt
	}
}

// applyStatusBerry cures the major status assigned to its matching held berry.
func applyStatusBerry(context *effectContext) {
	if context.status == "" || !statusBerryMatches(context.pokemon.Item, context.status) || unnervePreventsBerry(context.state, context.target.SideID) {
		return
	}

	var consumed *items.Item = eatHeldBerry(context.pokemon)
	clearMajorStatus(context.pokemon)
	applyCheekPouch(context.pokemon, context.target, context.events, consumed)
	*context.events = append(*context.events,
		engine.Event{Kind: engine.EventStatusChanged, Actor: context.target, Target: &context.target},
		engine.Event{Kind: engine.EventItemConsumed, Actor: context.target, Target: &context.target, Item: consumed},
	)
}

// statusBerryMatches reports whether a status berry cures the applied condition.
func statusBerryMatches(item *items.Item, status moves.Status) (matches bool) {
	switch item {
	case items.ByID.Cheriberry, items.ByID.Przcureberry:
		matches = status == moves.StatusParalysis
	case items.ByID.Chestoberry, items.ByID.Mintberry:
		matches = status == moves.StatusSleep
	case items.ByID.Pechaberry, items.ByID.Psncureberry:
		matches = status == moves.StatusPoison || status == moves.StatusToxic
	case items.ByID.Rawstberry, items.ByID.Burntberry:
		matches = status == moves.StatusBurn
	case items.ByID.Aspearberry, items.ByID.Iceberry:
		matches = status == moves.StatusFreeze
	case items.ByID.Lumberry, items.ByID.Miracleberry:
		matches = status != ""
	}

	return
}

// applyConfusionBerry cures confusion and consumes Lum or Persim Berry.
func applyConfusionBerry(context *effectContext) {
	if context.volatile != moves.VolatileConfusion || context.pokemon.ConfusionTurns == 0 || unnervePreventsBerry(context.state, context.target.SideID) {
		return
	}

	var consumed *items.Item = eatHeldBerry(context.pokemon)
	context.pokemon.ConfusionTurns = 0
	applyCheekPouch(context.pokemon, context.target, context.events, consumed)
	*context.events = append(*context.events,
		engine.Event{Kind: engine.EventVolatileChanged, Actor: context.target, Target: &context.target, Volatile: moves.VolatileConfusion},
		engine.Event{Kind: engine.EventItemConsumed, Actor: context.target, Target: &context.target, Item: consumed},
	)
}

// applyWeatherSetter runs a weather-setting ability when its holder enters battle.
func applyWeatherSetter(context *effectContext) {
	applyWeatherAbility(context.state, context.pokemon, context.target, context.events)
}

// applyTerrainSetter runs a terrain-setting ability when its holder enters battle.
func applyTerrainSetter(context *effectContext) {
	applyTerrainAbility(context.state, context.pokemon, context.target, context.events)
}
