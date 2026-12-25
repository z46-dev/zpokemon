package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// hitCount rolls a generated multi-hit move's hit count.
func (resolver *Resolver) hitCount(hitRange moves.MultiHitRange, actor *engine.Pokemon) (count int, err error) {
	if hitRange.Minimum == 0 {
		count = 1
		return
	}

	if actor.Ability == abilities.ByID.Skilllink && !abilitySuppressed(actor) {
		count = hitRange.Maximum
		return
	}

	if hitRange.Minimum == hitRange.Maximum {
		count = hitRange.Minimum
		return
	}

	if hitRange.Minimum == 2 && hitRange.Maximum == 5 {
		if actor.Item == items.ByID.Loadeddice && !itemSuppressed(actor) {
			if count, err = resolver.randomIntn(2); err == nil {
				count += 4
			}

			return
		}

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
func (resolver *Resolver) applyDrainAndRecoil(actor, defender *engine.Pokemon, action engine.PlayerAction, hpDamage int, events *[]engine.Event) {
	var move *moves.Move = action.Action.Move
	if move.Effects.Drain != (moves.EffectRatio{}) && defender.Ability == abilities.ByID.Liquidooze && !abilitySuppressed(defender) {
		var damage int = min(max(1, hpDamage*move.Effects.Drain.Numerator/move.Effects.Drain.Denominator), actor.HP)
		actor.HP -= damage
		*events = append(*events, engine.Event{Kind: engine.EventResidualDamage, Actor: action.Actor, Move: move, Target: &action.Actor, Amount: damage})
		if actor.HP == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &action.Actor})
		}
	} else if move.Effects.Drain != (moves.EffectRatio{}) {
		var healing int = hpDamage * move.Effects.Drain.Numerator / move.Effects.Drain.Denominator
		if actor.Item == items.ByID.Bigroot && !itemSuppressed(actor) {
			healing = healing * 13 / 10
		}

		if healed := healPokemonAmount(actor, healing); healed > 0 {
			*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: action.Actor, Move: move, Target: &action.Actor})
		}
	}

	if move.Effects.Recoil != (moves.EffectRatio{}) && (actor.Ability != abilities.ByID.Rockhead || abilitySuppressed(actor)) {
		var recoil int = max(1, hpDamage*move.Effects.Recoil.Numerator/move.Effects.Recoil.Denominator)
		if recoil > actor.HP {
			recoil = actor.HP
		}

		actor.HP -= recoil
		*events = append(*events, engine.Event{Kind: engine.EventRecoilDamage, Actor: action.Actor, Move: move, Target: &action.Actor, Amount: recoil})
		if actor.HP == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &action.Actor})
		}
	}
}
