package engine

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/regulation"
)

// initializeMovePP creates each move slot's initial PP from its dex value and configured PP Ups.
func initializeMovePP(moveList []*moves.Move, ppUps []uint8, mode regulation.PPMode) (pp []MovePP, err error) {
	if len(ppUps) != 0 && len(ppUps) != len(moveList) {
		err = fmt.Errorf("PP Up values must match the number of moves")
		return
	}

	pp = make([]MovePP, len(moveList))
	for index, move := range moveList {
		if move == nil {
			err = fmt.Errorf("move slot %d is nil", index)
			return
		}

		var ups uint8
		if len(ppUps) > 0 {
			ups = ppUps[index]
		}

		if ups > 3 || (ups > 0 && move.PP <= 1) {
			err = fmt.Errorf("move %q has invalid PP Up count %d", move.Name, ups)
			return
		}

		var maximum int
		switch mode {
		case regulation.PPModeChampions:
			var basePP int = championsMoveBasePP(move)
			if basePP == 1 {
				maximum = 1
			} else {
				maximum = championsMovePP(basePP)
			}

			if ups > 0 {
				err = fmt.Errorf("Champions rules do not allow PP Ups")
				return
			}
		case regulation.PPModeTraditional:
			maximum = move.PP + move.PP*int(ups)/5
			maximum = min(maximum, 64)
		default:
			err = fmt.Errorf("invalid PP mode")
			return
		}

		pp[index] = MovePP{Current: maximum, Maximum: maximum}
	}

	return
}

// championsMoveBasePP applies explicit move PP overrides before the global conversion.
func championsMoveBasePP(move *moves.Move) (basePP int) {
	basePP = move.PP
	switch move {
	case moves.ByID.Banefulbunker, moves.ByID.Beakblast, moves.ByID.Obstruct, moves.ByID.Protect,
		moves.ByID.Purify, moves.ByID.Sandstorm, moves.ByID.Snowscape, moves.ByID.Spikyshield,
		moves.ByID.Strengthsap:
		basePP = 5
	case moves.ByID.Shelltrap:
		basePP = 10
	case moves.ByID.Spinout:
		basePP = 10
	}
	return
}

// championsMovePP applies Champions' base cap and four-fifths PP scaling.
func championsMovePP(basePP int) (maximum int) {
	basePP = min(basePP, 20)
	maximum = (basePP/5 + 1) * 4
	if basePP == 5 {
		maximum = 8
	}

	return
}

// ensureMovePP initializes legacy snapshots and validates their move-slot PP state.
func ensureMovePP(pokemon *Pokemon) (err error) {
	if pokemon == nil {
		err = fmt.Errorf("Pokémon is required to initialize move PP")
		return
	}

	if len(pokemon.PP) == 0 {
		if pokemon.PP, err = initializeMovePP(pokemon.Moves, nil, regulation.PPModeTraditional); err != nil {
			return
		}
	}

	if len(pokemon.PP) != len(pokemon.Moves) {
		err = fmt.Errorf("Pokémon move PP state does not match its move slots")
		return
	}

	for index, pp := range pokemon.PP {
		if pp.Maximum < 0 || pp.Current < 0 || pp.Current > pp.Maximum {
			if pokemon.Moves[index] == nil {
				err = fmt.Errorf("move slot %d has invalid PP state", index)
				return
			}

			err = fmt.Errorf("move %q has invalid PP state", pokemon.Moves[index].Name)
			return
		}
	}

	return
}

// EnsureMovePP initializes legacy state and validates each move slot's PP bounds.
func (pokemon *Pokemon) EnsureMovePP() (err error) {
	err = ensureMovePP(pokemon)
	return
}

// MovePPFor returns the current PP state for a move, if it is in the Pokémon's moveset.
func (pokemon *Pokemon) MovePPFor(move *moves.Move) (pp MovePP, found bool) {
	if pokemon == nil || move == nil {
		return
	}

	for index, knownMove := range pokemon.Moves {
		if knownMove == move && index < len(pokemon.PP) {
			pp, found = pokemon.PP[index], true
			return
		}
	}

	return
}

// DeductPP removes at most the requested amount and reports if the move reached zero PP.
func (pokemon *Pokemon) DeductPP(move *moves.Move, amount int) (deducted int, depleted bool) {
	if pokemon == nil || move == nil || amount <= 0 {
		return
	}

	for index, knownMove := range pokemon.Moves {
		if knownMove == move && index < len(pokemon.PP) {
			deducted = min(amount, pokemon.PP[index].Current)
			pokemon.PP[index].Current -= deducted
			depleted = deducted > 0 && pokemon.PP[index].Current == 0
			return
		}
	}

	return
}

// RestorePP restores at most the requested amount without exceeding the move's maximum PP.
func (pokemon *Pokemon) RestorePP(move *moves.Move, amount int) (restored int) {
	if pokemon == nil || move == nil || amount <= 0 {
		return
	}

	for index, knownMove := range pokemon.Moves {
		if knownMove == move && index < len(pokemon.PP) {
			restored = min(amount, pokemon.PP[index].Maximum-pokemon.PP[index].Current)
			pokemon.PP[index].Current += restored
			return
		}
	}

	return
}

// RestoreAllPP refills every move slot and reports whether any PP changed.
func (pokemon *Pokemon) RestoreAllPP() (restored bool) {
	if pokemon == nil {
		return
	}

	for index := range pokemon.PP {
		if pokemon.PP[index].Current < pokemon.PP[index].Maximum {
			pokemon.PP[index].Current = pokemon.PP[index].Maximum
			restored = true
		}
	}

	return
}

// moveOptions returns the legal move choices with their current PP values.
func moveOptions(pokemon Pokemon) (options []MoveOption) {
	for index, move := range pokemon.Moves {
		var pp MovePP = MovePP{Current: move.PP, Maximum: move.PP}
		if index < len(pokemon.PP) {
			pp = pokemon.PP[index]
		}

		if pp.Current <= 0 || !moveAllowedByConditions(pokemon, move) || choiceLocked(pokemon, move) {
			continue
		}

		options = append(options, MoveOption{Move: move, PP: pp})
	}

	if len(options) == 0 && len(pokemon.Moves) > 0 {
		options = append(options, MoveOption{Move: moves.ByID.Struggle})
	}

	return
}

// allMoveOptions returns every configured move slot, including depleted slots for display.
func allMoveOptions(pokemon Pokemon) (options []MoveOption) {
	options = make([]MoveOption, 0, len(pokemon.Moves))
	for index, move := range pokemon.Moves {
		if index < len(pokemon.PP) {
			options = append(options, MoveOption{Move: move, PP: pokemon.PP[index]})
		} else {
			options = append(options, MoveOption{Move: move, PP: MovePP{Current: move.PP, Maximum: move.PP}})
		}
	}

	return
}

// moveAllowedByConditions reports whether volatile restrictions permit a move choice.
func moveAllowedByConditions(pokemon Pokemon, move *moves.Move) (allowed bool) {
	if pokemon.Item == items.ByID.Assaultvest && pokemon.Volatile.EmbargoTurns == 0 && move.Category == moves.CategoryStatus {
		return
	}

	if pokemon.Volatile.BideTurns > 0 && move != moves.ByID.Bide {
		return
	}

	if pokemon.Volatile.TauntTurns > 0 && move.Category == moves.CategoryStatus {
		return
	}

	if pokemon.Volatile.DisableTurns > 0 && pokemon.Volatile.DisabledMove == move {
		return
	}

	if pokemon.Volatile.EncoreTurns > 0 && pokemon.Volatile.EncoreMove != nil && pokemon.Volatile.EncoreMove != move {
		return
	}

	if pokemon.Volatile.Tormented && pokemon.LastMove == move {
		return
	}

	if pokemon.Volatile.LockedMove != nil && pokemon.Volatile.LockedMove != move {
		return
	}

	allowed = true
	return
}
