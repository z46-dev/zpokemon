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

	actor.ActedThisTurn = true
	if actor.Ability == abilities.ByID.Truant && !abilitySuppressed(actor) {
		if actor.TruantLoafing {
			actor.TruantLoafing = false
			*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
			return
		}

		actor.TruantLoafing = true
	}

	if actor.ChoiceLockedMove != nil && actor.ChoiceLockedMove != action.Action.Move && choiceLockActive(actor) {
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

	if actor.ChoiceLockedMove == nil && choiceLockActive(actor) {
		actor.ChoiceLockedMove = action.Action.Move
	}

	var canAct bool
	if canAct, err = resolver.canAct(actor, action, events); err != nil {
		return
	}

	if !canAct {
		return
	}

	if moveIsDampBlocked(action.Action.Move) && activeAbility(state, abilities.ByID.Damp) {
		*events = append(*events, eventFor(engine.EventMoveBlocked, action, nil, 0))
		return
	}

	if action.Action.Move == moves.ByID.Fling {
		if actor.Item == nil || actor.Item.FlingPower <= 0 || actor.Item.CannotBeFling || engine.MegaFormFor(actor.Species, actor.Item) != nil {
			*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
			return
		}

		action.FlingItem = removeHeldItem(actor)

		var flingMove moves.Move = *action.Action.Move
		flingMove.BasePower = action.FlingItem.FlingPower
		action.Action.Move = &flingMove
		*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: action.Actor, Target: &action.Actor, Item: action.FlingItem})
	}

	if action.Action.UseZMove {
		var poweredMove *moves.Move
		if poweredMove, err = resolver.applyZMove(state, actor, action.Actor, action.Action.Move, events); err != nil {
			return
		}

		action.Action.Move = poweredMove
		if poweredMove.Category == moves.CategoryStatus {
			resolver.applyZMoveStatus(actor, action, events)
		}
	}

	if convertedMove := convertMoveTypeByAbility(actor, action.Action.Move); convertedMove != nil {
		action.Action.Move = convertedMove
	}

	if (actor.Ability == abilities.ByID.Protean || actor.Ability == abilities.ByID.Libero) && !abilitySuppressed(actor) && !actor.ProteanUsed {
		actor.Types = []types.Type{action.Action.Move.Type}
		actor.ProteanUsed = true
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
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		err = nil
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
	} else if (move.BasePower <= 0 && len(move.Effects.PPBasePower) == 0 && move.Effects.BasePowerMode == moves.BasePowerModeNone) || (move.Category != moves.CategoryPhysical && move.Category != moves.CategorySpecial) {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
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

	if pivot, err = resolver.resolveMoveTargets(state, actor, action, targets, move, events); err != nil || pivot {
		return
	}

	return
}
