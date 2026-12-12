package engine

import (
	"time"

	"github.com/z46-dev/zpokemon/dex/moves"
)

// startPivotWindow pauses the turn for the U-turn user's required replacement choice.
func (battle *Battle) startPivotWindow(actor PokemonTarget, remaining []PlayerAction, now time.Time) (started bool) {
	var player *Player
	for playerIndex := range battle.state.Players {
		if battle.state.Players[playerIndex].ID == actor.PlayerID && battle.state.Players[playerIndex].SideID == actor.SideID {
			player = &battle.state.Players[playerIndex]
			break
		}
	}
	if player == nil || actor.TeamIndex < 0 || actor.TeamIndex >= len(player.Team) {
		return
	}

	var available []int
	for teamIndex, pokemon := range player.Team {
		if !containsIndex(player.ActiveIndices, teamIndex) && pokemon.HP > 0 {
			available = append(available, teamIndex)
		}
	}
	if len(available) == 0 {
		return
	}

	battle.nextRequestID++
	var active Pokemon = clonePokemon([]Pokemon{player.Team[actor.TeamIndex]})[0]
	battle.requests = []ActionRequest{{
		RequestID: battle.nextRequestID,
		Turn:      battle.state.Turn,
		PlayerID:  player.ID,
		Actor:     actor,
		Deadline:  now.Add(battle.actionTimeLimit),
		Active:    active,
		Moves:     append([]*moves.Move(nil), active.Moves...),
		Switches:  available,
	}}
	battle.actions = nil
	battle.continuationActions = clonePlayerActions(remaining)
	var pivotActor PokemonTarget = actor
	battle.pivotActor = &pivotActor
	battle.phase = PhaseAwaitingPivot
	battle.deadline = now.Add(battle.actionTimeLimit)
	started = true
	return
}
