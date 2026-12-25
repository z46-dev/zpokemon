package engine

import (
	"time"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
)

// Snapshot returns a detached view of the current battle state and phase.
func (battle *Battle) snapshot() (state StateSnapshot, phase Phase, deadline time.Time) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()

	state, phase, deadline = cloneState(battle.state), battle.phase, battle.deadline
	return
}

// Result returns the current turn result, if it has been resolved.
func (battle *Battle) resultSnapshot() (result *TurnResult) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()

	if battle.result != nil {
		var copyOfResult TurnResult = *battle.result
		copyOfResult.Events = cloneEvents(battle.result.Events)
		result = &copyOfResult
	}

	return
}

// currentUpdate builds the structured view returned after deadline changes.
func (battle *Battle) currentUpdate() (update Update) {
	update.Phase = battle.phase
	if battle.phase == PhaseAwaitingActions || battle.phase == PhaseAwaitingReplacements || battle.phase == PhaseAwaitingPivot {
		update.Requests = cloneRequests(battle.requests)
	}

	if battle.result != nil {
		var result TurnResult = *battle.result
		result.Events = cloneEvents(battle.result.Events)
		update.Result = &result
	}

	return
}

// hasPlayer reports whether a player ID belongs to the battle.
func (battle *Battle) hasPlayer(playerID string) (found bool) {
	for _, player := range battle.state.Players {
		if player.ID == playerID {
			found = !battle.forfeitedSides[player.SideID]
			return
		}
	}

	return
}

// activePlayerIDs returns participants who have not forfeited their side.
func (battle *Battle) activePlayerIDs() (playerIDs []string) {
	for _, player := range battle.state.Players {
		if !battle.forfeitedSides[player.SideID] {
			playerIDs = append(playerIDs, player.ID)
		}
	}

	return
}

// cloneState copies mutable team and move slices while preserving immutable dex pointers.
func cloneState(state StateSnapshot) (copyOfState StateSnapshot) {
	copyOfState.Turn = state.Turn
	copyOfState.Field = state.Field
	copyOfState.Sides = make([]Side, len(state.Sides))
	for index, side := range state.Sides {
		copyOfState.Sides[index] = side
		copyOfState.Sides[index].PlayerIDs = append([]string(nil), side.PlayerIDs...)
	}

	copyOfState.Players = make([]Player, len(state.Players))
	for index, player := range state.Players {
		copyOfState.Players[index] = player
		copyOfState.Players[index].Team = clonePokemon(player.Team)
		copyOfState.Players[index].ActiveIndices = append([]int(nil), player.ActiveIndices...)
	}

	return
}

// clonePokemon copies mutable move slices and combatant values.
func clonePokemon(pokemon []Pokemon) (copyOfPokemon []Pokemon) {
	copyOfPokemon = make([]Pokemon, len(pokemon))

	for index, species := range pokemon {
		copyOfPokemon[index] = species
		copyOfPokemon[index].Moves = append([]*moves.Move(nil), species.Moves...)
		copyOfPokemon[index].PP = append([]MovePP(nil), species.PP...)
	}

	return
}

// cloneAction copies the optional target value.
func cloneAction(action Action) (copyOfAction Action) {
	copyOfAction = action

	if action.Target != nil {
		var target PokemonTarget = *action.Target
		copyOfAction.Target = &target
	}

	return
}

// clonePlayerAction copies the action and its optional target.
func clonePlayerAction(action PlayerAction) (copyOfAction PlayerAction) {
	copyOfAction = PlayerAction{
		RequestID: action.RequestID, PlayerID: action.PlayerID, Actor: action.Actor, ActorGender: action.ActorGender, Action: cloneAction(action.Action),
	}

	return
}

// clonePlayerActions copies each action and its optional target value.
func clonePlayerActions(actions []PlayerAction) (copies []PlayerAction) {
	copies = make([]PlayerAction, len(actions))
	for index, action := range actions {
		copies[index] = clonePlayerAction(action)
	}
	return
}

// cloneRequests copies mutable choices attached to action requests.
func cloneRequests(requests []ActionRequest) (copies []ActionRequest) {
	copies = make([]ActionRequest, len(requests))
	for index, request := range requests {
		copies[index] = request
		copies[index].Active = clonePokemon([]Pokemon{request.Active})[0]
		copies[index].Moves = append([]*moves.Move(nil), request.Moves...)
		copies[index].Options = append([]MoveOption(nil), request.Options...)
		copies[index].Switches = append([]int(nil), request.Switches...)
	}

	return
}

// cloneEvents copies mutable target values attached to events.
func cloneEvents(events []Event) (copies []Event) {
	copies = make([]Event, len(events))
	for index, event := range events {
		copies[index] = event
		if event.Target != nil {
			var target PokemonTarget = *event.Target
			copies[index].Target = &target
		}

		copies[index].Types = append([]types.Type(nil), event.Types...)
	}

	return
}
