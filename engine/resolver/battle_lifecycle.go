package resolver

import (
	"fmt"
	"slices"

	"github.com/z46-dev/zpokemon/engine"
)

// eventFor creates a presentation event linked to the acting and targeted combatants.
func eventFor(kind engine.EventKind, action engine.PlayerAction, target *engine.PokemonTarget, amount int) (event engine.Event) {
	event = engine.Event{Kind: kind, PlayerID: action.PlayerID, PokemonIndex: action.Actor.TeamIndex, Actor: action.Actor, Move: action.Action.Move, Target: target, Amount: amount}
	return
}

// setWinner records the only side with living combatants, or a draw if none remain.
func (resolver *Resolver) setWinner(resolution *engine.Resolution) {
	var livingSides []string
	for _, side := range resolution.State.Sides {
		if side.Forfeited || !sideHasLivingPokemon(resolution.State, side.ID) {
			continue
		}

		livingSides = append(livingSides, side.ID)
	}

	switch len(livingSides) {
	case 0:
		resolution.Draw = true
	case 1:
		resolution.WinnerSideID = livingSides[0]
		for _, player := range resolution.State.Players {
			if player.SideID == livingSides[0] {
				resolution.WinnerID = player.ID
				break
			}
		}
	}
}

// sideHasLivingPokemon reports whether any participant on a side retains a living team member.
func sideHasLivingPokemon(state engine.StateSnapshot, sideID string) (living bool) {
	for _, player := range state.Players {
		if player.SideID != sideID {
			continue
		}

		for _, pokemon := range player.Team {
			if pokemon.HP > 0 {
				living = true
				return
			}
		}
	}

	return
}

// activePokemon locates a team member and verifies that it is currently active.
func activePokemon(state *engine.StateSnapshot, target engine.PokemonTarget) (pokemon *engine.Pokemon, err error) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.ID != target.PlayerID || player.SideID != target.SideID {
			continue
		}

		if target.TeamIndex < 0 || target.TeamIndex >= len(player.Team) {
			err = fmt.Errorf("team index %d is invalid for player %q", target.TeamIndex, target.PlayerID)
			return
		}

		if slices.Contains(player.ActiveIndices, target.TeamIndex) {
			pokemon = &player.Team[target.TeamIndex]
			return
		}

		err = fmt.Errorf("target team index %d is not active for player %q", target.TeamIndex, target.PlayerID)
		return
	}

	err = fmt.Errorf("unknown combatant %q", target.PlayerID)
	return
}
