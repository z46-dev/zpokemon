package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// activeAbility reports whether any active combatant has the requested unsuppressed ability.
func activeAbility(state *engine.StateSnapshot, ability *abilities.Ability) (active bool) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		for _, teamIndex := range player.ActiveIndices {
			var pokemon *engine.Pokemon = &player.Team[teamIndex]
			if pokemon.Ability == ability && !abilitySuppressed(pokemon) {
				active = true
				return
			}
		}
	}

	return
}

// sideHasAbility reports whether a participant on the selected side has an active ability.
func sideHasAbility(state *engine.StateSnapshot, sideID string, ability *abilities.Ability) (active bool) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.SideID != sideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var pokemon *engine.Pokemon = &player.Team[teamIndex]
			if pokemon.Ability == ability && !abilitySuppressed(pokemon) {
				active = true
				return
			}
		}
	}

	return
}

// sideHasAllyAbility checks for an active ability holder other than the selected combatant.
func sideHasAllyAbility(state *engine.StateSnapshot, target engine.PokemonTarget, ability *abilities.Ability) (active bool) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.SideID != target.SideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			if player.ID == target.PlayerID && teamIndex == target.TeamIndex {
				continue
			}

			var pokemon *engine.Pokemon = &player.Team[teamIndex]
			if pokemon.Ability == ability && !abilitySuppressed(pokemon) {
				active = true
				return
			}
		}
	}

	return
}

// moveIsDampBlocked reports whether a move would cause its user to explode or faint.
func moveIsDampBlocked(move *moves.Move) (blocked bool) {
	switch move {
	case moves.ByID.Explosion, moves.ByID.Selfdestruct, moves.ByID.Mindblown, moves.ByID.Mistyexplosion:
		blocked = true
	}

	return
}
