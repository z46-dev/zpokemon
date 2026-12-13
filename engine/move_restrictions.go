package engine

import "github.com/z46-dev/zpokemon/dex/moves"

// availableMoves returns moves that are not blocked by the combatant's volatile conditions.
func availableMoves(pokemon Pokemon) (available []*moves.Move) {
	for _, option := range moveOptions(pokemon) {
		available = append(available, option.Move)
	}

	return
}
