package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// shedShellActive reports whether the held item currently permits escape from traps.
func shedShellActive(pokemon *engine.Pokemon) (active bool) {
	active = pokemon != nil && pokemon.Item == items.ByID.Shedshell && !itemSuppressed(pokemon)
	return
}

// trappedByAbility reports whether an active opponent prevents the actor from switching.
func trappedByAbility(state *engine.StateSnapshot, actor engine.PokemonTarget, outgoing *engine.Pokemon) (trapped bool) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.SideID == actor.SideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var opponent *engine.Pokemon = &player.Team[teamIndex]
			if opponent.HP <= 0 || abilitySuppressed(opponent) {
				continue
			}

			switch opponent.Ability {
			case abilities.ByID.Arenatrap:
				trapped = isGrounded(outgoing) && !speciesHasType(outgoing, types.Ghost)
			case abilities.ByID.Shadowtag:
				trapped = !speciesHasType(outgoing, types.Ghost)
			case abilities.ByID.Magnetpull:
				trapped = speciesHasType(outgoing, types.Steel)
			}

			if trapped {
				return
			}
		}
	}

	return
}
