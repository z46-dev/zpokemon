package engine

import (
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
)

// availableMoves returns moves that are not blocked by the combatant's volatile conditions.
func availableMoves(pokemon Pokemon) (available []*moves.Move) {
	for _, option := range moveOptions(pokemon) {
		available = append(available, option.Move)
	}

	return
}

// choiceLocked reports whether an active choice item restricts the move slot.
func choiceLocked(pokemon Pokemon, move *moves.Move) (locked bool) {
	if pokemon.ChoiceLockedMove == nil || pokemon.ChoiceLockedMove == move || pokemon.Volatile.EmbargoTurns > 0 {
		return
	}

	locked = pokemon.Item == items.ByID.Choiceband || pokemon.Item == items.ByID.Choicespecs || pokemon.Item == items.ByID.Choicescarf
	return
}
