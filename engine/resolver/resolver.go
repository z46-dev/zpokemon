// Package resolver resolves supported battle mechanics with injectable randomness.
package resolver

import (
	"fmt"
	"slices"
	"sort"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// Resolve applies actions in priority and effective-speed order, mutating a detached state copy.
func (resolver *Resolver) Resolve(state engine.StateSnapshot, actions []engine.PlayerAction) (resolution engine.Resolution, err error) {
	if resolver == nil {
		err = fmt.Errorf("resolver is nil")
		return
	}

	resolution.State = state
	if !resolution.State.Field.Initialized {
		if resolution.State, err = resolver.Initialize(resolution.State); err != nil {
			return
		}
	}

	resetTurnConditions(&resolution.State)

	var (
		switchedOut map[engine.PokemonTarget]engine.PokemonTarget = make(map[engine.PokemonTarget]engine.PokemonTarget)
		moveActions []engine.PlayerAction
	)

	if err = applySwitches(&resolution.State, actions, switchedOut, &resolution.Events); err != nil {
		return
	}

	for _, action := range actions {
		if action.Action.Kind == engine.ActionUseMove {
			if action.Action.Target != nil {
				if replacement, wasSwitched := switchedOut[*action.Action.Target]; wasSwitched {
					action.Action.Target = &replacement
				}
			}

			moveActions = append(moveActions, action)
		}
	}

	var ordered []orderedAction
	if ordered, err = resolver.orderActions(resolution.State, moveActions, &resolution.Events); err != nil {
		return
	}

	var moveActionsOrdered []engine.PlayerAction = make([]engine.PlayerAction, len(ordered))
	for index, entry := range ordered {
		moveActionsOrdered[index] = entry.action
	}
	if resolution.PendingPivot, resolution.RemainingActions, err = resolver.resolveRemaining(&resolution.State, moveActionsOrdered, &resolution.Events); err != nil {
		return
	}
	if resolution.PendingPivot == nil {
		if err = resolver.finishTurn(&resolution); err != nil {
			return
		}
	}

	return
}

// Resume applies a pivot switch choice, then continues the ordered actions left in the turn.
func (resolver *Resolver) Resume(state engine.StateSnapshot, switchAction engine.PlayerAction, actions []engine.PlayerAction) (resolution engine.Resolution, err error) {
	resolution.State = state
	var switchedOut map[engine.PokemonTarget]engine.PokemonTarget = make(map[engine.PokemonTarget]engine.PokemonTarget, 1)
	if err = applySwitches(&resolution.State, []engine.PlayerAction{switchAction}, switchedOut, &resolution.Events); err != nil {
		return
	}
	for index := range actions {
		if actions[index].Action.Target != nil {
			if replacement, wasSwitched := switchedOut[*actions[index].Action.Target]; wasSwitched {
				actions[index].Action.Target = &replacement
			}
		}
	}
	if resolution.PendingPivot, resolution.RemainingActions, err = resolver.resolveRemaining(&resolution.State, actions, &resolution.Events); err != nil {
		return
	}
	if resolution.PendingPivot == nil {
		if err = resolver.finishTurn(&resolution); err != nil {
			return
		}
	}

	return
}

// ResolveReplacements applies forced switches without processing a battle turn.
func (resolver *Resolver) ResolveReplacements(state engine.StateSnapshot, actions []engine.PlayerAction) (resolution engine.Resolution, err error) {
	resolution.State = state
	if err = applySwitches(&resolution.State, actions, make(map[engine.PokemonTarget]engine.PokemonTarget), &resolution.Events); err != nil {
		return
	}

	return
}

// ResolveActions processes one normal action window following replacement choices.
func (resolver *Resolver) ResolveActions(state engine.StateSnapshot, actions []engine.PlayerAction) (resolution engine.Resolution, err error) {
	return resolver.Resolve(state, actions)
}

// resolveRemaining processes actions in their established turn order until completion or another pivot.
func (resolver *Resolver) resolveRemaining(state *engine.StateSnapshot, actions []engine.PlayerAction, events *[]engine.Event) (pendingPivot *engine.PokemonTarget, remaining []engine.PlayerAction, err error) {
	for index, action := range actions {
		var pivot bool
		if pivot, err = resolver.resolveMove(state, action, events); err != nil {
			return
		}
		if pivot {
			var actor engine.PokemonTarget = action.Actor
			pendingPivot = &actor
			remaining = append(remaining, actions[index+1:]...)
			return
		}
	}
	return
}

// finishTurn clears one-turn conditions, resolves residual effects, and determines the winner.
func (resolver *Resolver) finishTurn(resolution *engine.Resolution) (err error) {
	clearFlinch(&resolution.State)
	applyResidualDamage(&resolution.State, &resolution.Events)
	advanceFieldTimers(&resolution.State, &resolution.Events)

	if err = resolver.tickVolatileStatuses(&resolution.State, &resolution.Events); err != nil {
		return
	}

	resolver.setWinner(resolution)
	return
}

// eventFor creates a presentation event linked to the acting and targeted combatants.
func eventFor(kind engine.EventKind, action engine.PlayerAction, target *engine.PokemonTarget, amount int) (event engine.Event) {
	event = engine.Event{Kind: kind, PlayerID: action.PlayerID, PokemonIndex: action.Actor.TeamIndex, Actor: action.Actor, Move: action.Action.Move, Target: target, Amount: amount}
	return
}

// setWinner records the only side with living combatants, or a draw if none remain.
func (resolver *Resolver) setWinner(resolution *engine.Resolution) {
	var livingSides []string
	for _, side := range resolution.State.Sides {
		if side.Forfeited || !sideHasLivingPokemon(resolution.State, side.ID) {
			continue
		}

		livingSides = append(livingSides, side.ID)
	}

	switch len(livingSides) {
	case 0:
		resolution.Draw = true
	case 1:
		resolution.WinnerSideID = livingSides[0]
		for _, player := range resolution.State.Players {
			if player.SideID == livingSides[0] {
				resolution.WinnerID = player.ID
				break
			}
		}
	}
}

// sideHasLivingPokemon reports whether any participant on a side retains a living team member.
func sideHasLivingPokemon(state engine.StateSnapshot, sideID string) (living bool) {
	for _, player := range state.Players {
		if player.SideID != sideID {
			continue
		}

		for _, pokemon := range player.Team {
			if pokemon.HP > 0 {
				living = true
				return
			}
		}
	}

	return
}

// activePokemon locates a team member and verifies that it is currently active.
func activePokemon(state *engine.StateSnapshot, target engine.PokemonTarget) (pokemon *engine.Pokemon, err error) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.ID != target.PlayerID || player.SideID != target.SideID {
			continue
		}

		if target.TeamIndex < 0 || target.TeamIndex >= len(player.Team) {
			err = fmt.Errorf("team index %d is invalid for player %q", target.TeamIndex, target.PlayerID)
			return
		}

		if slices.Contains(player.ActiveIndices, target.TeamIndex) {
			pokemon = &player.Team[target.TeamIndex]
			return
		}

		err = fmt.Errorf("target team index %d is not active for player %q", target.TeamIndex, target.PlayerID)
		return
	}

	err = fmt.Errorf("unknown combatant %q", target.PlayerID)
	return
}

// orderedAction carries precomputed sort keys so random tie breaks remain deterministic.
type orderedAction struct {
	action   engine.PlayerAction
	priority int
	speed    int
	tieBreak int
}

// orderActions validates actors and sorts actions by priority, speed, then a random tie break.
func (resolver *Resolver) orderActions(state engine.StateSnapshot, actions []engine.PlayerAction, events *[]engine.Event) (ordered []orderedAction, err error) {
	ordered = make([]orderedAction, 0, len(actions))
	for _, action := range actions {
		actor, actorErr := activePokemon(&state, action.Actor)
		if actorErr != nil {
			err = actorErr
			return
		}

		if action.Action.Kind != engine.ActionUseMove || action.Action.Move == nil {
			err = fmt.Errorf("resolver requires a move action")
			return
		}

		var tieBreak int
		if tieBreak, err = resolver.randomIntn(1 << 30); err != nil {
			return
		}

		var priority int = effectivePriority(action, *actor)
		if actor.Item == items.ByID.Custapberry && actor.HP*4 <= actor.MaxHP && !itemSuppressed(actor) {
			priority++
			var consumed *items.Item = actor.Item
			actor.Item = nil
			*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: action.Actor, Target: &action.Actor, Item: consumed})
		}
		ordered = append(ordered, orderedAction{action: action, priority: priority, speed: effectiveSpeedInField(*actor, state.Field), tieBreak: tieBreak})
	}

	sort.SliceStable(ordered, func(first, second int) bool {
		if ordered[first].priority != ordered[second].priority {
			return ordered[first].priority > ordered[second].priority
		}

		if ordered[first].speed != ordered[second].speed {
			return ordered[first].speed > ordered[second].speed
		}

		return ordered[first].tieBreak < ordered[second].tieBreak
	})

	return
}

// effectivePriority applies ability-based priority to a move's catalog priority.
func effectivePriority(action engine.PlayerAction, actor engine.Pokemon) (priority int) {
	priority = action.Action.Move.Priority
	if abilitySuppressed(&actor) {
		return
	}

	if actor.Ability == abilities.ByID.Prankster && action.Action.Move.Category == moves.CategoryStatus {
		priority++
	}

	if actor.Ability == abilities.ByID.Galewings && action.Action.Move.Type == types.Flying && actor.HP == actor.MaxHP {
		priority++
	}

	if actor.Ability == abilities.ByID.Triage && (action.Action.Move.Effects.Heal.Numerator > 0 || action.Action.Move.Effects.Drain.Numerator > 0) {
		priority += 3
	}

	return
}
