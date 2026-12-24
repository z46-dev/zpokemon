package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// resolveMove handles one ordered action against all targets selected by its move.
func (resolver *Resolver) resolveMove(state *engine.StateSnapshot, action engine.PlayerAction, events *[]engine.Event) (pivot bool, err error) {
	var actor *engine.Pokemon
	if actor, err = activePokemon(state, action.Actor); err != nil {
		return
	}

	if actor.HP <= 0 {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}

	if actor.Species == nil || action.Action.Move == nil {
		err = fmt.Errorf("move actor and move are required")
		return
	}

	if actor.ChoiceLockedMove != nil && actor.ChoiceLockedMove != action.Action.Move && choiceItemActive(actor) {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}

	if err = actor.EnsureMovePP(); err != nil {
		return
	}

	action.ActorGender = actor.Gender
	if !moveAllowedByVolatiles(actor, action.Action.Move) {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}

	if actor.Item == items.ByID.Assaultvest && !itemSuppressed(actor) && action.Action.Move.Category == moves.CategoryStatus {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}

	if blockedByImprison(*state, action.Actor.SideID, action.Action.Move) {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}

	actor.LastMove = action.Action.Move
	if actor.Volatile.GlaiveRush {
		actor.Volatile.GlaiveRush = false
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Target: &action.Actor, Volatile: moves.VolatileGlaiverush})
	}

	if actor.Volatile.Rage && actor.LastMove != moves.ByID.Rage {
		actor.Volatile.Rage = false
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Target: &action.Actor, Volatile: moves.VolatileRage})
	}

	if actor.Volatile.Electrified {
		var electrifiedMove moves.Move = *action.Action.Move
		electrifiedMove.Type = types.Electric
		action.Action.Move = &electrifiedMove
		actor.Volatile.Electrified = false
		actor.Volatile.ElectrifyTurns = 0
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Target: &action.Actor, Volatile: moves.VolatileElectrify})
	}

	if actor.Volatile.DestinyBond {
		actor.Volatile.DestinyBond = false
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Target: &action.Actor, Volatile: moves.VolatileDestinybond})
	}

	if actor.Volatile.Grudge {
		actor.Volatile.Grudge = false
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Target: &action.Actor, Volatile: moves.VolatileGrudge})
	}

	var targets []engine.PokemonTarget
	if targets, err = resolver.selectTargets(*state, action, action.Action.Move); err != nil {
		return
	}

	if len(targets) == 0 {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}

	var canUseMove bool
	if canUseMove, err = chargeMovePP(state, actor, action.Actor, action.Action.Move, targets, events); err != nil {
		return
	}

	if !canUseMove {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}

	if actor.ChoiceLockedMove == nil && choiceItemActive(actor) {
		actor.ChoiceLockedMove = action.Action.Move
	}

	var canAct bool
	if canAct, err = resolver.canAct(actor, action, events); err != nil {
		return
	}

	if !canAct {
		return
	}

	if actor.Volatile.UproarTurns > 0 && action.Action.Move == moves.ByID.Struggle {
		actor.Volatile.UproarTurns = 0
		actor.Volatile.UproarMove = nil
		actor.Volatile.LockedTurns = 0
		actor.Volatile.LockedMove = nil
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Target: &action.Actor, Volatile: moves.VolatileUproar})
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Target: &action.Actor, Volatile: moves.VolatileLockedmove})
	}

	if actor.Volatile.Powdered && action.Action.Move.Type == types.Fire {
		var damage int = min(max(1, actor.MaxHP/4), actor.HP)
		actor.HP -= damage
		actor.Volatile.Powdered = false
		actor.Volatile.PowderTurns = 0
		*events = append(*events, engine.Event{Kind: engine.EventResidualDamage, Actor: action.Actor, Target: &action.Actor, Amount: damage, Volatile: moves.VolatilePowder})
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		if actor.HP == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &action.Actor})
		}

		return
	}

	var bideHandled bool
	if bideHandled, err = resolveBide(state, actor, action, events); err != nil || bideHandled {
		return
	}

	if action.Action.Move == moves.ByID.Spitup && actor.Volatile.Stockpile == 0 {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}

	if err = validateMoveEffects(action.Action.Move); err != nil {
		return
	}

	var move *moves.Move = action.Action.Move
	if move == moves.ByID.Rollout || move == moves.ByID.Iceball {
		if actor.Volatile.LockedMove == nil {
			actor.Volatile.LockedMove = move
			actor.Volatile.LockedTurns = 5
			actor.Volatile.LockedMoveUses = 1
		} else if actor.Volatile.LockedMove == move && actor.Volatile.LockedMoveUses < 5 {
			actor.Volatile.LockedMoveUses++
		}
	}

	if move.Category == moves.CategoryStatus && move.Flags.Has(moves.FlagSnatch) {
		if snatcher, exists := findSnatcher(*state, action.Actor.SideID); exists {
			action.Actor = snatcher
			action.PlayerID = snatcher.PlayerID
			if actor, err = activePokemon(state, snatcher); err != nil {
				return
			}

			action.ActorGender = actor.Gender
			actor.Volatile.Snatching = false
			actor.LastMove = move
		}
	}

	if move.Category == moves.CategoryStatus {
		//
	} else if (move.BasePower <= 0 && len(move.Effects.PPBasePower) == 0) || (move.Category != moves.CategoryPhysical && move.Category != moves.CategorySpecial) {
		err = fmt.Errorf("move %q has unsupported damage category or power", move.Name)
		return
	}

	if move.Effects.Weather != moves.WeatherNone || move.Effects.Terrain != moves.TerrainNone {
		if applyFieldMove(state, actor, action, events) {
			*events = append(*events, eventFor(engine.EventMoveUsed, action, nil, 0))
			if move.Effects.SelfSwitch && canPivot(*state, action.Actor) {
				pivot = true
			}
		} else {
			*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		}

		return
	}

	var eventStart int = len(*events)

	for _, target := range targets {
		var defender *engine.Pokemon
		if defender, err = activePokemon(state, target); err != nil {
			return
		}

		if defender.HP <= 0 {
			continue
		}

		if defender.Species == nil {
			err = fmt.Errorf("target Pokémon has no species")
			return
		}

		if state.Field.Terrain.Kind == moves.TerrainPsychic && move.Priority > 0 && target != action.Actor && isGrounded(defender) {
			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
			continue
		}

		if move.Flags.Has(moves.FlagSound) && defender.Ability == abilities.ByID.Soundproof && !abilitySuppressed(defender) {
			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
			continue
		}

		if move.Category == moves.CategoryStatus && actor.Ability == abilities.ByID.Prankster && !abilitySuppressed(actor) && target.SideID != action.Actor.SideID && speciesHasType(defender, types.Dark) {
			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
			continue
		}

		if move.Category == moves.CategoryStatus && target != action.Actor && defender.Volatile.MagicCoat && move.Flags.Has(moves.FlagReflectable) {
			defender.Volatile.MagicCoat = false

			var reflectedAction engine.PlayerAction = action
			reflectedAction.PlayerID = target.PlayerID
			reflectedAction.Actor = target
			reflectedAction.ActorGender = defender.Gender
			reflectedAction.Action.Target = &action.Actor
			if err = resolver.applyStatusMove(state, reflectedAction, action.Actor, events); err != nil {
				return
			}

			*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatileMagiccoat})
			continue
		}

		if defender.Protecting && target != action.Actor && move.Flags.Has(moves.FlagProtect) {
			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
			if err = resolver.applyProtectionContact(state, actor, defender, action, events); err != nil {
				return
			}

			continue
		}

		if target != action.Actor && !move.AlwaysHits {
			if hit, hitErr := resolver.moveHits(actor, defender, action.Actor, target, move, events); hitErr != nil {
				err = hitErr
				return
			} else if !hit {
				*events = append(*events, eventFor(engine.EventMoveMissed, action, &target, 0))
				continue
			}
		}

		if move.Category == moves.CategoryStatus {
			if err = resolver.applyStatusMove(state, action, target, events); err != nil {
				return
			}

			continue
		}

		if move.Target != moves.TargetNormal && move.Target != moves.TargetAllAdjacentFoes && move.Target != moves.TargetAllAdjacent && move.Target != moves.TargetRandomNormal {
			err = fmt.Errorf("resolver does not support damaging target mode %q", move.Target)
			return
		}

		if err = resolver.applyDamagingMove(state, actor, defender, action, target, events); err != nil {
			return
		}
	}

	if move == moves.ByID.Spitup {
		actor.Volatile.Stockpile = 0
	}

	if move == moves.ByID.Uturn && moveUsedSince(*events, eventStart, action.Actor, move) && canPivot(*state, action.Actor) {
		pivot = true
		return
	}

	if move.Type == types.Electric && move.Category != moves.CategoryStatus {
		actor.Charged = false
	}

	return
}

// choiceItemActive checks whether an unsuppressed Choice item currently locks moves.
func choiceItemActive(pokemon *engine.Pokemon) (active bool) {
	active = pokemon != nil && pokemon.Volatile.EmbargoTurns == 0 && (pokemon.Item == items.ByID.Choiceband || pokemon.Item == items.ByID.Choicespecs || pokemon.Item == items.ByID.Choicescarf)
	return
}

// moveHits rolls accuracy after applying attacker accuracy and defender evasion stages.
func (resolver *Resolver) moveHits(attacker, defender *engine.Pokemon, actor, target engine.PokemonTarget, move *moves.Move, events *[]engine.Event) (hit bool, err error) {
	if move.Accuracy < 1 || move.Accuracy > 100 {
		err = fmt.Errorf("move %q has unsupported accuracy %d", move.Name, move.Accuracy)
		return
	}

	if defender.TelekinesisTurns > 0 {
		hit = true
		return
	}

	if (attacker.Ability == abilities.ByID.Noguard && !abilitySuppressed(attacker)) || (defender.Ability == abilities.ByID.Noguard && !abilitySuppressed(defender)) {
		hit = true
		return
	}

	var accuracyRoll int
	if accuracyRoll, err = resolver.randomIntn(100); err != nil {
		return
	}

	var accuracy int = modifiedAccuracy(move.Accuracy, *attacker, *defender)
	if attacker.Item == items.ByID.Micleberry && attacker.HP*4 <= attacker.MaxHP && !itemSuppressed(attacker) {
		accuracy = min(100, accuracy*6/5)
		var consumed *items.Item = attacker.Item
		attacker.Item = nil
		*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: actor, Target: &actor, Item: consumed})
	}

	hit = accuracyRoll < accuracy
	return
}
