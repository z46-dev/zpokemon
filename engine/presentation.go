package engine

import "fmt"

// AcknowledgePresentation records that a player is ready to see the next turn.
func (battle *Battle) AcknowledgePresentation(playerID string, turn uint64) (update Update, err error) {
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
	if len(battle.acknowledgements) == len(battle.state.Players) {
		battle.advanceAfterPresentation()
	}

	update = battle.currentUpdate()
	return
}

// AdvanceDeadlines applies expired action or presentation deadlines without background goroutines.
func (battle *Battle) AdvanceDeadlines() (update Update) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()
	if battle.clock.Now().Before(battle.deadline) {
		update = battle.currentUpdate()
		return
	}

	switch battle.phase {
	case PhaseAwaitingActions:
		battle.expireActions()
	case PhaseAwaitingPresentation:
		battle.advanceAfterPresentation()
	}

	update = battle.currentUpdate()
	return
}

// expireActions records a forfeit for each player who missed the shared deadline.
func (battle *Battle) expireActions() {
	var missing []string
	for _, player := range battle.state.Players {
		var submitted bool
		for _, action := range battle.actions {
			if action.PlayerID == player.ID {
				submitted = true
				break
			}
		}

		if !submitted {
			missing = append(missing, player.ID)
		}
	}

	var result TurnResult = TurnResult{Turn: battle.state.Turn}
	for _, playerID := range missing {
		result.Events = append(result.Events, Event{Kind: EventTimeout, PlayerID: playerID})
	}

	if len(missing) == 1 {
		for _, player := range battle.state.Players {
			if player.ID != missing[0] {
				result.WinnerID = player.ID
				break
			}
		}
	}

	if len(missing) == len(battle.state.Players) {
		result.Draw = true
	}

	battle.phase = PhaseAwaitingPresentation
	battle.deadline = battle.clock.Now().Add(battle.presentationTimeLimit)
	result.Deadline = battle.deadline
	battle.result = &result
	battle.acknowledgements = make(map[string]bool, len(battle.state.Players))
}

// advanceAfterPresentation either finishes the battle or starts the next action window.
func (battle *Battle) advanceAfterPresentation() {
	if battle.result != nil && (battle.result.WinnerID != "" || battle.result.Draw) {
		battle.phase = PhaseFinished
		battle.requests = nil
		return
	}

	battle.state.Turn++
	battle.actions = nil
	battle.result = nil
	battle.acknowledgements = nil
	battle.startActionWindow(battle.clock.Now())
}
