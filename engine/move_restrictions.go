package engine

import "github.com/z46-dev/zpokemon/dex/moves"

// availableMoves returns moves that are not blocked by the combatant's volatile conditions.
func availableMoves(pokemon Pokemon) (available []*moves.Move) {
	for _, move := range pokemon.Moves {
		if pokemon.Volatile.BideTurns > 0 && move != moves.ByID.Bide {
			continue
		}

		var blocked bool
		for _, depletedMove := range pokemon.OutOfPP {
			if depletedMove == move {
				blocked = true
				break
			}
		}

		if blocked {
			continue
		}

		if pokemon.Volatile.TauntTurns > 0 && move.Category == moves.CategoryStatus {
			continue
		}

		if pokemon.Volatile.DisableTurns > 0 && pokemon.Volatile.DisabledMove == move {
			continue
		}

		if pokemon.Volatile.EncoreTurns > 0 && pokemon.Volatile.EncoreMove != nil && pokemon.Volatile.EncoreMove != move {
			continue
		}

		if pokemon.Volatile.Tormented && pokemon.LastMove == move {
			continue
		}

		if pokemon.Volatile.LockedMove != nil && pokemon.Volatile.LockedMove != move {
			continue
		}

		available = append(available, move)
	}

	if len(available) == 0 && len(pokemon.Moves) > 0 {
		available = append(available, moves.ByID.Struggle)
	}

	return
}
