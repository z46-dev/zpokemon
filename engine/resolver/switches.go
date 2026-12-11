package resolver

import (
	"fmt"
	"slices"

	"github.com/z46-dev/zpokemon/engine"
)

// applySwitches resolves all switches before move execution and records replacement targets.
func applySwitches(state *engine.StateSnapshot, actions []engine.PlayerAction, switchedOut map[engine.PokemonTarget]engine.PokemonTarget, events *[]engine.Event) (err error) {
	for _, action := range actions {
		if action.PlayerID != action.Actor.PlayerID {
			err = fmt.Errorf("action owner does not match its actor")
			return
		}

		if action.Action.Kind != engine.ActionSwitch {
			if action.Action.Kind != engine.ActionUseMove {
				err = fmt.Errorf("unsupported action kind %q", action.Action.Kind)
			}

			if err != nil {
				return
			}

			continue
		}

		if _, err = activePokemon(state, action.Actor); err != nil {
			return
		}

		var player *engine.Player
		for playerIndex := range state.Players {
			if state.Players[playerIndex].ID == action.PlayerID {
				player = &state.Players[playerIndex]
				break
			}
		}

		if player == nil || action.Action.SwitchTo < 0 || action.Action.SwitchTo >= len(player.Team) || slices.Contains(player.ActiveIndices, action.Action.SwitchTo) {
			err = fmt.Errorf("switch target is unavailable")
			return
		}

		if player.Team[action.Action.SwitchTo].HP <= 0 {
			err = fmt.Errorf("cannot switch to a fainted Pokémon")
			return
		}

		var activeSlot int = -1
		for slotIndex, teamIndex := range player.ActiveIndices {
			if teamIndex == action.Actor.TeamIndex {
				activeSlot = slotIndex
				break
			}
		}

		if activeSlot < 0 {
			err = fmt.Errorf("acting Pokémon is not active")
			return
		}

		var incoming engine.PokemonTarget = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: action.Action.SwitchTo}
		player.ActiveIndices[activeSlot] = action.Action.SwitchTo
		switchedOut[action.Actor] = incoming

		var copiedIncoming engine.PokemonTarget = incoming
		*events = append(*events, engine.Event{Kind: engine.EventPokemonSwitched, PlayerID: action.PlayerID, PokemonIndex: action.Actor.TeamIndex, Actor: action.Actor, Target: &copiedIncoming})
	}

	return
}
