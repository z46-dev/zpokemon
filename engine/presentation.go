package engine

import "fmt"

// AcknowledgePresentation records that a player is ready to see the next turn.
func (battle *Battle) acknowledgePresentation(playerID string, turn uint64) (update Update, err error) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()

	if battle.phase != PhaseAwaitingPresentation || battle.result == nil || battle.result.Turn != turn {
		err = fmt.Errorf("presentation acknowledgement is stale")
		return
	}

	if !battle.hasPlayer(playerID) {
		err = fmt.Errorf("unknown player %q", playerID)
		return
	}

	if !battle.clock.Now().Before(battle.deadline) {
		battle.advanceAfterPresentation()
		update = battle.currentUpdate()
		return
	}

	if battle.acknowledgements[playerID] {
		err = fmt.Errorf("player %q already acknowledged presentation", playerID)
		return
	}

	battle.acknowledgements[playerID] = true
	if len(battle.acknowledgements) == len(battle.activePlayerIDs()) {
		battle.advanceAfterPresentation()
	}

	update = battle.currentUpdate()
	return
}

// AcknowledgePresentation advances the presentation phase and returns only this player's view.
func (battle *Battle) AcknowledgePresentation(playerID string, turn uint64) (view PlayerView, err error) {
	if _, err = battle.acknowledgePresentation(playerID, turn); err != nil {
		return
	}

	view, err = battle.ViewFor(playerID)
	return
}

// AdvanceDeadlinesFor applies expired deadlines and returns only this player's view.
func (battle *Battle) AdvanceDeadlinesFor(playerID string) (view PlayerView, err error) {
	if view, err = battle.ViewFor(playerID); err != nil {
		return
	}

	battle.advanceDeadlines()
	view, err = battle.ViewFor(playerID)
	return
}

// AdvanceDeadlines applies expired action or presentation deadlines without background goroutines.
func (battle *Battle) advanceDeadlines() (update Update) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()
	if battle.clock.Now().Before(battle.deadline) {
		update = battle.currentUpdate()
		return
	}

	switch battle.phase {
	case PhaseAwaitingActions, PhaseAwaitingReplacements, PhaseAwaitingPivot:
		battle.expireActions()
	case PhaseAwaitingPresentation:
		battle.advanceAfterPresentation()
	}

	update = battle.currentUpdate()
	return
}

// expireActions records a forfeit for each player who missed the shared deadline.
func (battle *Battle) expireActions() {
	var (
		missingPlayers   map[string]bool = make(map[string]bool)
		missingPlayerIDs []string
	)

	for _, request := range battle.requests {
		var submitted bool
		for _, action := range battle.actions {
			if action.RequestID == request.RequestID {
				submitted = true
				break
			}
		}

		if !submitted {
			if !missingPlayers[request.PlayerID] {
				missingPlayers[request.PlayerID] = true
				missingPlayerIDs = append(missingPlayerIDs, request.PlayerID)
			}
		}
	}

	var result TurnResult = TurnResult{Turn: battle.state.Turn}
	for _, playerID := range missingPlayerIDs {
		result.Events = append(result.Events, Event{Kind: EventTimeout, PlayerID: playerID})
		for _, player := range battle.state.Players {
			if player.ID == playerID {
				battle.forfeitedSides[player.SideID] = true
				for sideIndex := range battle.state.Sides {
					if battle.state.Sides[sideIndex].ID == player.SideID {
						battle.state.Sides[sideIndex].Forfeited = true
						break
					}
				}

				break
			}
		}
	}

	var remainingSides []Side
	for _, side := range battle.state.Sides {
		if !battle.forfeitedSides[side.ID] {
			remainingSides = append(remainingSides, side)
		}
	}

	if len(remainingSides) == 1 {
		result.WinnerSideID = remainingSides[0].ID
		if len(remainingSides[0].PlayerIDs) == 1 {
			result.WinnerID = remainingSides[0].PlayerIDs[0]
		}
	}

	if len(remainingSides) == 0 {
		result.Draw = true
	}
	result.Events = append(cloneEvents(battle.turnEvents), result.Events...)

	battle.phase = PhaseAwaitingPresentation
	battle.deadline = battle.clock.Now().Add(battle.presentationTimeLimit)
	result.Deadline = battle.deadline
	battle.result = &result
	battle.acknowledgements = make(map[string]bool, len(battle.activePlayerIDs()))
	battle.requests = nil
	battle.actions = nil
}

// advanceAfterPresentation either finishes the battle or starts the next action window.
func (battle *Battle) advanceAfterPresentation() {
	if battle.result != nil && (battle.result.WinnerSideID != "" || battle.result.WinnerID != "" || battle.result.Draw) {
		battle.phase = PhaseFinished
		battle.requests = nil
		return
	}
	battle.actions = nil
	battle.result = nil
	battle.acknowledgements = nil
	battle.continuationActions = nil
	battle.pivotActor = nil
	if battle.replacementInProgress {
		battle.replacementInProgress = false
		battle.startActionWindow(battle.clock.Now())
		return
	}

	battle.turnEvents = nil
	battle.state.Turn++
	if battle.startReplacementWindow(battle.clock.Now()) {
		return
	}

	battle.startActionWindow(battle.clock.Now())
}
