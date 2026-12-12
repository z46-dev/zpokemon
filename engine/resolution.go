package engine

import "fmt"

// resolveSwitchActionsOnly applies a replacement window without invoking turn mechanics.
func resolveSwitchActionsOnly(state StateSnapshot, actions []PlayerAction) (resolution Resolution, err error) {
	resolution.State = state
	for _, action := range actions {
		if action.Action.Kind != ActionSwitch {
			err = fmt.Errorf("replacement action must switch a fainted combatant")
			return
		}

		var player *Player
		for playerIndex := range resolution.State.Players {
			if resolution.State.Players[playerIndex].ID == action.PlayerID && resolution.State.Players[playerIndex].SideID == action.Actor.SideID {
				player = &resolution.State.Players[playerIndex]
				break
			}
		}

		var activeSlot int = -1
		if player != nil {
			for slotIndex, teamIndex := range player.ActiveIndices {
				if teamIndex == action.Actor.TeamIndex {
					activeSlot = slotIndex
					break
				}
			}
		}

		if player == nil || activeSlot < 0 || action.Actor.TeamIndex < 0 || action.Actor.TeamIndex >= len(player.Team) || player.Team[action.Actor.TeamIndex].HP > 0 || action.Action.SwitchTo < 0 || action.Action.SwitchTo >= len(player.Team) || player.Team[action.Action.SwitchTo].HP <= 0 || containsIndex(player.ActiveIndices, action.Action.SwitchTo) {
			err = fmt.Errorf("replacement action has an unavailable combatant")
			return
		}

		player.ActiveIndices[activeSlot] = action.Action.SwitchTo
		var incoming PokemonTarget = PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: action.Action.SwitchTo}
		resolution.Events = append(resolution.Events, Event{Kind: EventPokemonSwitched, PlayerID: player.ID, Actor: action.Actor, Target: &incoming})
	}

	return
}

// ResolveTurn runs the configured rule resolver and commits its returned state.
func (battle *Battle) resolveTurn() (result TurnResult, err error) {
	battle.mutex.Lock()
	if battle.phase != PhaseResolving || battle.resolutionInFlight {
		battle.mutex.Unlock()
		err = fmt.Errorf("turn is not ready to resolve")
		return
	}

	battle.resolutionInFlight = true

	var (
		turn         uint64        = battle.state.Turn
		state        StateSnapshot = cloneState(battle.state)
		actions      []PlayerAction
		switchAction PlayerAction
		continuing   bool = battle.pivotActor != nil
		replacements bool = battle.replacementInProgress
		resolution   Resolution
	)

	if continuing {
		if len(battle.actions) != 1 {
			battle.resolutionInFlight = false
			battle.mutex.Unlock()
			err = fmt.Errorf("pivot resolution requires one replacement action")
			return
		}
		switchAction = clonePlayerAction(battle.actions[0])
		actions = clonePlayerActions(battle.continuationActions)
	} else {
		for _, request := range battle.requests {
			for _, action := range battle.actions {
				if action.RequestID == request.RequestID {
					actions = append(actions, clonePlayerAction(action))
					break
				}
			}
		}
	}

	battle.mutex.Unlock()

	if replacements {
		if replacementResolver, supportsReplacements := battle.resolver.(ReplacementResolver); supportsReplacements {
			resolution, err = replacementResolver.ResolveReplacements(state, actions)
		} else {
			resolution, err = resolveSwitchActionsOnly(state, actions)
		}
	} else if continuing {
		if resumer, supportsResume := battle.resolver.(TurnResumer); supportsResume {
			resolution, err = resumer.Resume(state, switchAction, actions)
		} else {
			err = fmt.Errorf("turn resolver cannot resume a pivoted turn")
		}
	} else if actionResolver, supportsActions := battle.resolver.(ActionResolver); supportsActions {
		resolution, err = actionResolver.ResolveActions(state, actions)
	} else {
		resolution, err = battle.resolver.Resolve(state, actions)
	}

	if err != nil {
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

	if err = normalizeWinnerSide(battle.state, &resolution); err != nil {
		return
	}

	if err = validateResolution(battle.state, resolution); err != nil {
		return
	}

	resolution.State.Turn = turn
	battle.state = cloneState(resolution.State)
	battle.turnEvents = append(battle.turnEvents, cloneEvents(resolution.Events)...)
	if resolution.PendingPivot != nil {
		if !battle.startPivotWindow(*resolution.PendingPivot, resolution.RemainingActions, battle.clock.Now()) {
			err = fmt.Errorf("resolver requested a pivot without an available replacement")
			return
		}
		result = TurnResult{Turn: turn, Events: cloneEvents(battle.turnEvents), Deadline: battle.deadline}
		battle.result = &result
		return
	}

	battle.phase = PhaseAwaitingPresentation
	battle.deadline = battle.clock.Now().Add(battle.presentationTimeLimit)
	battle.acknowledgements = make(map[string]bool, len(battle.activePlayerIDs()))
	result = TurnResult{
		Turn:         turn,
		Events:       cloneEvents(battle.turnEvents),
		WinnerSideID: resolution.WinnerSideID,
		WinnerID:     resolution.WinnerID,
		Draw:         resolution.Draw,
		Deadline:     battle.deadline,
	}

	battle.continuationActions = nil
	battle.pivotActor = nil
	battle.requests = nil
	battle.actions = nil
	battle.result = &result
	return
}

// ResolveTurn resolves the committed choices without returning hidden battle state.
func (battle *Battle) ResolveTurn() (err error) {
	_, err = battle.resolveTurn()
	return
}

// validateResolution ensures a resolver cannot change the battle's participant or team shape.
func validateResolution(current StateSnapshot, resolution Resolution) (err error) {
	if len(resolution.State.Sides) != len(current.Sides) {
		err = fmt.Errorf("resolver changed the number of sides")
		return
	}

	if len(resolution.State.Players) != len(current.Players) {
		err = fmt.Errorf("resolver changed the number of players")
		return
	}

	if resolution.Draw && (resolution.WinnerSideID != "" || resolution.WinnerID != "") {
		err = fmt.Errorf("resolution cannot have both a winner and a draw")
		return
	}

	if resolution.WinnerSideID != "" {
		var winnerFound bool
		for _, side := range current.Sides {
			if side.ID == resolution.WinnerSideID && !side.Forfeited {
				winnerFound = true
				break
			}
		}

		if !winnerFound {
			err = fmt.Errorf("resolver selected an unknown winner side %q", resolution.WinnerSideID)
			return
		}
	}

	if resolution.WinnerID != "" {
		var winnerFound bool
		for _, player := range current.Players {
			if player.ID == resolution.WinnerID && !isSideForfeited(current.Sides, player.SideID) && (resolution.WinnerSideID == "" || player.SideID == resolution.WinnerSideID) {
				winnerFound = true
				break
			}
		}

		if !winnerFound {
			err = fmt.Errorf("resolver selected an unknown winner participant %q", resolution.WinnerID)
			return
		}
	}

	for index, side := range current.Sides {
		var updated Side = resolution.State.Sides[index]
		if updated.ID != side.ID || updated.ActiveSlots != side.ActiveSlots || updated.Forfeited != side.Forfeited || !sameStrings(updated.PlayerIDs, side.PlayerIDs) {
			err = fmt.Errorf("resolver changed side identity or format at slot %d", index)
			return
		}
	}

	for index, player := range current.Players {
		var updated Player = resolution.State.Players[index]
		if updated.ID != player.ID || updated.SideID != player.SideID || len(updated.Team) != len(player.Team) || len(updated.ActiveIndices) != len(player.ActiveIndices) {
			err = fmt.Errorf("resolver changed player or team identity at slot %d", index)
			return
		}

		var activeIndices map[int]bool = make(map[int]bool, len(updated.ActiveIndices))
		for _, activeIndex := range updated.ActiveIndices {
			if activeIndex < 0 || activeIndex >= len(updated.Team) || activeIndices[activeIndex] {
				err = fmt.Errorf("resolver returned invalid active team slots for player %q", updated.ID)
				return
			}

			activeIndices[activeIndex] = true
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

// isSideForfeited reports whether the named side has already forfeited.
func isSideForfeited(sides []Side, sideID string) (forfeited bool) {
	for _, side := range sides {
		if side.ID == sideID {
			forfeited = side.Forfeited
			return
		}
	}

	return
}

// normalizeWinnerSide maps the legacy winner participant ID to its side.
func normalizeWinnerSide(state StateSnapshot, resolution *Resolution) (err error) {
	if resolution.WinnerID == "" || resolution.WinnerSideID != "" {
		return
	}

	for _, player := range state.Players {
		if player.ID == resolution.WinnerID {
			resolution.WinnerSideID = player.SideID
			return
		}
	}

	err = fmt.Errorf("resolver selected an unknown winner participant %q", resolution.WinnerID)
	return
}

// sameStrings reports whether two ordered participant ID lists match.
func sameStrings(first, second []string) (same bool) {
	if len(first) != len(second) {
		return
	}

	for index := range first {
		if first[index] != second[index] {
			return
		}
	}

	same = true
	return
}
