package resolver

import (
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// applyDamagingEffects applies self boosts and chance-based move effects after a hit.
func (resolver *Resolver) applyDamagingEffects(state *engine.StateSnapshot, actor, defender *engine.Pokemon, action engine.PlayerAction, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	var move *moves.Move = action.Action.Move
	if defender.HP > 0 && (defender.SubstituteHP == 0 || move.Flags.Has(moves.FlagBypassSub)) {
		var applied moves.StatStages
		if applied = applyStatStages(defender, move.Effects.Boosts); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &target, Stages: applied})
		}

		if _, err = resolver.applyMajorStatus(state, defender, target, move.Effects.Status, move.Type, action, events); err != nil {
			return
		}

		if move.Effects.VolatileStatus != "" {
			if _, err = resolver.applyVolatileStatus(state, defender, target, move.Effects.VolatileStatus, action, events); err != nil {
				return
			}
		}
	}

	if move.Effects.SelfStatus != "" {
		if _, err = resolver.applyMajorStatus(state, actor, action.Actor, move.Effects.SelfStatus, move.Type, action, events); err != nil {
			return
		}
	}

	if move.Effects.SelfVolatile != "" {
		if _, err = resolver.applyVolatileStatus(state, actor, action.Actor, move.Effects.SelfVolatile, action, events); err != nil {
			return
		}
	}

	var applied moves.StatStages
	if applied = applyStatStages(actor, move.Effects.SelfBoosts); applied != (moves.StatStages{}) {
		*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &action.Actor, Stages: applied})
	}

	for _, secondary := range move.Effects.Secondaries {
		var roll int
		if secondary.Chance < 100 {
			if roll, err = resolver.randomIntn(100); err != nil {
				return
			}

			if roll >= secondary.Chance {
				continue
			}
		}

		if secondary.SelfBoosts != (moves.StatStages{}) {
			if applied = applyStatStages(actor, secondary.SelfBoosts); applied != (moves.StatStages{}) {
				*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &action.Actor, Stages: applied})
			}
		}

		if secondary.SelfStatus != "" {
			if _, err = resolver.applyMajorStatus(state, actor, action.Actor, secondary.SelfStatus, move.Type, action, events); err != nil {
				return
			}
		}

		if secondary.SelfVolatile != "" {
			if _, err = resolver.applyVolatileStatus(state, actor, action.Actor, secondary.SelfVolatile, action, events); err != nil {
				return
			}
		}

		if defender.HP <= 0 || (defender.SubstituteHP > 0 && !move.Flags.Has(moves.FlagBypassSub)) {
			continue
		}

		if applied = applyStatStages(defender, secondary.Boosts); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &target, Stages: applied})
		}

		if _, err = resolver.applyMajorStatus(state, defender, target, secondary.Status, move.Type, action, events); err != nil {
			return
		}

		if secondary.VolatileStatus != "" {
			if _, err = resolver.applyVolatileStatus(state, defender, target, secondary.VolatileStatus, action, events); err != nil {
				return
			}
		}
	}

	return
}
