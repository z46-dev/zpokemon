package resolver

import (
	"fmt"
	"slices"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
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

		if outgoing.HP > 0 && outgoing.PartialTrapTurns > 0 && !shedShellActive(outgoing) {
			err = fmt.Errorf("acting Pokémon is trapped and cannot switch")
			return
		}

		if outgoing.HP > 0 && outgoing.Ingrained && !shedShellActive(outgoing) {
			err = fmt.Errorf("acting Pokémon is rooted and cannot switch")
			return
		}

		if outgoing.HP > 0 && outgoing.Volatile.OctolockSource != (engine.PokemonTarget{}) && !shedShellActive(outgoing) {
			err = fmt.Errorf("acting PokÃ©mon is trapped by Octolock and cannot switch")
			return
		}

		if outgoing.HP > 0 && outgoing.Volatile.NoRetreat && !shedShellActive(outgoing) {
			err = fmt.Errorf("acting Pokémon used No Retreat and cannot switch")
			return
		}

		if outgoing.HP > 0 && !shedShellActive(outgoing) && trappedByAbility(state, action.Actor, outgoing) {
			err = fmt.Errorf("acting Pokémon is trapped by an opposing ability and cannot switch")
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
		if outgoing.HP > 0 && outgoing.Ability == abilities.ByID.Regenerator && !abilitySuppressed(outgoing) && healPokemon(outgoing, moves.EffectRatio{Numerator: 1, Denominator: 3}) > 0 {
			*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: action.Actor, Target: &action.Actor})
		}

		var (
			lunarDancePending bool = outgoing.HP == 0 && outgoing.Volatile.LunarDance
			zHealPending      bool = outgoing.Volatile.ZMoveHealReplacement
		)

		if outgoing.Status != "" && outgoing.Ability == abilities.ByID.Naturalcure && !abilitySuppressed(outgoing) {
			outgoing.Status = ""
			outgoing.SleepTurns = 0
			outgoing.ToxicTurns = 0
			*events = append(*events, engine.Event{Kind: engine.EventStatusChanged, Actor: action.Actor, Target: &action.Actor})
		}

		clearPermanentFieldOnSwitch(state, action.Actor, events)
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
		outgoing.FlashFireBoosted = false
		outgoing.LansatBerryBoosted = false
		outgoing.Tarred = false
		outgoing.Grounded = false
		outgoing.LastMove = nil
		outgoing.ChoiceLockedMove = nil
		outgoing.Types = append(outgoing.Types[:0], outgoing.Species.Types...)
		outgoing.ProteanUsed = false
		outgoing.Volatile = engine.VolatileState{}
		player.ActiveIndices[activeSlot] = action.Action.SwitchTo
		switchedOut[action.Actor] = incoming

		var copiedIncoming engine.PokemonTarget = incoming
		*events = append(*events, engine.Event{Kind: engine.EventPokemonSwitched, PlayerID: action.PlayerID, PokemonIndex: action.Actor.TeamIndex, Actor: action.Actor, Target: &copiedIncoming})
		if lunarDancePending {
			if err = applyLunarDanceRecovery(&player.Team[action.Action.SwitchTo], incoming, events); err != nil {
				return
			}
		} else if zHealPending {
			var pokemon *engine.Pokemon = &player.Team[action.Action.SwitchTo]
			if healPokemonAmount(pokemon, pokemon.MaxHP) > 0 {
				*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: incoming, Target: &incoming})
			}
		}

		applySwitchInEffects(state, incoming, events)
	}

	return
}

// applyLunarDanceRecovery restores the replacement's HP, major status, and all move PP.
func applyLunarDanceRecovery(pokemon *engine.Pokemon, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	if err = pokemon.EnsureMovePP(); err != nil {
		return
	}

	var recoveredHP int = pokemon.MaxHP - pokemon.HP
	pokemon.HP = pokemon.MaxHP
	pokemon.Status = ""
	pokemon.SleepTurns = 0
	pokemon.ToxicTurns = 0
	if recoveredHP > 0 {
		*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: target, Target: &target, Move: moves.ByID.Lunardance, Amount: recoveredHP})
	}

	for index, previousPP := range pokemon.PP {
		if previousPP.Current >= previousPP.Maximum {
			continue
		}

		pokemon.PP[index].Current = previousPP.Maximum
		*events = append(*events, engine.Event{Kind: engine.EventPPChanged, Actor: target, Target: &target, Move: pokemon.Moves[index], Amount: previousPP.Maximum - previousPP.Current})
	}

	return
}

// applySwitchInEffects dispatches entry abilities after the incoming combatant is active.
func applySwitchInEffects(state *engine.StateSnapshot, target engine.PokemonTarget, events *[]engine.Event) {
	var pokemon *engine.Pokemon
	for playerIndex := range state.Players {
		if state.Players[playerIndex].ID == target.PlayerID {
			pokemon = &state.Players[playerIndex].Team[target.TeamIndex]
			break
		}
	}

	if pokemon == nil {
		return
	}

	var context effectContext = effectContext{state: state, pokemon: pokemon, target: target, events: events}
	if pokemon.Ability == abilities.ByID.Slowstart && !abilitySuppressed(pokemon) {
		pokemon.SlowStartTurns = 5
	}

	dispatchEffects(effectSwitchIn, &context)
	if pokemon.Item == items.ByID.Berserkgene {
		if applied := applyStatStages(pokemon, moves.StatStages{Attack: 2}); applied.Attack != 0 {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: target, Target: &target, Stages: applied})
		}

		if pokemon.ConfusionTurns == 0 {
			pokemon.ConfusionTurns = 255
			*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatileConfusion, VolatileActive: true})
		}

		var consumed *items.Item = removeHeldItem(pokemon)
		*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: target, Target: &target, Item: consumed})
	}
}

// hasLivingReplacement reports whether the user's side can fill its slot after Lunar Dance.
func hasLivingReplacement(state *engine.StateSnapshot, actor engine.PokemonTarget) (found bool) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.ID != actor.PlayerID || player.SideID != actor.SideID {
			continue
		}

		for teamIndex, pokemon := range player.Team {
			if pokemon.HP <= 0 {
				continue
			}

			var active bool
			for _, activeIndex := range player.ActiveIndices {
				if activeIndex == teamIndex {
					active = true
					break
				}
			}

			if !active {
				found = true
				return
			}
		}
	}

	return
}
