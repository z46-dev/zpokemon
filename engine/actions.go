package engine

import "fmt"

// Requests returns a copy of the simultaneous action requests for the current turn.
func (battle *Battle) requestsSnapshot() (requests []ActionRequest) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()

	if battle.phase == PhaseAwaitingActions || battle.phase == PhaseAwaitingReplacements || battle.phase == PhaseAwaitingPivot {
		requests = cloneRequests(battle.requests)
		for index := range requests {
			for playerIndex := range battle.state.Players {
				var player *Player = &battle.state.Players[playerIndex]
				if player.ID == requests[index].Actor.PlayerID && requests[index].Actor.TeamIndex >= 0 && requests[index].Actor.TeamIndex < len(player.Team) {
					var pokemon Pokemon = player.Team[requests[index].Actor.TeamIndex]
					requests[index].CanMegaEvolve = battle.regulation.MegaEvolutionEnabled() && canMegaEvolve(battle.state, requests[index].Actor, pokemon)
					requests[index].CanUseZMove = battle.regulation.ZMovesEnabled() && canUseAnyZMove(battle.state, requests[index].Actor, pokemon, requests[index].Moves)
					break
				}
			}
		}
	}

	return
}

// SubmitAction validates and stores one player's response to the current request.
func (battle *Battle) SubmitAction(response ActionResponse) (allReady bool, err error) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()

	if battle.phase != PhaseAwaitingActions && battle.phase != PhaseAwaitingReplacements && battle.phase != PhaseAwaitingPivot {
		err = fmt.Errorf("battle is not accepting actions")
		return
	}

	if !battle.clock.Now().Before(battle.deadline) {
		err = fmt.Errorf("action deadline has passed")
		return
	}

	if battle.phase == PhaseAwaitingPivot && battle.pivotActor != nil && response.PlayerID != battle.pivotActor.PlayerID {
		err = fmt.Errorf("only the pivoting player may choose a replacement")
		return
	}

	var request *ActionRequest
	for index := range battle.requests {
		if battle.requests[index].RequestID == response.RequestID && battle.requests[index].PlayerID == response.PlayerID {
			request = &battle.requests[index]
			break
		}
	}

	if request == nil {
		err = fmt.Errorf("action response does not match a current request")
		return
	}

	if battle.phase == PhaseAwaitingPivot && response.Action.Kind != ActionSwitch {
		err = fmt.Errorf("a pivoting PokÃ©mon must choose a replacement")
		return
	}

	for _, submitted := range battle.actions {
		if submitted.RequestID == response.RequestID {
			err = fmt.Errorf("request %d already has an action", response.RequestID)
			return
		}
	}

	if err = battle.validateAction(request.Actor, response.Action); err != nil {
		return
	}
	for _, submitted := range battle.actions {
		if submitted.Actor.SideID != request.Actor.SideID {
			continue
		}
		if response.Action.MegaEvolve && submitted.Action.MegaEvolve {
			err = fmt.Errorf("side %q already selected Mega Evolution this turn", request.Actor.SideID)
			return
		}
		if response.Action.UseZMove && submitted.Action.UseZMove {
			err = fmt.Errorf("side %q already selected a Z-Move this turn", request.Actor.SideID)
			return
		}
	}

	if response.Action.Kind == ActionSwitch {
		for _, submitted := range battle.actions {
			if submitted.PlayerID == response.PlayerID && submitted.Action.Kind == ActionSwitch && submitted.Action.SwitchTo == response.Action.SwitchTo {
				err = fmt.Errorf("player %q cannot switch two active Pokémon into the same team slot", response.PlayerID)
				return
			}
		}
	}

	battle.actions = append(battle.actions, PlayerAction{
		RequestID: response.RequestID, PlayerID: response.PlayerID, Actor: request.Actor, Action: cloneAction(response.Action),
	})

	if allReady = len(battle.actions) == len(battle.requests); allReady {
		battle.phase = PhaseResolving
	}

	return
}

// validateAction checks that a choice is available to the responding combatant.
func (battle *Battle) validateAction(actor PokemonTarget, action Action) (err error) {
	var player *Player
	for index := range battle.state.Players {
		if battle.state.Players[index].ID == actor.PlayerID && battle.state.Players[index].SideID == actor.SideID {
			player = &battle.state.Players[index]
			break
		}
	}

	if player == nil {
		err = fmt.Errorf("unknown acting Pokémon owner %q", actor.PlayerID)
		return
	}

	if !containsIndex(player.ActiveIndices, actor.TeamIndex) {
		err = fmt.Errorf("acting Pokémon is not active")
		return
	}

	var active *Pokemon = &player.Team[actor.TeamIndex]
	if active.HP <= 0 && action.Kind != ActionSwitch {
		err = fmt.Errorf("a fainted Pokémon must switch out")
		return
	}

	switch action.Kind {
	case ActionUseMove:
		if action.MegaEvolve && !battle.regulation.MegaEvolutionEnabled() {
			err = fmt.Errorf("Mega Evolution is disabled by regulation")
			return
		}

		if action.MegaEvolve && !canMegaEvolve(battle.state, actor, *active) {
			err = fmt.Errorf("acting Pokémon cannot Mega Evolve")
			return
		}

		if action.UseZMove && (!battle.regulation.ZMovesEnabled() || !CanUseZMove(battle.state, actor, *active, action.Move)) {
			err = fmt.Errorf("acting Pokémon cannot use that Z-Move")
			return
		}

		if action.Move == nil {
			err = fmt.Errorf("move action requires a move")
			return
		}

		var canUse bool
		for _, move := range availableMoves(*active) {
			if move == action.Move {
				canUse = true
				break
			}
		}

		if !canUse {
			err = fmt.Errorf("move %q is not currently available", action.Move.Name)
			return
		}

		if action.Target != nil && !battle.validTarget(*action.Target) {
			err = fmt.Errorf("move target is not an active battle Pokémon")
			return
		}
	case ActionSwitch:
		if active.HP > 0 && active.PartialTrapTurns > 0 {
			err = fmt.Errorf("acting Pokémon is trapped and cannot switch")
			return
		}

		if active.HP > 0 && active.Ingrained {
			err = fmt.Errorf("acting Pokémon is rooted and cannot switch")
			return
		}
		if active.HP > 0 && active.Volatile.OctolockSource != (PokemonTarget{}) {
			err = fmt.Errorf("acting PokÃ©mon is trapped by Octolock and cannot switch")
			return
		}

		if active.HP > 0 && active.Volatile.NoRetreat {
			err = fmt.Errorf("acting Pokémon used No Retreat and cannot switch")
			return
		}

		if action.SwitchTo < 0 || action.SwitchTo >= len(player.Team) || containsIndex(player.ActiveIndices, action.SwitchTo) {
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
		if player.ID == target.PlayerID && (target.SideID == "" || player.SideID == target.SideID) && !battle.forfeitedSides[player.SideID] && target.TeamIndex >= 0 && target.TeamIndex < len(player.Team) {
			valid = containsIndex(player.ActiveIndices, target.TeamIndex) && player.Team[target.TeamIndex].HP > 0
			return
		}
	}

	return
}

// PendingActions returns validated choices in player order when a turn is ready to resolve.
func (battle *Battle) pendingActions() (actions []PlayerAction, err error) {
	battle.mutex.Lock()
	defer battle.mutex.Unlock()

	if battle.phase != PhaseResolving {
		err = fmt.Errorf("turn is not ready to resolve")
		return
	}

	actions = make([]PlayerAction, 0, len(battle.actions))
	for _, request := range battle.requests {
		for _, action := range battle.actions {
			if action.RequestID == request.RequestID {
				actions = append(actions, clonePlayerAction(action))
				break
			}
		}
	}

	return
}
