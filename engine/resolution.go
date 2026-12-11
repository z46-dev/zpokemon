package engine

import "fmt"

// ResolveTurn runs the configured rule resolver and commits its returned state.
func (battle *Battle) ResolveTurn() (result TurnResult, err error) {
	battle.mutex.Lock()
	if battle.phase != PhaseResolving || battle.resolutionInFlight {
		battle.mutex.Unlock()
		err = fmt.Errorf("turn is not ready to resolve")
		return
	}

	battle.resolutionInFlight = true

	var (
		turn    uint64        = battle.state.Turn
		state   StateSnapshot = cloneState(battle.state)
		actions []PlayerAction
	)

	for _, player := range battle.state.Players {
		for _, action := range battle.actions {
			if action.PlayerID == player.ID {
				actions = append(actions, clonePlayerAction(action))
				break
			}
		}
	}

	battle.mutex.Unlock()

	var resolution Resolution
	if resolution, err = battle.resolver.Resolve(state, actions); err != nil {
		battle.mutex.Lock()
		battle.resolutionInFlight = false
		battle.mutex.Unlock()
		return
	}

	battle.mutex.Lock()
	defer battle.mutex.Unlock()

	battle.resolutionInFlight = false
	if battle.phase != PhaseResolving || battle.state.Turn != turn {
		err = fmt.Errorf("battle changed while the turn was resolving")
		return
	}

	if err = validateResolution(battle.state, resolution); err != nil {
		return
	}

	resolution.State.Turn = turn
	battle.state = cloneState(resolution.State)
	battle.phase = PhaseAwaitingPresentation
	battle.deadline = battle.clock.Now().Add(battle.presentationTimeLimit)
	battle.acknowledgements = make(map[string]bool, len(battle.state.Players))
	result = TurnResult{
		Turn:     turn,
		Events:   cloneEvents(resolution.Events),
		WinnerID: resolution.WinnerID,
		Draw:     resolution.Draw,
		Deadline: battle.deadline,
	}

	battle.result = &result
	return
}

// validateResolution ensures a resolver cannot change the battle's participant or team shape.
func validateResolution(current StateSnapshot, resolution Resolution) (err error) {
	if len(resolution.State.Players) != len(current.Players) {
		err = fmt.Errorf("resolver changed the number of players")
		return
	}

	if resolution.Draw && resolution.WinnerID != "" {
		err = fmt.Errorf("resolution cannot have both a winner and a draw")
		return
	}

	if resolution.WinnerID != "" {
		var winnerFound bool
		for _, player := range current.Players {
			if player.ID == resolution.WinnerID {
				winnerFound = true
				break
			}
		}

		if !winnerFound {
			err = fmt.Errorf("resolver selected an unknown winner %q", resolution.WinnerID)
			return
		}
	}

	for index, player := range current.Players {
		var updated Player = resolution.State.Players[index]
		if updated.ID != player.ID || len(updated.Team) != len(player.Team) {
			err = fmt.Errorf("resolver changed player or team identity at slot %d", index)
			return
		}

		if updated.ActiveIndex < 0 || updated.ActiveIndex >= len(updated.Team) {
			err = fmt.Errorf("resolver returned an invalid active team index for player %q", updated.ID)
			return
		}

		for teamIndex := range updated.Team {
			if err = validatePokemon(&updated.Team[teamIndex]); err != nil {
				err = fmt.Errorf("resolver returned invalid player %q team slot %d: %w", updated.ID, teamIndex, err)
				return
			}
		}
	}

	return
}
