package engine

import (
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/species"
)

// canMegaEvolve reports whether a living combatant has an unused matching Mega Stone.
func canMegaEvolve(state StateSnapshot, target PokemonTarget, pokemon Pokemon) (allowed bool) {
	if pokemon.Species == nil || pokemon.Item == nil || pokemon.HP <= 0 {
		return
	}

	for _, side := range state.Sides {
		if side.ID == target.SideID && side.MegaEvolutionUsed {
			return
		}
	}

	allowed = MegaFormFor(pokemon.Species, pokemon.Item) != nil
	return
}

// MegaFormFor returns the form linked to a compatible held Mega Stone.
func MegaFormFor(base *species.Species, stone *items.Item) (form *species.Species) {
	form = megaForm(base, stone)
	return
}

// megaForm finds a catalog form whose required item matches the held stone.
func megaForm(base *species.Species, stone *items.Item) (form *species.Species) {
	if base == nil || stone == nil {
		return
	}

	for _, candidate := range base.OtherFormes {
		if candidate != nil && candidate.RequiredItem == stone {
			form = candidate
			return
		}
	}

	return
}
