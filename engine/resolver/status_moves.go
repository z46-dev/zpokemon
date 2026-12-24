package resolver

import (
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// applyStatusMove applies a move's generated status, stage, healing, and volatile effects.
func (resolver *Resolver) applyStatusMove(state *engine.StateSnapshot, action engine.PlayerAction, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	var (
		actor    *engine.Pokemon
		defender *engine.Pokemon
		move     *moves.Move = action.Action.Move
	)

	if actor, err = activePokemon(state, action.Actor); err != nil {
		return
	}

	if defender, err = activePokemon(state, target); err != nil {
		return
	}

	if move.Effects.SelfFaint {
		if !hasLivingReplacement(state, action.Actor) {
			*events = append(*events, eventFor(engine.EventMoveFailed, action, &target, 0))
			return
		}

		*events = append(*events, eventFor(engine.EventMoveUsed, action, &target, 0))
		actor.Volatile.LunarDance = move.Effects.RestoreAllPP
		actor.HP = 0
		*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &action.Actor})
		return
	}

	if move.ID == moves.ByID.Curse.ID {
		if speciesHasType(actor, types.Ghost) {
			if actor.HP <= actor.MaxHP/2 {
				*events = append(*events, eventFor(engine.EventMoveFailed, action, &target, 0))
				return
			}

			actor.HP -= actor.MaxHP / 2
			if _, err = resolver.applyVolatileStatus(state, defender, target, moves.VolatileCurse, action, events); err != nil {
				return
			}
		} else {
			if applied := applyStatStages(actor, moves.StatStages{Attack: 1, Defense: 1, Speed: -1}); applied != (moves.StatStages{}) {
				*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &action.Actor, Stages: applied})
			}
		}

		*events = append(*events, eventFor(engine.EventMoveUsed, action, &target, 0))
		return
	}

	if move == moves.ByID.Swallow {
		var stockpile int = int(actor.Volatile.Stockpile)
		if stockpile == 0 {
			*events = append(*events, eventFor(engine.EventMoveFailed, action, &target, 0))
			return
		}

		if actor.Volatile.HealBlockTurns == 0 && healPokemon(actor, moves.EffectRatio{Numerator: stockpile, Denominator: 4}) > 0 {
			*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: action.Actor, Move: move, Target: &action.Actor})
		}

		actor.Volatile.Stockpile = 0
		if applied := applyStatStages(actor, moves.StatStages{Defense: -stockpile, SpecialDefense: -stockpile}); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &action.Actor, Stages: applied})
		}

		*events = append(*events, eventFor(engine.EventMoveUsed, action, &target, 0))
		return
	}

	if defender.SubstituteHP > 0 && target != action.Actor && !moveBypassesSubstitute(actor, move) {
		*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
		return
	}

	var (
		changed, applied bool
		appliedStats     moves.StatStages
		statusErr        error
	)

	var blocked bool
	if appliedStats, blocked = applyTargetStatStages(state, target, defender, actor, move.Effects.Boosts); appliedStats != (moves.StatStages{}) {
		changed = true
		*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &target, Stages: appliedStats})
	}

	if blocked {
		changed = true
		*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
	}

	applyStatDropReaction(defender, actor, target, action.Actor, move, appliedStats, events)

	if applied, statusErr = resolver.applyMajorStatus(state, defender, target, move.Effects.Status, move.Type, action, events); statusErr != nil {
		err = statusErr
		return
	} else if applied {
		changed = true
	}

	if move.Effects.VolatileStatus != "" {
		if applied, volatileErr := resolver.applyVolatileStatus(state, defender, target, move.Effects.VolatileStatus, action, events); volatileErr != nil {
			err = volatileErr
			return
		} else if applied {
			changed = true
		}
	}

	if move.Effects.SelfStatus != "" {
		if applied, statusErr := resolver.applyMajorStatus(state, actor, action.Actor, move.Effects.SelfStatus, move.Type, action, events); statusErr != nil {
			err = statusErr
			return
		} else if applied {
			changed = true
		}
	}

	if move.Effects.SelfVolatile != "" {
		if applied, volatileErr := resolver.applyVolatileStatus(state, actor, action.Actor, move.Effects.SelfVolatile, action, events); volatileErr != nil {
			err = volatileErr
			return
		} else if applied {
			changed = true
		}
	}

	if move.Effects.SelfBoosts != (moves.StatStages{}) {
		if appliedStats = applyStatStages(actor, move.Effects.SelfBoosts); appliedStats != (moves.StatStages{}) {
			changed = true
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &action.Actor, Stages: appliedStats})
		}
	}

	if move.Effects.Heal != (moves.EffectRatio{}) {
		if actor.Volatile.HealBlockTurns == 0 && healPokemon(actor, move.Effects.Heal) > 0 {
			changed = true
			*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: action.Actor, Move: move, Target: &action.Actor})
		}
	}

	if actor.Volatile.HealBlockTurns > 0 && move.Effects.Heal != (moves.EffectRatio{}) {
		changed = true
	}

	if move.Effects.PPDrain > 0 {
		if defender.LastMove == nil {
			*events = append(*events, eventFor(engine.EventMoveFailed, action, &target, 0))
			return
		}

		var (
			targetMovePP engine.MovePP
			found        bool
		)

		if targetMovePP, found = defender.MovePPFor(defender.LastMove); !found || targetMovePP.Current == 0 {
			*events = append(*events, eventFor(engine.EventMoveFailed, action, &target, 0))
			return
		}

		if err = drainMovePP(defender, target, action.Actor, defender.LastMove, move.Effects.PPDrain, events); err != nil {
			return
		}

		changed = true
	}

	if !changed {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, &target, 0))
		return
	}

	*events = append(*events, eventFor(engine.EventMoveUsed, action, &target, 0))
	return
}
