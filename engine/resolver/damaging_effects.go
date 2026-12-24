package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// applyDamagingEffects applies self boosts and chance-based move effects after a hit.
func (resolver *Resolver) applyDamagingEffects(state *engine.StateSnapshot, actor, defender *engine.Pokemon, action engine.PlayerAction, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	var move *moves.Move = action.Action.Move
	if defender.HP > 0 && (defender.SubstituteHP == 0 || moveBypassesSubstitute(actor, move)) {
		var (
			applied moves.StatStages
			blocked bool
		)

		if applied, blocked = applyTargetStatStages(state, target, defender, actor, move.Effects.Boosts); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &target, Stages: applied})
		}

		if blocked {
			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
		}

		applyStatDropReaction(defender, actor, target, action.Actor, move, applied, events)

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

	applyStatDropReaction(actor, actor, action.Actor, action.Actor, move, applied, events)

	for _, secondary := range move.Effects.Secondaries {
		if (defender.Item == items.ByID.Covertcloak && !itemSuppressed(defender)) || (defender.Ability == abilities.ByID.Shielddust && !abilitySuppressed(defender)) || (actor.Ability == abilities.ByID.Sheerforce && !abilitySuppressed(actor)) {
			break
		}

		var chance int = secondary.Chance
		if actor.Ability == abilities.ByID.Serenegrace && !abilitySuppressed(actor) {
			chance = min(100, chance*2)
		}

		var roll int
		if chance < 100 {
			if roll, err = resolver.randomIntn(100); err != nil {
				return
			}

			if roll >= chance {
				continue
			}
		}

		if secondary.SelfBoosts != (moves.StatStages{}) {
			if applied = applyStatStages(actor, secondary.SelfBoosts); applied != (moves.StatStages{}) {
				*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &action.Actor, Stages: applied})
			}

			applyStatDropReaction(actor, actor, action.Actor, action.Actor, move, applied, events)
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

		if defender.HP <= 0 || (defender.SubstituteHP > 0 && !moveBypassesSubstitute(actor, move)) {
			continue
		}

		var blocked bool
		if applied, blocked = applyTargetStatStages(state, target, defender, actor, secondary.Boosts); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &target, Stages: applied})
		}

		if blocked {
			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
		}

		applyStatDropReaction(defender, actor, target, action.Actor, move, applied, events)

		if _, err = resolver.applyMajorStatus(state, defender, target, secondary.Status, move.Type, action, events); err != nil {
			return
		}

		if secondary.VolatileStatus != "" {
			if _, err = resolver.applyVolatileStatus(state, defender, target, secondary.VolatileStatus, action, events); err != nil {
				return
			}
		}
	}

	if action.FlingItem != nil && defender.HP > 0 && defender.SubstituteHP == 0 {
		if action.FlingItem.FlingStatus != "" {
			if _, err = resolver.applyMajorStatus(state, defender, target, action.FlingItem.FlingStatus, types.Normal, action, events); err != nil {
				return
			}
		}

		if action.FlingItem.FlingVolatile != "" {
			if _, err = resolver.applyVolatileStatus(state, defender, target, action.FlingItem.FlingVolatile, action, events); err != nil {
				return
			}
		}
	}

	if defender.HP > 0 && defender.SubstituteHP == 0 && defender.Ability == abilities.ByID.Cursedbody && !abilitySuppressed(defender) && defender.Volatile.DisableTurns == 0 && defender.LastMove != nil {
		var roll int
		if roll, err = resolver.randomIntn(100); err != nil {
			return
		}

		if roll < 30 {
			if _, err = resolver.applyVolatileStatus(state, defender, target, moves.VolatileDisable, action, events); err != nil {
				return
			}
		}
	}

	if defender.HP > 0 && !defender.ActedThisTurn && !defender.Flinched && defender.SubstituteHP == 0 && ((actor.Ability == abilities.ByID.Stench && !abilitySuppressed(actor)) || (!itemSuppressed(actor) && (actor.Item == items.ByID.Kingsrock || actor.Item == items.ByID.Razorfang))) && !moveHasFlinch(move) {
		var roll int
		if roll, err = resolver.randomIntn(100); err != nil {
			return
		}

		if roll < 10 {
			defender.Flinched = true
			*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: move, Target: &target, Volatile: moves.VolatileFlinch, VolatileActive: true})
		}
	}

	return
}

// moveHasFlinch reports whether a move already carries a flinch effect.
func moveHasFlinch(move *moves.Move) (has bool) {
	if move.Effects.VolatileStatus == moves.VolatileFlinch {
		has = true
		return
	}

	for _, secondary := range move.Effects.Secondaries {
		if secondary.VolatileStatus == moves.VolatileFlinch {
			has = true
			return
		}
	}

	return
}
