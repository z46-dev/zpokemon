package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// applyZMove consumes the side's Z-Move use and builds the selected powered move.
func (resolver *Resolver) applyZMove(state *engine.StateSnapshot, actor *engine.Pokemon, target engine.PokemonTarget, move *moves.Move, events *[]engine.Event) (powered *moves.Move, err error) {
	if !resolver.rules.ZMovesEnabled() || !engine.CanUseZMove(*state, target, *actor, move) {
		err = fmt.Errorf("actor cannot use the selected Z-Move")
		return
	}

	var sideIndex int = -1
	for index := range state.Sides {
		if state.Sides[index].ID == target.SideID {
			sideIndex = index
			break
		}
	}

	if sideIndex < 0 || state.Sides[sideIndex].ZMoveUsed {
		err = fmt.Errorf("side has already used a Z-Move")
		return
	}

	var poweredMove moves.Move = *move
	if move.Category == moves.CategoryStatus {
		poweredMove.Name = "Z-" + move.Name
	} else if actor.Item.ZMove != nil {
		poweredMove.Name = actor.Item.ZMove.Name
		poweredMove.BasePower = actor.Item.ZMove.BasePower
		poweredMove.Effects = actor.Item.ZMove.Effects
		poweredMove.AlwaysHits = true
	} else {
		poweredMove.Name = engine.ZMoveForType(actor.Item.ZMoveType).Name
		if move.Effects.ZMoveBasePower > 0 {
			poweredMove.BasePower = move.Effects.ZMoveBasePower
		} else {
			poweredMove.BasePower = zMoveBasePower(move.BasePower)
		}
		poweredMove.AlwaysHits = true
	}

	poweredMove.Flags = move.Flags
	state.Sides[sideIndex].ZMoveUsed = true
	powered = &poweredMove
	*events = append(*events, engine.Event{Kind: engine.EventZMoveUsed, Actor: target, Target: &target})
	return
}

// applyZMoveStatus resolves the primary extra effect attached to a powered status move.
func (resolver *Resolver) applyZMoveStatus(actor *engine.Pokemon, action engine.PlayerAction, events *[]engine.Event) {
	var move *moves.Move = action.Action.Move
	if move.Effects.ZMoveBoosts != (moves.StatStages{}) {
		if applied := applyStatStages(actor, move.Effects.ZMoveBoosts); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Target: &action.Actor, Stages: applied})
		}
	}

	switch move.Effects.ZMoveEffect {
	case moves.ZMoveEffectClearNegativeBoost:
		resolver.clearNegativeBoosts(actor, action.Actor, events)
	case moves.ZMoveEffectHeal:
		if healPokemonAmount(actor, actor.MaxHP) > 0 {
			*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: action.Actor, Target: &action.Actor, Move: move})
		}
	case moves.ZMoveEffectCriticalBoost:
		actor.Volatile.FocusEnergy = true
	case moves.ZMoveEffectCurse:
		if applied := applyStatStages(actor, moves.StatStages{Attack: 1}); applied.Attack != 0 {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Target: &action.Actor, Stages: applied})
		}
	case moves.ZMoveEffectHealReplacement:
		actor.Volatile.ZMoveHealReplacement = true
	case moves.ZMoveEffectRedirect:
		actor.Volatile.FollowMe = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Target: &action.Actor, Volatile: moves.VolatileFollowme, VolatileActive: true})
	case "":
		if applied := applyStatStages(actor, moves.StatStages{Attack: 1}); applied.Attack != 0 {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Target: &action.Actor, Stages: applied})
		}
	}
}

// clearNegativeBoosts removes negative stat stages and reports the changed stages.
func (resolver *Resolver) clearNegativeBoosts(actor *engine.Pokemon, target engine.PokemonTarget, events *[]engine.Event) {
	var applied moves.StatStages
	if actor.Stages.Attack < 0 {
		applied.Attack = -actor.Stages.Attack
	}

	if actor.Stages.Defense < 0 {
		applied.Defense = -actor.Stages.Defense
	}

	if actor.Stages.SpecialAttack < 0 {
		applied.SpecialAttack = -actor.Stages.SpecialAttack
	}

	if actor.Stages.SpecialDefense < 0 {
		applied.SpecialDefense = -actor.Stages.SpecialDefense
	}

	if actor.Stages.Speed < 0 {
		applied.Speed = -actor.Stages.Speed
	}

	if actor.Stages.Accuracy < 0 {
		applied.Accuracy = -actor.Stages.Accuracy
	}

	if actor.Stages.Evasion < 0 {
		applied.Evasion = -actor.Stages.Evasion
	}

	if applied == (moves.StatStages{}) {
		return
	}

	actor.Stages.Attack += applied.Attack
	actor.Stages.Defense += applied.Defense
	actor.Stages.SpecialAttack += applied.SpecialAttack
	actor.Stages.SpecialDefense += applied.SpecialDefense
	actor.Stages.Speed += applied.Speed
	actor.Stages.Accuracy += applied.Accuracy
	actor.Stages.Evasion += applied.Evasion
	*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: target, Target: &target, Stages: applied})
}

// zMoveBasePower maps a source move's power to its universal type-crystal power.
func zMoveBasePower(basePower int) (power int) {
	switch {
	case basePower <= 55:
		power = 100
	case basePower <= 65:
		power = 120
	case basePower <= 75:
		power = 140
	case basePower <= 85:
		power = 160
	case basePower <= 95:
		power = 175
	case basePower <= 100:
		power = 180
	case basePower <= 110:
		power = 185
	case basePower <= 120:
		power = 190
	case basePower <= 130:
		power = 195
	default:
		power = 200
	}

	return
}
