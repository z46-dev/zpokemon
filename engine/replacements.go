package engine

import (
	"time"

	"github.com/z46-dev/zpokemon/dex/moves"
)

// startReplacementWindow requests forced replacements without consuming a regular action.
func (battle *Battle) startReplacementWindow(now time.Time) (started bool) {
	battle.requests = make([]ActionRequest, 0)
	for _, player := range battle.state.Players {
		if battle.forfeitedSides[player.SideID] {
			continue
		}

		var available []int
		for teamIndex, pokemon := range player.Team {
			if !containsIndex(player.ActiveIndices, teamIndex) && pokemon.HP > 0 {
				available = append(available, teamIndex)
			}
		}

		if len(available) == 0 {
			continue
		}

		var requestLimit int = min(len(available), len(player.ActiveIndices))
		for _, activeIndex := range player.ActiveIndices {
			if requestLimit == 0 {
				break
			}

			if player.Team[activeIndex].HP > 0 {
				continue
			}

			battle.nextRequestID++
			var active Pokemon = clonePokemon([]Pokemon{player.Team[activeIndex]})[0]
			battle.requests = append(battle.requests, ActionRequest{
				RequestID: battle.nextRequestID,
				Turn:      battle.state.Turn,
				PlayerID:  player.ID,
				Actor:     PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: activeIndex},
				Deadline:  now.Add(battle.actionTimeLimit),
				Active:    active,
				Moves:     append([]*moves.Move(nil), active.Moves...),
				Switches:  append([]int(nil), available...),
			})

			requestLimit--
		}
	}

	if len(battle.requests) == 0 {
		return
	}

	battle.phase = PhaseAwaitingReplacements
	battle.deadline = now.Add(battle.actionTimeLimit)
	battle.replacementInProgress = true
	started = true
	return
}
