package resolver

import (
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// pokemonTypes returns temporary battle types or the species' default types.
func pokemonTypes(pokemon *engine.Pokemon) (elements []types.Type) {
	if pokemon == nil || pokemon.Species == nil {
		return
	}

	if len(pokemon.Types) > 0 {
		elements = pokemon.Types
		return
	}

	elements = pokemon.Species.Types
	return
}
