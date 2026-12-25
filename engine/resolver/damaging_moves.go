package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// applyDamagingMove resolves every hit and its drain, recoil, and secondary effects.
func (resolver *Resolver) applyDamagingMove(state *engine.StateSnapshot, actor, defender *engine.Pokemon, action engine.PlayerAction, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	var (
		move     *moves.Move = action.Action.Move
		hitCount int
	)

	if hitCount, err = resolver.hitCount(move.Effects.MultiHit, actor); err != nil {
		return
	}

	var (
		totalDamage    int
		hpDamage       int
		hitsLanded     int
		wasCritical    bool
		superEffective bool
		effectiveness  float64
		initialHP      int = defender.HP
	)

	for hit := 0; hit < hitCount && defender.HP > 0; hit++ {
		var (
			damage     int
			multiplier float64
			critical   bool
		)

		if damage, multiplier, critical, err = resolver.damage(state, actor, defender, move, action.Actor, target, events); err != nil {
			return
		}

		wasCritical = wasCritical || critical
		if hit == 0 {
			effectiveness = multiplier
		}

		superEffective = superEffective || multiplier > 1
		if multiplier == 0 {
			if hit == 0 {
				*events = append(*events, eventFor(engine.EventMoveImmune, action, &target, 0))
			}

			return
		}

		hitsLanded++
		if defender.SubstituteHP > 0 && !moveBypassesSubstitute(actor, move) {
			var lost int = min(damage, defender.SubstituteHP)
			defender.SubstituteHP -= lost
			totalDamage += lost
			if defender.SubstituteHP == 0 {
				*events = append(*events, eventFor(engine.EventSubstituteBroken, action, &target, 0))
			}

			continue
		}

		if damage >= defender.HP && defender.HP == defender.MaxHP && defender.HP > 1 {
			var (
				sturdy    bool = defender.Ability == abilities.ByID.Sturdy && !abilitySuppressed(defender)
				focusSash bool = defender.Item == items.ByID.Focussash && !itemSuppressed(defender)
			)

			if sturdy || focusSash {
				damage = defender.HP - 1
				if focusSash {
					var consumed *items.Item = removeHeldItem(defender)
					*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: target, Target: &target, Item: consumed})
				}
			}
		}

		if defender.Enduring && damage >= defender.HP {
			damage = max(0, defender.HP-1)
		}

		var lost int = min(damage, defender.HP)
		defender.HP -= lost
		totalDamage += lost
		hpDamage += lost
		if lost > 0 && defender.Ability == abilities.ByID.Colorchange && !abilitySuppressed(defender) && move != moves.ByID.Struggle && !speciesHasType(defender, move.Type) {
			defender.Types = []types.Type{move.Type}
		}

		var itemContext effectContext = effectContext{state: state, pokemon: defender, target: target, events: events}
		if err = resolver.applyThresholdBerry(&itemContext); err != nil {
			return
		}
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
		Critical: wasCritical, Effectiveness: effectiveness,
	})

	applyPostHitItem(state, defender, target, move, hpDamage, superEffective, events)
	if err = resolver.applyDamagingHitAbilities(state, defender, action, target, events); err != nil {
		return
	}

	if move.Effects.PPDrain > 0 && defender.LastMove != nil {
		if err = drainMovePP(defender, target, action.Actor, defender.LastMove, move.Effects.PPDrain, events); err != nil {
			return
		}
	}

	if totalDamage > 0 && moveMakesContact(actor, move) && !contactEffectsSuppressed(actor) && defender.Item == items.ByID.Rockyhelmet && !itemSuppressed(defender) {
		var recoil int = min(max(1, actor.MaxHP/6), actor.HP)
		actor.HP -= recoil
		*events = append(*events, engine.Event{Kind: engine.EventRecoilDamage, Actor: target, Move: move, Target: &action.Actor, Amount: recoil, Item: defender.Item})

		if actor.HP == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &action.Actor})
		}
	}

	if totalDamage > 0 && defender.HP > 0 && moveMakesContact(actor, move) && !contactEffectsSuppressed(actor) {
		if err = resolver.applyContactAbility(state, actor, defender, action, target, events); err != nil {
			return
		}
	}

	if hpDamage > 0 {
		applyKnockOff(actor, defender, action, target, events)
	}

	if totalDamage > 0 && !itemSuppressed(defender) && ((move.Category == moves.CategoryPhysical && defender.Item == items.ByID.Jabocaberry) || (move.Category == moves.CategorySpecial && defender.Item == items.ByID.Rowapberry)) {
		var recoil int = min(max(1, actor.MaxHP/8), actor.HP)
		actor.HP -= recoil

		var consumed *items.Item = removeHeldItem(defender)
		*events = append(*events, engine.Event{Kind: engine.EventRecoilDamage, Actor: target, Move: move, Target: &action.Actor, Amount: recoil, Item: defender.Item})
		*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: target, Target: &target, Item: consumed})
		if actor.HP == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &action.Actor})
		}
	}

	if hpDamage > 0 {
		resolver.applyDrainAndRecoil(actor, defender, action, hpDamage, events)
	}

	if hpDamage > 0 && actor.Item == items.ByID.Shellbell && !itemSuppressed(actor) {
		if healPokemonAmount(actor, max(1, hpDamage/8)) > 0 {
			*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: action.Actor, Move: move, Target: &action.Actor})
		}
	}

	if totalDamage > 0 && actor.Item == items.ByID.Lifeorb && (actor.Ability != abilities.ByID.Magicguard || abilitySuppressed(actor)) {
		var recoil int = min(max(1, actor.MaxHP/10), actor.HP)
		actor.HP -= recoil
		*events = append(*events, engine.Event{Kind: engine.EventRecoilDamage, Actor: action.Actor, Move: move, Target: &action.Actor, Amount: recoil, Item: actor.Item})

		if actor.HP == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &action.Actor})
		}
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
		applyKnockoutAbility(actor, action.Actor, move, events)
		if totalDamage > 0 && moveMakesContact(actor, move) && !contactEffectsSuppressed(actor) && defender.Ability == abilities.ByID.Aftermath && !abilitySuppressed(defender) && actor.HP > 0 {
			var damage int = min(max(1, actor.MaxHP/4), actor.HP)
			actor.HP -= damage
			*events = append(*events, engine.Event{Kind: engine.EventRecoilDamage, Actor: target, Move: move, Target: &action.Actor, Amount: damage})
			if actor.HP == 0 {
				*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &action.Actor})
			}
		}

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

	if defender.HP > 0 && wasCritical && defender.Ability == abilities.ByID.Angerpoint && !abilitySuppressed(defender) {
		if applied := applyStatStages(defender, moves.StatStages{Attack: max(0, 6-defender.Stages.Attack)}); applied.Attack != 0 {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: target, Move: move, Target: &target, Stages: applied})
		}
	}

	if hpDamage > 0 && defender.HP > 0 {
		applyDamageTriggeredAbility(defender, actor, move, initialHP, action.Actor, target, events)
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
