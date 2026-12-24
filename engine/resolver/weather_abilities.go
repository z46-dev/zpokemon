package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// effectiveWeather returns no weather while Air Lock or Cloud Nine suppresses its effects.
func effectiveWeather(state *engine.StateSnapshot) (weather moves.Weather) {
	weather = state.Field.Weather.Kind
	if activeAbility(state, abilities.ByID.Airlock) || activeAbility(state, abilities.ByID.Cloudnine) {
		weather = moves.WeatherNone
	}

	return
}

// auraPowerMultiplier resolves Dark Aura, Fairy Aura, and Aura Break on active combatants.
func auraPowerMultiplier(state *engine.StateSnapshot, moveType types.Type) (multiplier float64) {
	var auraActive bool
	multiplier = 1
	switch moveType {
	case types.Dark:
		auraActive = activeAbility(state, abilities.ByID.Darkaura)
	case types.Fairy:
		auraActive = activeAbility(state, abilities.ByID.Fairyaura)
	}

	if !auraActive {
		return
	}

	if activeAbility(state, abilities.ByID.Aurabreak) {
		multiplier = 0.75
	} else {
		multiplier = 4.0 / 3.0
	}

	return
}
