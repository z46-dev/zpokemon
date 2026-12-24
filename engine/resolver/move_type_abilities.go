package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// convertMoveTypeByAbility applies type conversion before damage and effectiveness checks.
func convertMoveTypeByAbility(actor *engine.Pokemon, move *moves.Move) (converted *moves.Move) {
	if actor == nil || actor.Ability == nil || move == nil || abilitySuppressed(actor) {
		return
	}

	var convertedType types.Type
	switch actor.Ability {
	case abilities.ByID.Aerilate:
		if move.Type == types.Normal {
			convertedType = types.Flying
		}
	case abilities.ByID.Pixilate:
		if move.Type == types.Normal {
			convertedType = types.Fairy
		}
	case abilities.ByID.Refrigerate:
		if move.Type == types.Normal {
			convertedType = types.Ice
		}
	case abilities.ByID.Galvanize:
		if move.Type == types.Normal {
			convertedType = types.Electric
		}
	case abilities.ByID.Dragonize:
		if move.Type == types.Normal {
			convertedType = types.Dragon
		}
	case abilities.ByID.Normalize:
		convertedType = types.Normal
	case abilities.ByID.Liquidvoice:
		if move.Flags.Has(moves.FlagSound) {
			convertedType = types.Water
		}
	}

	if convertedType == "" || convertedType == move.Type && actor.Ability != abilities.ByID.Normalize {
		return
	}

	var convertedMove moves.Move = *move
	convertedMove.Type = convertedType
	convertedMove.AbilityTypeBoost = actor.Ability == abilities.ByID.Aerilate || actor.Ability == abilities.ByID.Pixilate || actor.Ability == abilities.ByID.Refrigerate || actor.Ability == abilities.ByID.Galvanize || actor.Ability == abilities.ByID.Normalize
	converted = &convertedMove
	return
}
