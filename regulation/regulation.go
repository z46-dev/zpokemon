package regulation

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
)

// Name returns the regulation's display name.
func (regulation *Regulation) Name() (name string) {
	name = regulation.name
	return
}

// StatMode returns the permanent-stat calculation mode.
func (regulation *Regulation) StatMode() (mode StatMode) {
	mode = regulation.statMode
	return
}

// PPMode returns the move PP rules selected for this regulation.
func (regulation *Regulation) PPMode() (mode PPMode) {
	mode = regulation.ppMode
	return
}

// Format returns a detached copy of the active-slot format.
func (regulation *Regulation) Format() (format Format) {
	format = cloneFormat(regulation.format)
	return
}

// SameTypeAttackBonus returns the configured same-type attack multiplier.
func (regulation *Regulation) SameTypeAttackBonus() (multiplier float64) {
	multiplier = regulation.sameTypeAttackBonus
	return
}

// MegaEvolutionEnabled reports whether Mega Evolution is permitted.
func (regulation *Regulation) MegaEvolutionEnabled() (enabled bool) {
	enabled = regulation.megaEvolutionEnabled
	return
}

// ZMovesEnabled reports whether Z-Moves are permitted.
func (regulation *Regulation) ZMovesEnabled() (enabled bool) {
	enabled = regulation.zMovesEnabled
	return
}

// HidesOpponentHealth reports whether the regulation exposes opponent HP as percentages only.
func (regulation *Regulation) HidesOpponentHealth() (hidden bool) {
	hidden = regulation.hideOpponentHealth
	return
}

// AllowsSpecies reports whether a species satisfies this regulation's filters.
func (regulation *Regulation) AllowsSpecies(entry *species.Species) (allowed bool) {
	allowed = allows(entry, regulation.whitelistedSpecies, regulation.blacklistedSpecies, false)
	return
}

// AllowsMove reports whether a move satisfies this regulation's filters.
func (regulation *Regulation) AllowsMove(entry *moves.Move) (allowed bool) {
	allowed = allows(entry, regulation.whitelistedMoves, regulation.blacklistedMoves, false)
	return
}

// AllowsAbility reports whether an ability satisfies this regulation's filters.
func (regulation *Regulation) AllowsAbility(entry *abilities.Ability) (allowed bool) {
	allowed = allows(entry, regulation.whitelistedAbilities, regulation.blacklistedAbilities, true)
	return
}

// AllowsItem reports whether an item satisfies this regulation's filters.
func (regulation *Regulation) AllowsItem(entry *items.Item) (allowed bool) {
	allowed = allows(entry, regulation.whitelistedItems, regulation.blacklistedItems, true)
	return
}

// allows applies whitelist and blacklist rules, with blacklist taking precedence.
func allows[T any](entry *T, whitelist, blacklist map[*T]struct{}, optional bool) (allowed bool) {
	if entry == nil {
		allowed = optional
		return
	}

	if _, blocked := blacklist[entry]; blocked {
		return
	}

	if len(whitelist) > 0 {
		_, allowed = whitelist[entry]
		return
	}

	allowed = true
	return
}
