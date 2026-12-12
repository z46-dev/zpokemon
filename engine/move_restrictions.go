package engine

import "github.com/z46-dev/zpokemon/dex/moves"

// availableMoves returns moves that are not blocked by the combatant's volatile conditions.
func availableMoves(pokemon Pokemon) (available []*moves.Move) {
	for _, move := range pokemon.Moves {
		if pokemon.TauntTurns > 0 && move.Category == moves.CategoryStatus {
			continue
		}

		if pokemon.DisableTurns > 0 && pokemon.DisabledMove == move {
			continue
		}

		if pokemon.EncoreTurns > 0 && pokemon.EncoreMove != nil && pokemon.EncoreMove != move {
			continue
		}

		if pokemon.Tormented && pokemon.LastMove == move {
			continue
		}

		available = append(available, move)
	}

	if len(available) == 0 && len(pokemon.Moves) > 0 {
		available = append(available, moves.ByID.Struggle)
	}

	return
}
