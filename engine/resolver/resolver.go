// Package resolver provides deterministic turn resolution for supported battle mechanics.
package resolver

import (
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/regulation"
)

// RandomSource supplies bounded random integers for battle outcomes.
type RandomSource interface {
	Intn(limit int) (value int)
}

// Resolver resolves supported actions using the selected battle rules.
type Resolver struct {
	mutex        sync.Mutex
	rules        *regulation.Regulation
	randomSource RandomSource
}

// New creates a resolver with a reproducible random stream for the supplied seed.
func New(rules *regulation.Regulation, seed int64) (resolver *Resolver) {
	resolver = NewWithRandomSource(rules, rand.New(rand.NewSource(seed)))
	return
}

// NewWithRandomSource creates a resolver using a caller supplied random stream.
func NewWithRandomSource(rules *regulation.Regulation, randomSource RandomSource) (resolver *Resolver) {
	if rules == nil {
		rules = regulation.Champions()
	}

	if randomSource == nil {
		randomSource = rand.New(rand.NewSource(time.Now().UnixNano()))
	}

	resolver = &Resolver{rules: rules, randomSource: randomSource}
	return
}

// Resolve applies actions in priority and effective-speed order, mutating a detached state copy.
func (resolver *Resolver) Resolve(state engine.StateSnapshot, actions []engine.PlayerAction) (resolution engine.Resolution, err error) {
	if resolver == nil {
		err = fmt.Errorf("resolver is nil")
		return
	}

	var ordered []orderedAction
	if ordered, err = resolver.orderActions(state, actions); err != nil {
		return
	}

	resolution.State = state
	for _, entry := range ordered {
		var actor *engine.Pokemon
		if actor, err = activePokemon(&resolution.State, entry.action.Actor); err != nil {
			return
		}

		if actor.HP <= 0 {
			resolution.Events = append(resolution.Events, eventFor(engine.EventMoveFailed, entry.action, nil, 0))
			continue
		}

		if entry.action.Action.Kind != engine.ActionUseMove {
			err = fmt.Errorf("resolver does not support action kind %q", entry.action.Action.Kind)
			return
		}

		var target engine.PokemonTarget
		if target, err = resolver.selectTarget(resolution.State, entry.action); err != nil {
			return
		}

		var move *moves.Move = entry.action.Action.Move
		if move == nil || move.Category == moves.CategoryStatus || move.BasePower <= 0 || move.Target != moves.TargetNormal {
			err = fmt.Errorf("resolver does not support this move")
			return
		}

		if actor.Species == nil {
			err = fmt.Errorf("acting Pokémon has no species")
			return
		}

		var defender *engine.Pokemon
		if defender, err = activePokemon(&resolution.State, target); err != nil {
			return
		}

		if defender.HP <= 0 {
			err = fmt.Errorf("target Pokémon has fainted")
			return
		}

		if defender.Species == nil {
			err = fmt.Errorf("target Pokémon has no species")
			return
		}

		if !move.AlwaysHits {
			if move.Accuracy < 1 || move.Accuracy > 100 {
				err = fmt.Errorf("move %q has unsupported accuracy %d", move.Name, move.Accuracy)
				return
			}

			if resolver.randomIntn(100) >= move.Accuracy {
				resolution.Events = append(resolution.Events, eventFor(engine.EventMoveMissed, entry.action, &target, 0))
				continue
			}
		}

		var (
			damage        int
			effectiveness float64
		)

		if damage, effectiveness, err = resolver.damage(*actor, *defender, move); err != nil {
			return
		}

		if effectiveness == 0 {
			resolution.Events = append(resolution.Events, eventFor(engine.EventMoveImmune, entry.action, &target, 0))
			continue
		}

		if damage > defender.HP {
			damage = defender.HP
		}

		defender.HP -= damage
		resolution.Events = append(resolution.Events, eventFor(engine.EventMoveUsed, entry.action, &target, damage))
		if defender.HP == 0 {
			resolution.Events = append(resolution.Events, eventFor(engine.EventPokemonFainted, entry.action, &target, 0))
		}
	}

	resolver.setWinner(&resolution)
	return
}

// randomIntn serializes access to a resolver's random source.
func (resolver *Resolver) randomIntn(limit int) (value int) {
	resolver.mutex.Lock()
	value = resolver.randomSource.Intn(limit)
	resolver.mutex.Unlock()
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
func (resolver *Resolver) orderActions(state engine.StateSnapshot, actions []engine.PlayerAction) (ordered []orderedAction, err error) {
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

		ordered = append(ordered, orderedAction{action: action, priority: action.Action.Move.Priority, speed: actor.Stats.Speed, tieBreak: resolver.randomIntn(1 << 30)})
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
