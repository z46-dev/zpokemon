package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// applyVolatileStatus applies supported temporary effects to a combatant.
func (resolver *Resolver) applyVolatileStatus(state *engine.StateSnapshot, target *engine.Pokemon, targetRef engine.PokemonTarget, status moves.VolatileStatus, action engine.PlayerAction, events *[]engine.Event) (applied bool, err error) {
	if aromaVeilProtects(state, targetRef, status) {
		return
	}

	var immunityContext effectContext = effectContext{pokemon: target, volatile: status}
	dispatchEffects(effectVolatileImmunity, &immunityContext)
	if immunityContext.immune {
		return
	}

	if status == moves.VolatileCharge {
		var actor *engine.Pokemon
		if actor, err = activePokemon(state, action.Actor); err != nil {
			return
		}

		actor.Charged = true
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &action.Actor, Volatile: status, VolatileActive: true})
		return
	}

	switch status {
	case moves.VolatileConfusion:
		var context effectContext = effectContext{state: state, pokemon: target, target: targetRef, volatile: status}
		dispatchEffects(effectVolatileImmunity, &context)

		if context.immune {
			return
		}

		if target.ConfusionTurns > 0 {
			return
		}

		var durationRoll int
		if durationRoll, err = resolver.randomIntn(4); err != nil {
			return
		}

		if target.ConfusionTurns, err = durationForRoll(durationRoll, 2, 3, 4, 5); err != nil {
			return
		}

		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
		context.target, context.events = targetRef, events
		dispatchEffects(effectVolatileApplied, &context)
	case moves.VolatileMinimize:
		if target.Volatile.Minimized {
			return
		}

		target.Volatile.Minimized = true
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileFlinch:
		if target.Flinched {
			return
		}

		target.Flinched = true
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
		if target.Ability == abilities.ByID.Steadfast && !abilitySuppressed(target) {
			if stages := applyStatStages(target, moves.StatStages{Speed: 1}); stages.Speed != 0 {
				*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Stages: stages})
			}
		}
	case moves.VolatileProtect, moves.VolatileMaxguard, moves.VolatileBanefulbunker, moves.VolatileBurningbulwark, moves.VolatileKingsshield, moves.VolatileObstruct, moves.VolatileSilktrap, moves.VolatileSpikyshield:
		if protected, protectErr := resolver.tryProtect(target, status, action, events); protectErr != nil {
			err = protectErr
			return
		} else if protected {
			applied = true
		}
	case moves.VolatileSubstitute:
		if createSubstitute(target, action, events) {
			applied = true
		}
	case moves.VolatileEndure:
		if target.Enduring {
			return
		}

		target.Enduring = true
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventProtected, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileAquaring:
		if target.AquaRing {
			return
		}

		target.AquaRing = true
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileIngrain:
		if target.Ingrained {
			return
		}

		target.Ingrained = true
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileNightmare:
		if target.Nightmared || target.Status != moves.StatusSleep {
			return
		}

		target.Nightmared = true
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileSaltcure:
		if target.SaltCured {
			return
		}

		target.SaltCured = true
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileGlaiverush:
		if target.Volatile.GlaiveRush {
			return
		}

		target.Volatile.GlaiveRush = true
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileTaunt, moves.VolatileDisable, moves.VolatileEncore, moves.VolatileTorment:
		applied, err = resolver.applyAdditionalVolatile(state, target, targetRef, status, action, events)
	case moves.VolatileLeechseed:
		if target.LeechSeeded || speciesHasType(target, types.Grass) {
			return
		}

		target.LeechSeeded = true
		target.LeechSeedSource = action.Actor
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileYawn:
		if target.YawnTurns > 0 || target.Status != "" {
			return
		}

		target.YawnTurns = 2
		target.YawnSource = action.Actor
		target.YawnMove = action.Action.Move
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatilePartiallytrapped:
		if target.PartialTrapTurns > 0 || speciesHasType(target, types.Ghost) {
			return
		}

		var durationRoll int
		if durationRoll, err = resolver.randomIntn(3); err != nil {
			return
		}

		if target.PartialTrapTurns, err = durationForRoll(durationRoll, 5, 6, 7); err != nil {
			return
		}
		target.PartialTrapSource = action.Actor
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileMagnetrise:
		if target.MagnetRiseTurns > 0 || target.Grounded {
			return
		}

		target.MagnetRiseTurns = 5
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileTelekinesis:
		if target.TelekinesisTurns > 0 || target.Grounded || speciesHasType(target, types.Ground) {
			return
		}

		target.TelekinesisTurns = 3
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileSmackdown:
		if target.Grounded {
			return
		}

		target.Grounded = true
		target.MagnetRiseTurns = 0
		target.TelekinesisTurns = 0
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	case moves.VolatileTarshot:
		if target.Tarred {
			return
		}

		target.Tarred = true
		applied = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	default:
		applied, err = resolver.applyAdditionalVolatile(state, target, targetRef, status, action, events)
	}

	return
}

// supportedVolatile reports volatile effects that currently have battle behavior.
func supportedVolatile(status moves.VolatileStatus) (supported bool) {
	switch status {
	case moves.VolatileAquaring, moves.VolatileAttract, moves.VolatileBanefulbunker, moves.VolatileBide, moves.VolatileBurningbulwark, moves.VolatileCharge, moves.VolatileConfusion, moves.VolatileCurse, moves.VolatileDefensecurl, moves.VolatileDestinybond, moves.VolatileDisable, moves.VolatileDragoncheer, moves.VolatileElectrify, moves.VolatileEmbargo, moves.VolatileEncore, moves.VolatileEndure, moves.VolatileFlinch, moves.VolatileFocusenergy, moves.VolatileFollowme, moves.VolatileForesight, moves.VolatileGastroacid, moves.VolatileGlaiverush, moves.VolatileGrudge, moves.VolatileHealblock, moves.VolatileHelpinghand, moves.VolatileImprison, moves.VolatileIngrain, moves.VolatileKingsshield, moves.VolatileLaserfocus, moves.VolatileLeechseed, moves.VolatileLockedmove, moves.VolatileMagiccoat, moves.VolatileMagnetrise, moves.VolatileMaxguard, moves.VolatileMinimize, moves.VolatileMiracleeye, moves.VolatileMustrecharge, moves.VolatileNightmare, moves.VolatileNoretreat, moves.VolatileObstruct, moves.VolatileOctolock, moves.VolatilePartiallytrapped, moves.VolatilePowder, moves.VolatilePowershift, moves.VolatilePowertrick, moves.VolatileProtect, moves.VolatileRage, moves.VolatileRagepowder, moves.VolatileRoost, moves.VolatileSaltcure, moves.VolatileSilktrap, moves.VolatileSmackdown, moves.VolatileSnatch, moves.VolatileSparklingaria, moves.VolatileSpikyshield, moves.VolatileSpotlight, moves.VolatileStockpile, moves.VolatileSubstitute, moves.VolatileSyrupbomb, moves.VolatileTarshot, moves.VolatileTaunt, moves.VolatileTelekinesis, moves.VolatileTorment, moves.VolatileUproar, moves.VolatileYawn:
		supported = true
	}

	return
}

// moveAllowedByVolatiles checks temporary effects that restrict move choices.
func moveAllowedByVolatiles(pokemon *engine.Pokemon, move *moves.Move) (allowed bool) {
	allowed = true
	if move == moves.ByID.Struggle {
		return
	}

	if pokemon.Volatile.BideTurns > 0 && move != moves.ByID.Bide {
		allowed = false
	}

	if !allowed {
		return
	}

	if pokemon.Volatile.TauntTurns > 0 && move.Category == moves.CategoryStatus {
		allowed = false
	} else if pokemon.Volatile.DisableTurns > 0 && pokemon.Volatile.DisabledMove == move {
		allowed = false
	} else if pokemon.Volatile.EncoreTurns > 0 && pokemon.Volatile.EncoreMove != nil && pokemon.Volatile.EncoreMove != move {
		allowed = false
	} else if pokemon.Volatile.Tormented && pokemon.LastMove == move {
		allowed = false
	}

	return
}

// speciesHasType reports whether a combatant has the requested type.
func speciesHasType(pokemon *engine.Pokemon, element types.Type) (hasType bool) {
	if pokemon.Species == nil {
		return
	}

	for _, pokemonType := range pokemonTypes(pokemon) {
		if pokemonType == element {
			hasType = true
			return
		}
	}

	return
}
