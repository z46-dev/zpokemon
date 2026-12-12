package resolver

import (
	"github.com/z46-dev/zpokemon/dex/moves"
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

	if defender.SubstituteHP > 0 && target != action.Actor && !move.Flags.Has(moves.FlagBypassSub) {
		*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
		return
	}

	var (
		changed, applied bool
		appliedStats     moves.StatStages
		statusErr        error
	)

	if appliedStats = applyStatStages(defender, move.Effects.Boosts); appliedStats != (moves.StatStages{}) {
		changed = true
		*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &target, Stages: appliedStats})
	}

	if applied, statusErr = resolver.applyMajorStatus(defender, target, move.Effects.Status, move.Type, action, events); statusErr != nil {
		err = statusErr
		return
	} else if applied {
		changed = true
	}

	if move.Effects.VolatileStatus != "" {
		if applied, volatileErr := resolver.applyVolatileStatus(defender, target, move.Effects.VolatileStatus, action, events); volatileErr != nil {
			err = volatileErr
			return
		} else if applied {
			changed = true
		}
	}

	if move.Effects.SelfStatus != "" {
		if applied, statusErr := resolver.applyMajorStatus(actor, action.Actor, move.Effects.SelfStatus, move.Type, action, events); statusErr != nil {
			err = statusErr
			return
		} else if applied {
			changed = true
		}
	}

	if move.Effects.SelfVolatile != "" {
		if applied, volatileErr := resolver.applyVolatileStatus(actor, action.Actor, move.Effects.SelfVolatile, action, events); volatileErr != nil {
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
		if healPokemon(actor, move.Effects.Heal) > 0 {
			changed = true
			*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: action.Actor, Move: move, Target: &action.Actor})
		}
	}

	if !changed {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, &target, 0))
		return
	}

	*events = append(*events, eventFor(engine.EventMoveUsed, action, &target, 0))
	return
}

// applyDamagingMove resolves every hit and its drain, recoil, and secondary effects.
func (resolver *Resolver) applyDamagingMove(actor, defender *engine.Pokemon, action engine.PlayerAction, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	var (
		move     *moves.Move = action.Action.Move
		hitCount int
	)

	if hitCount, err = resolver.hitCount(move.Effects.MultiHit); err != nil {
		return
	}

	var (
		totalDamage int
		hpDamage    int
		hitsLanded  int
	)

	for hit := 0; hit < hitCount && defender.HP > 0; hit++ {
		var (
			damage     int
			multiplier float64
		)

		if damage, multiplier, err = resolver.damage(*actor, *defender, move); err != nil {
			return
		}

		if multiplier == 0 {
			if hit == 0 {
				*events = append(*events, eventFor(engine.EventMoveImmune, action, &target, 0))
			}

			return
		}

		hitsLanded++
		if defender.SubstituteHP > 0 && !move.Flags.Has(moves.FlagBypassSub) {
			var lost int = min(damage, defender.SubstituteHP)
			defender.SubstituteHP -= lost
			totalDamage += lost
			if defender.SubstituteHP == 0 {
				*events = append(*events, eventFor(engine.EventSubstituteBroken, action, &target, 0))
			}

			continue
		}

		if defender.Enduring && damage >= defender.HP {
			damage = max(0, defender.HP-1)
		}

		var lost int = min(damage, defender.HP)
		defender.HP -= lost
		totalDamage += lost
		hpDamage += lost
	}

	if hitsLanded == 0 {
		return
	}

	*events = append(*events, engine.Event{
		Kind: engine.EventMoveUsed, PlayerID: action.PlayerID, PokemonIndex: action.Actor.TeamIndex,
		Actor: action.Actor, Move: move, Target: &target, Amount: totalDamage, HitCount: hitsLanded,
	})

	if hpDamage > 0 {
		resolver.applyDrainAndRecoil(actor, action, hpDamage, events)
	}

	if defender.HP == 0 {
		*events = append(*events, eventFor(engine.EventPokemonFainted, action, &target, 0))
	}

	if err = resolver.applyDamagingEffects(actor, defender, action, target, events); err != nil {
		return
	}

	return
}

// hitCount rolls a generated multi-hit move's hit count.
func (resolver *Resolver) hitCount(hitRange moves.MultiHitRange) (count int, err error) {
	if hitRange.Minimum == 0 {
		count = 1
		return
	}

	if hitRange.Minimum == hitRange.Maximum {
		count = hitRange.Minimum
		return
	}

	if hitRange.Minimum == 2 && hitRange.Maximum == 5 {
		var roll int
		if roll, err = resolver.randomIntn(20); err != nil {
			return
		}

		switch {
		case roll < 7:
			count = 2
		case roll < 14:
			count = 3
		case roll < 17:
			count = 4
		default:
			count = 5
		}

		return
	}

	if count, err = resolver.randomIntn(hitRange.Maximum - hitRange.Minimum + 1); err == nil {
		count += hitRange.Minimum
	}

	return
}

// applyDrainAndRecoil restores the attacker or removes HP using actual damage to the target.
func (resolver *Resolver) applyDrainAndRecoil(actor *engine.Pokemon, action engine.PlayerAction, hpDamage int, events *[]engine.Event) {
	var move *moves.Move = action.Action.Move
	if move.Effects.Drain != (moves.EffectRatio{}) {
		var healed int
		if healed = healPokemon(actor, moves.EffectRatio{Numerator: hpDamage * move.Effects.Drain.Numerator, Denominator: move.Effects.Drain.Denominator * actor.MaxHP}); healed > 0 {
			*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: action.Actor, Move: move, Target: &action.Actor})
		}
	}

	if move.Effects.Recoil != (moves.EffectRatio{}) {
		var recoil int = max(1, hpDamage*move.Effects.Recoil.Numerator/move.Effects.Recoil.Denominator)
		if recoil > actor.HP {
			recoil = actor.HP
		}

		actor.HP -= recoil
		if actor.HP == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &action.Actor})
		}
	}
}

// applyDamagingEffects applies self boosts and chance-based move effects after a hit.
func (resolver *Resolver) applyDamagingEffects(actor, defender *engine.Pokemon, action engine.PlayerAction, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	var move *moves.Move = action.Action.Move
	if defender.HP > 0 && (defender.SubstituteHP == 0 || move.Flags.Has(moves.FlagBypassSub)) {
		var applied moves.StatStages
		if applied = applyStatStages(defender, move.Effects.Boosts); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &target, Stages: applied})
		}

		if _, err = resolver.applyMajorStatus(defender, target, move.Effects.Status, move.Type, action, events); err != nil {
			return
		}

		if move.Effects.VolatileStatus != "" {
			if _, err = resolver.applyVolatileStatus(defender, target, move.Effects.VolatileStatus, action, events); err != nil {
				return
			}
		}
	}

	if move.Effects.SelfStatus != "" {
		if _, err = resolver.applyMajorStatus(actor, action.Actor, move.Effects.SelfStatus, move.Type, action, events); err != nil {
			return
		}
	}

	if move.Effects.SelfVolatile != "" {
		if _, err = resolver.applyVolatileStatus(actor, action.Actor, move.Effects.SelfVolatile, action, events); err != nil {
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
			if _, err = resolver.applyMajorStatus(actor, action.Actor, secondary.SelfStatus, move.Type, action, events); err != nil {
				return
			}
		}

		if secondary.SelfVolatile != "" {
			if _, err = resolver.applyVolatileStatus(actor, action.Actor, secondary.SelfVolatile, action, events); err != nil {
				return
			}
		}

		if defender.HP <= 0 || (defender.SubstituteHP > 0 && !move.Flags.Has(moves.FlagBypassSub)) {
			continue
		}

		if applied = applyStatStages(defender, secondary.Boosts); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &target, Stages: applied})
		}

		if _, err = resolver.applyMajorStatus(defender, target, secondary.Status, move.Type, action, events); err != nil {
			return
		}

		if secondary.VolatileStatus != "" {
			if _, err = resolver.applyVolatileStatus(defender, target, secondary.VolatileStatus, action, events); err != nil {
				return
			}
		}
	}

	return
}
