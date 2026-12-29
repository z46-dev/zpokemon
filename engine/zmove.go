package engine

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/dex/types"
)

// canUseZMove reports whether this side and held crystal can power the selected damaging move.
// CanUseZMove reports whether the selected move matches a usable held Z-Crystal.
func CanUseZMove(state StateSnapshot, target PokemonTarget, pokemon Pokemon, move *moves.Move) (allowed bool) {
	if pokemon.Item == nil || (pokemon.Ability == abilities.ByID.Klutz && !pokemon.Volatile.GastroAcid) || pokemon.Volatile.EmbargoTurns > 0 || move == nil || move.Category != moves.CategoryStatus && move.BasePower <= 0 && move.Effects.BasePowerMode == moves.BasePowerModeNone {
		return
	}

	if pokemon.Item.ZMoveFrom != nil && !zMoveUserAllowed(pokemon.Item, pokemon.Species) {
		return
	}

	if move.Category == moves.CategoryStatus {
		allowed = pokemon.Item.ZMoveType.IsValid() && pokemon.Item.ZMoveFrom == nil || pokemon.Item.ZMoveFrom == move
		return
	}

	for _, side := range state.Sides {
		if side.ID == target.SideID && side.ZMoveUsed {
			return
		}
	}

	allowed = pokemon.Item.ZMoveType == move.Type && pokemon.Item.ZMoveType.IsValid() || pokemon.Item.ZMoveFrom == move
	return
}

// zMoveUserAllowed checks typed species restrictions on signature crystals.
func zMoveUserAllowed(item *items.Item, pokemonSpecies *species.Species) (allowed bool) {
	for _, entry := range zMoveUsers {
		if entry.item != item {
			continue
		}

		for _, user := range entry.species {
			if user == pokemonSpecies {
				allowed = true
				return
			}
		}

		return
	}

	return
}

// canUseAnyZMove reports whether at least one available damaging move matches the held crystal.
func canUseAnyZMove(state StateSnapshot, target PokemonTarget, pokemon Pokemon, available []*moves.Move) (allowed bool) {
	for _, move := range available {
		if CanUseZMove(state, target, pokemon, move) {
			allowed = true
			return
		}
	}

	return
}

// zMoveNameForType returns the generated move record for a universal type crystal.
// ZMoveForType returns the typed dex move associated with a universal type crystal.
func ZMoveForType(element types.Type) (move *moves.Move) {
	switch element {
	case types.Bug:
		move = moves.ByID.Savagespinout
	case types.Dark:
		move = moves.ByID.Blackholeeclipse
	case types.Dragon:
		move = moves.ByID.Devastatingdrake
	case types.Electric:
		move = moves.ByID.Gigavolthavoc
	case types.Fairy:
		move = moves.ByID.Twinkletackle
	case types.Fighting:
		move = moves.ByID.Alloutpummeling
	case types.Fire:
		move = moves.ByID.Infernooverdrive
	case types.Flying:
		move = moves.ByID.Supersonicskystrike
	case types.Ghost:
		move = moves.ByID.Neverendingnightmare
	case types.Grass:
		move = moves.ByID.Bloomdoom
	case types.Ground:
		move = moves.ByID.Tectonicrage
	case types.Ice:
		move = moves.ByID.Subzeroslammer
	case types.Normal:
		move = moves.ByID.Breakneckblitz
	case types.Poison:
		move = moves.ByID.Aciddownpour
	case types.Psychic:
		move = moves.ByID.Shatteredpsyche
	case types.Rock:
		move = moves.ByID.Continentalcrush
	case types.Steel:
		move = moves.ByID.Corkscrewcrash
	case types.Water:
		move = moves.ByID.Hydrovortex
	}

	return
}
