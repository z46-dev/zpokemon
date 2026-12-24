package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/engine"
)

// applyCheekPouch heals its holder after any berry is consumed.
func applyCheekPouch(pokemon *engine.Pokemon, target engine.PokemonTarget, events *[]engine.Event, consumed *items.Item) {
	if pokemon.Ability != abilities.ByID.Cheekpouch || abilitySuppressed(pokemon) || consumed == nil || !consumed.IsBerry {
		return
	}

	if healPokemonAmount(pokemon, max(1, pokemon.MaxHP/3)) > 0 {
		*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: target, Target: &target, Item: consumed})
	}
}

// unnervePreventsBerry checks active opponents for an unsuppressed Unnerve holder.
func unnervePreventsBerry(state *engine.StateSnapshot, sideID string) (prevented bool) {
	if state == nil {
		return
	}

	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.SideID == sideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var pokemon *engine.Pokemon = &player.Team[teamIndex]
			if pokemon.Ability == abilities.ByID.Unnerve && !abilitySuppressed(pokemon) {
				prevented = true
				return
			}
		}
	}

	return
}
