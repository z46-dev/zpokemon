// Package regulation defines reusable battle rules and dex legality constraints.
package regulation

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
)

// StatMode selects the permanent-stat formula used to prepare battle teams.
type StatMode uint8

const (
	StatModeChampions StatMode = iota + 1
	StatModeTraditional
)

// PPMode selects how a move's base PP is converted into battle PP.
type PPMode uint8

const (
	PPModeTraditional PPMode = iota + 1
	PPModeChampions
)

// Format defines how many Pokémon can be active on each battle side.
type Format struct {
	name                 string
	activePokemonPerSide []int
}

// Regulation stores immutable battle rules built from typed dex references.
type Regulation struct {
	name                    string
	statMode                StatMode
	ppMode                  PPMode
	format                  Format
	sameTypeAttackBonus     float64
	megaEvolutionEnabled    bool
	zMovesEnabled           bool
	dynamaxEnabled          bool
	terastallizationEnabled bool
	hideOpponentHealth      bool
	whitelistedSpecies      map[*species.Species]struct{}
	blacklistedSpecies      map[*species.Species]struct{}
	whitelistedMoves        map[*moves.Move]struct{}
	blacklistedMoves        map[*moves.Move]struct{}
	whitelistedAbilities    map[*abilities.Ability]struct{}
	blacklistedAbilities    map[*abilities.Ability]struct{}
	whitelistedItems        map[*items.Item]struct{}
	blacklistedItems        map[*items.Item]struct{}
}

// DynamaxEnabled reports whether the format allows Dynamax.
func (regulation *Regulation) DynamaxEnabled() (enabled bool) {
	enabled = regulation != nil && regulation.dynamaxEnabled
	return
}

// TerastallizationEnabled reports whether the format allows Terastallization.
func (regulation *Regulation) TerastallizationEnabled() (enabled bool) {
	enabled = regulation != nil && regulation.terastallizationEnabled
	return
}
