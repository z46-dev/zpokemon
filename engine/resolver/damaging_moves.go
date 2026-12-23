package resolver

import (
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// applyDamagingMove resolves every hit and its drain, recoil, and secondary effects.
func (resolver *Resolver) applyDamagingMove(state *engine.StateSnapshot, actor, defender *engine.Pokemon, action engine.PlayerAction, target engine.PokemonTarget, events *[]engine.Event) (err error) {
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
		wasCritical bool
	)

	for hit := 0; hit < hitCount && defender.HP > 0; hit++ {
		var (
			damage     int
			multiplier float64
			critical   bool
		)

		if damage, multiplier, critical, err = resolver.damage(state, *actor, *defender, move); err != nil {
			return
		}

		wasCritical = wasCritical || critical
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

	if hpDamage > 0 && defender.Volatile.BideTurns > 0 {
		defender.Volatile.BideDamage += hpDamage
		defender.Volatile.BideSource = action.Actor
	}

	*events = append(*events, engine.Event{
		Kind: engine.EventMoveUsed, PlayerID: action.PlayerID, PokemonIndex: action.Actor.TeamIndex,
		Actor: action.Actor, Move: move, Target: &target, Amount: totalDamage, HitCount: hitsLanded,
		Critical: wasCritical,
	})

	if move.Effects.PPDrain > 0 && defender.LastMove != nil {
		if err = drainMovePP(defender, target, action.Actor, defender.LastMove, move.Effects.PPDrain, events); err != nil {
			return
		}
	}

	if hpDamage > 0 {
		resolver.applyDrainAndRecoil(actor, action, hpDamage, events)
	}

	if move.Effects.StruggleRecoil && hpDamage > 0 {
		var recoil int = min(max(1, actor.MaxHP/4), actor.HP)
		actor.HP -= recoil
		*events = append(*events, engine.Event{Kind: engine.EventRecoilDamage, Actor: action.Actor, Move: move, Target: &action.Actor, Amount: recoil})
		if actor.HP == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &action.Actor})
		}
	}

	if defender.HP == 0 {
		*events = append(*events, eventFor(engine.EventPokemonFainted, action, &target, 0))
		if defender.Volatile.DestinyBond && actor.HP > 0 {
			actor.HP = 0
			*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: target, Target: &action.Actor})
		}

		if defender.Volatile.Grudge {
			var actorPP engine.MovePP
			if actorPP, _ = actor.MovePPFor(move); actorPP.Current > 0 {
				if err = drainMovePP(actor, action.Actor, target, move, actorPP.Current, events); err != nil {
					return
				}
			}
		}
	}

	if hpDamage > 0 && defender.HP > 0 && defender.Volatile.Rage {
		if applied := applyStatStages(defender, moves.StatStages{Attack: 1}); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &target, Stages: applied})
		}
	}

	if err = resolver.applyDamagingEffects(state, actor, defender, action, target, events); err != nil {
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
