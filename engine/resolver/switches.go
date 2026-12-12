package resolver

import (
	"fmt"
	"slices"

	"github.com/z46-dev/zpokemon/dex/moves"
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

		var outgoing *engine.Pokemon
		if outgoing, err = activePokemon(state, action.Actor); err != nil {
			return
		}

		if outgoing.HP > 0 && outgoing.PartialTrapTurns > 0 {
			err = fmt.Errorf("acting Pokémon is trapped and cannot switch")
			return
		}

		if outgoing.HP > 0 && outgoing.Ingrained {
			err = fmt.Errorf("acting Pokémon is rooted and cannot switch")
			return
		}

		if outgoing.HP > 0 && outgoing.Volatile.OctolockSource != (engine.PokemonTarget{}) {
			err = fmt.Errorf("acting PokÃ©mon is trapped by Octolock and cannot switch")
			return
		}

		if outgoing.HP > 0 && outgoing.Volatile.NoRetreat {
			err = fmt.Errorf("acting Pokémon used No Retreat and cannot switch")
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
		outgoing = &player.Team[action.Actor.TeamIndex]
		outgoing.Stages = moves.StatStages{}
		outgoing.ToxicTurns = 0
		outgoing.SubstituteHP = 0
		outgoing.Protecting = false
		outgoing.Protection = ""
		outgoing.ProtectStreak = 0
		outgoing.Enduring = false
		outgoing.Flinched = false
		outgoing.ConfusionTurns = 0
		outgoing.YawnTurns = 0
		outgoing.LeechSeeded = false
		outgoing.LeechSeedSource = engine.PokemonTarget{}
		outgoing.AquaRing = false
		outgoing.Ingrained = false
		outgoing.Nightmared = false
		outgoing.SaltCured = false
		outgoing.YawnSource = engine.PokemonTarget{}
		outgoing.YawnMove = nil
		outgoing.PartialTrapTurns = 0
		outgoing.PartialTrapSource = engine.PokemonTarget{}
		outgoing.MagnetRiseTurns = 0
		outgoing.TelekinesisTurns = 0
		outgoing.Charged = false
		outgoing.Tarred = false
		outgoing.Grounded = false
		outgoing.TauntTurns = 0
		outgoing.EncoreTurns = 0
		outgoing.DisableTurns = 0
		outgoing.EncoreMove = nil
		outgoing.DisabledMove = nil
		outgoing.LastMove = nil
		outgoing.Tormented = false
		outgoing.Volatile = engine.VolatileState{}
		player.ActiveIndices[activeSlot] = action.Action.SwitchTo
		switchedOut[action.Actor] = incoming

		var copiedIncoming engine.PokemonTarget = incoming
		*events = append(*events, engine.Event{Kind: engine.EventPokemonSwitched, PlayerID: action.PlayerID, PokemonIndex: action.Actor.TeamIndex, Actor: action.Actor, Target: &copiedIncoming})
	}

	return
}
