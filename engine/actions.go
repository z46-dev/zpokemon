package engine

import "fmt"

// Requests returns a copy of the simultaneous action requests for the current turn.
func (battle *Battle) Requests() (requests []ActionRequest) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()
	if battle.phase == PhaseAwaitingActions {
		requests = cloneRequests(battle.requests)
	}

	return
}

// SubmitAction validates and stores one player's response to the current request.
func (battle *Battle) SubmitAction(response ActionResponse) (allReady bool, err error) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()

	if battle.phase != PhaseAwaitingActions {
		err = fmt.Errorf("battle is not accepting actions")
		return
	}

	if !battle.clock.Now().Before(battle.deadline) {
		err = fmt.Errorf("action deadline has passed")
		return
	}

	var request *ActionRequest
	for index := range battle.requests {
		if battle.requests[index].PlayerID == response.PlayerID {
			request = &battle.requests[index]
			break
		}
	}

	if request == nil || request.RequestID != response.RequestID {
		err = fmt.Errorf("action response does not match a current request")
		return
	}

	for _, submitted := range battle.actions {
		if submitted.PlayerID == response.PlayerID {
			err = fmt.Errorf("player %q already submitted an action", response.PlayerID)
			return
		}
	}

	if err = battle.validateAction(response.PlayerID, response.Action); err != nil {
		return
	}

	battle.actions = append(battle.actions, PlayerAction{PlayerID: response.PlayerID, Action: cloneAction(response.Action)})
	allReady = len(battle.actions) == len(battle.state.Players)
	if allReady {
		battle.phase = PhaseResolving
	}

	return
}

// validateAction checks that a choice is available to the responding player.
func (battle *Battle) validateAction(playerID string, action Action) (err error) {
	var player *Player
	for index := range battle.state.Players {
		if battle.state.Players[index].ID == playerID {
			player = &battle.state.Players[index]
			break
		}
	}

	if player == nil {
		err = fmt.Errorf("unknown player %q", playerID)
		return
	}

	var active *Pokemon = &player.Team[player.ActiveIndex]
	switch action.Kind {
	case ActionUseMove:
		if action.Move == nil {
			err = fmt.Errorf("move action requires a move")
			return
		}

		var canUse bool
		for _, move := range active.Moves {
			if move == action.Move {
				canUse = true
				break
			}
		}

		if !canUse {
			err = fmt.Errorf("move %q is not in the active Pokémon's moveset", action.Move.Name)
			return
		}

		if action.Target != nil && !battle.validTarget(*action.Target) {
			err = fmt.Errorf("move target is not an active battle Pokémon")
			return
		}
	case ActionSwitch:
		if action.SwitchTo < 0 || action.SwitchTo >= len(player.Team) || action.SwitchTo == player.ActiveIndex {
			err = fmt.Errorf("switch target is not a different team slot")
			return
		}

		if player.Team[action.SwitchTo].HP <= 0 {
			err = fmt.Errorf("cannot switch to a fainted Pokémon")
			return
		}
	default:
		err = fmt.Errorf("unsupported action kind %q", action.Kind)
		return
	}

	return
}

// validTarget reports whether a target identifies a living combatant in this battle.
func (battle *Battle) validTarget(target PokemonTarget) (valid bool) {
	for _, player := range battle.state.Players {
		if player.ID == target.PlayerID && target.TeamIndex >= 0 && target.TeamIndex < len(player.Team) {
			valid = player.Team[target.TeamIndex].HP > 0
			return
		}
	}

	return
}

// PendingActions returns validated choices in player order when a turn is ready to resolve.
func (battle *Battle) PendingActions() (actions []PlayerAction, err error) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()

	if battle.phase != PhaseResolving {
		err = fmt.Errorf("turn is not ready to resolve")
		return
	}

	actions = make([]PlayerAction, 0, len(battle.actions))
	for _, player := range battle.state.Players {
		for _, action := range battle.actions {
			if action.PlayerID == player.ID {
				actions = append(actions, clonePlayerAction(action))
				break
			}
		}
	}

	return
}
