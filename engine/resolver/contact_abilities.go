package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// contactEffectsSuppressed reports whether Protective Pads protect a contact attacker.
func contactEffectsSuppressed(pokemon *engine.Pokemon) (suppressed bool) {
	suppressed = pokemon != nil && pokemon.Item == items.ByID.Protectivepads && !itemSuppressed(pokemon)
	return
}

// moveMakesContact applies contact flags after Long Reach removes contact.
func moveMakesContact(attacker *engine.Pokemon, move *moves.Move) (contact bool) {
	contact = attacker != nil && move != nil && move.Flags.Has(moves.FlagContact) && (attacker.Ability != abilities.ByID.Longreach || abilitySuppressed(attacker))
	return
}

// contextMoveMakesContact resolves contact from either side of a damage context.
func contextMoveMakesContact(context *effectContext) (contact bool) {
	var attacker *engine.Pokemon = context.pokemon
	if !context.attacking && context.source != (engine.PokemonTarget{}) {
		attacker, _ = activePokemon(context.state, context.source)
	}

	contact = moveMakesContact(attacker, context.move)
	return
}

// applyContactAbility resolves the common contact-triggered ability families after a hit.
func (resolver *Resolver) applyContactAbility(state *engine.StateSnapshot, attacker, defender *engine.Pokemon, action engine.PlayerAction, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	if moveMakesContact(attacker, action.Action.Move) && !abilitySuppressed(attacker) && attacker.Ability == abilities.ByID.Poisontouch && defender.Status == "" {
		if err = resolver.applyContactStatus(state, defender, target, moves.StatusPoison, action, events); err != nil {
			return
		}
	}

	if abilitySuppressed(defender) {
		return
	}

	if defender.Ability == abilities.ByID.Cutecharm && attacker.HP > 0 && attacker.SubstituteHP == 0 && defender.Gender != engine.GenderUnknown && attacker.Gender != engine.GenderUnknown && defender.Gender != attacker.Gender {
		var roll int
		if roll, err = resolver.randomIntn(100); err != nil {
			return
		}

		if roll < 30 {
			var reverseAction engine.PlayerAction = engine.PlayerAction{PlayerID: target.PlayerID, Actor: target, ActorGender: defender.Gender, Action: action.Action}
			if _, err = resolver.applyVolatileStatus(state, attacker, action.Actor, moves.VolatileAttract, reverseAction, events); err != nil {
				return
			}
		}
	}

	switch defender.Ability {
	case abilities.ByID.Roughskin, abilities.ByID.Ironbarbs:
		var damage int = min(max(1, attacker.MaxHP/8), attacker.HP)
		attacker.HP -= damage
		*events = append(*events, engine.Event{Kind: engine.EventRecoilDamage, Actor: target, Move: action.Action.Move, Target: &action.Actor, Amount: damage})
		if attacker.HP == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &action.Actor})
		}
	case abilities.ByID.Gooey, abilities.ByID.Tanglinghair:
		if applied, blocked := applyTargetStatStages(state, action.Actor, attacker, defender, moves.StatStages{Speed: -1}); applied.Speed != 0 {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: target, Move: action.Action.Move, Target: &action.Actor, Stages: applied})
			applyStatDropReaction(attacker, defender, action.Actor, target, action.Action.Move, applied, events)
		} else if blocked {
			*events = append(*events, eventFor(engine.EventMoveBlocked, engine.PlayerAction{PlayerID: target.PlayerID, Actor: target, Action: action.Action}, &action.Actor, 0))
		}
	case abilities.ByID.Static:
		err = resolver.applyContactStatus(state, attacker, action.Actor, moves.StatusParalysis, engine.PlayerAction{PlayerID: target.PlayerID, Actor: target, Action: action.Action}, events)
	case abilities.ByID.Flamebody:
		err = resolver.applyContactStatus(state, attacker, action.Actor, moves.StatusBurn, engine.PlayerAction{PlayerID: target.PlayerID, Actor: target, Action: action.Action}, events)
	case abilities.ByID.Poisonpoint:
		err = resolver.applyContactStatus(state, attacker, action.Actor, moves.StatusPoison, engine.PlayerAction{PlayerID: target.PlayerID, Actor: target, Action: action.Action}, events)
	case abilities.ByID.Effectspore:
		var roll int
		if roll, err = resolver.randomIntn(100); err != nil || roll >= 30 {
			return
		}

		var statusRoll int
		if statusRoll, err = resolver.randomIntn(3); err != nil {
			return
		}

		var status moves.Status
		switch statusRoll {
		case 0:
			status = moves.StatusPoison
		case 1:
			status = moves.StatusParalysis
		default:
			status = moves.StatusSleep
		}

		err = resolver.applyContactStatus(state, attacker, action.Actor, status, engine.PlayerAction{PlayerID: target.PlayerID, Actor: target, Action: action.Action}, events)
	case abilities.ByID.Thermalexchange:
		if action.Action.Move.Type == types.Fire {
			if applied := applyStatStages(defender, moves.StatStages{Attack: 1}); applied.Attack != 0 {
				*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: target, Move: action.Action.Move, Target: &target, Stages: applied})
			}
		}
	}

	return
}

// applyContactStatus applies a thirty-percent contact status effect to the target.
func (resolver *Resolver) applyContactStatus(state *engine.StateSnapshot, target *engine.Pokemon, targetRef engine.PokemonTarget, status moves.Status, action engine.PlayerAction, events *[]engine.Event) (err error) {
	if target.Status != "" {
		return
	}

	var roll int
	if roll, err = resolver.randomIntn(100); err != nil || roll >= 30 {
		return
	}

	_, err = resolver.applyMajorStatus(state, target, targetRef, status, action.Action.Move.Type, action, events)
	return
}
