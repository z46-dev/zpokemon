package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// resolveMoveTargets applies the selected move to each target and handles its turn-ending effects.
func (resolver *Resolver) resolveMoveTargets(state *engine.StateSnapshot, actor *engine.Pokemon, action engine.PlayerAction, targets []engine.PokemonTarget, move *moves.Move, events *[]engine.Event) (pivot bool, err error) {
	var (
		eventStart   int         = len(*events)
		originalMove *moves.Move = move
	)
	if move.Category != moves.CategoryStatus && !supportedDamagingTarget(move.Target) {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}
	if !move.AlwaysHits && (move.Accuracy < 1 || move.Accuracy > 100) {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}

	for _, target := range targets {
		move = originalMove
		action.Action.Move = originalMove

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

		if target.SideID != action.Actor.SideID && move.Priority > 0 && sideBlocksPriority(state, target.SideID) {
			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
			continue
		}

		if state.Field.Terrain.Kind == moves.TerrainPsychic && move.Priority > 0 && target != action.Actor && isGrounded(defender) {
			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
			continue
		}

		if move.Flags.Has(moves.FlagSound) && defender.Ability == abilities.ByID.Soundproof && !abilitySuppressed(defender) {
			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
			continue
		}

		if move.Category == moves.CategoryStatus && target != action.Actor && defender.Ability == abilities.ByID.Goodasgold && !abilitySuppressed(defender) {
			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
			continue
		}

		if move.Category == moves.CategoryStatus && actor.Ability == abilities.ByID.Prankster && !abilitySuppressed(actor) && target.SideID != action.Actor.SideID && speciesHasType(defender, types.Dark) {
			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
			continue
		}

		if move.Category == moves.CategoryStatus && target != action.Actor && move.Flags.Has(moves.FlagReflectable) && (defender.Volatile.MagicCoat || defender.Ability == abilities.ByID.Magicbounce && !abilitySuppressed(defender)) {
			var magicCoat bool = defender.Volatile.MagicCoat
			if magicCoat {
				defender.Volatile.MagicCoat = false
			}

			var reflectedAction engine.PlayerAction = action
			reflectedAction.PlayerID = target.PlayerID
			reflectedAction.Actor = target
			reflectedAction.ActorGender = defender.Gender
			reflectedAction.Action.Target = &action.Actor
			*events = append(*events, engine.Event{Kind: engine.EventMoveReflected, Actor: action.Actor, Move: move, Target: &target})
			if err = resolver.applyStatusMove(state, reflectedAction, action.Actor, events); err != nil {
				return
			}

			if magicCoat {
				*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatileMagiccoat})
			}

			continue
		}

		if defender.Protecting && target != action.Actor && move.Flags.Has(moves.FlagProtect) && !(actor.Ability == abilities.ByID.Unseenfist && !abilitySuppressed(actor) && moveMakesContact(actor, move) && defender.Protection != moves.VolatileMaxguard) {
			if action.Action.UseZMove && move.Category != moves.CategoryStatus {
				var protectedMove moves.Move = *move
				protectedMove.BasePower = max(1, move.BasePower/4)

				var protectedAction engine.PlayerAction = action
				protectedAction.Action.Move = &protectedMove
				defender.Protecting = false
				err = resolver.applyDamagingMove(state, actor, defender, protectedAction, target, events)
				defender.Protecting = true
				if err != nil {
					return
				}

				continue
			}

			*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
			if err = resolver.applyProtectionContact(state, actor, defender, action, events); err != nil {
				return
			}

			continue
		}

		if move == moves.ByID.Judgment && actor.Item == items.ByID.Legendplate && actor.Ability == abilities.ByID.Multitype && !abilitySuppressed(actor) {
			if judgmentType, found := legendPlateJudgmentType(defender); found {
				var transformedMove moves.Move = *move
				transformedMove.Type = judgmentType
				move = &transformedMove
				action.Action.Move = move
				actor.Types = []types.Type{judgmentType}
				*events = append(*events, engine.Event{Kind: engine.EventPokemonTypeChanged, Actor: action.Actor, Target: &action.Actor, Move: moves.ByID.Judgment, Types: []types.Type{judgmentType}})
			}
		}

		if target != action.Actor && !move.AlwaysHits {
			if hit, hitErr := resolver.moveHits(state, actor, defender, action.Actor, target, move, events); hitErr != nil {
				err = hitErr
				return
			} else if !hit {
				*events = append(*events, eventFor(engine.EventMoveMissed, action, &target, 0))
				if actor.Item == items.ByID.Blunderpolicy && !itemSuppressed(actor) {
					if applied := applyStatStages(actor, moves.StatStages{Speed: 2}); applied != (moves.StatStages{}) {
						*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: move, Target: &action.Actor, Stages: applied})
					}

					var consumed *items.Item = removeHeldItem(actor)
					*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: action.Actor, Target: &action.Actor, Item: consumed})
				}

				continue
			}
		}

		if move.Category == moves.CategoryStatus {
			if err = resolver.applyStatusMove(state, action, target, events); err != nil {
				return
			}

			continue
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

// supportedDamagingTarget reports whether this resolver can execute a target mode for damaging moves.
func supportedDamagingTarget(target moves.Target) (supported bool) {
	switch target {
	case moves.TargetNormal, moves.TargetAny, moves.TargetAllAdjacentFoes, moves.TargetAllAdjacent, moves.TargetRandomNormal:
		supported = true
	}
	return
}

// sideBlocksPriority checks the three abilities that stop opposing priority moves.
func sideBlocksPriority(state *engine.StateSnapshot, sideID string) (blocked bool) {
	blocked = sideHasAbility(state, sideID, abilities.ByID.Dazzling) || sideHasAbility(state, sideID, abilities.ByID.Queenlymajesty) || sideHasAbility(state, sideID, abilities.ByID.Armortail)
	return
}
