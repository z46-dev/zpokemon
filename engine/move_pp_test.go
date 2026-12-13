package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestCreatePokemonCalculatesPPUps checks each move slot gets independent configured PP.
func TestCreatePokemonCalculatesPPUps(t *testing.T) {
	var (
		pokemon Pokemon
		err     error
	)

	pokemon, err = createPokemon(PokemonConfig{
		Species: species.ByID.Bulbasaur,
		Moves:   []*moves.Move{moves.ByID.Tackle, moves.ByID.Protect},
		PPUps:   []uint8{3, 1},
		Level:   50,
	}, StatModeTraditional, regulation.PPModeTraditional)

	assert.NoError(t, err)
	assert.Equal(t, []MovePP{{Current: 56, Maximum: 56}, {Current: 12, Maximum: 12}}, pokemon.PP)
}

// TestChampionsMovePPUsesFormatValues checks Champions PP scaling independently of traditional PP Ups.
func TestChampionsMovePPUsesFormatValues(t *testing.T) {
	var (
		pokemon Pokemon
		err     error
	)

	pokemon, err = createPokemon(PokemonConfig{
		Species: species.ByID.Bulbasaur,
		Moves:   []*moves.Move{moves.ByID.Tackle, moves.ByID.Protect, moves.ByID.Fireblast, moves.ByID.Hyperbeam},
		Level:   50,
	}, StatModeChampions, regulation.PPModeChampions)

	assert.NoError(t, err)
	assert.Equal(t, []MovePP{{Current: 20, Maximum: 20}, {Current: 8, Maximum: 8}, {Current: 8, Maximum: 8}, {Current: 8, Maximum: 8}}, pokemon.PP)
}

// TestAvailableMovesFallsBackToStruggle checks a combatant with no remaining move PP can still act.
func TestAvailableMovesFallsBackToStruggle(t *testing.T) {
	var pokemon Pokemon = Pokemon{
		Moves: []*moves.Move{moves.ByID.Tackle},
		PP:    []MovePP{{Current: 0, Maximum: moves.ByID.Tackle.PP}},
	}

	assert.Equal(t, []*moves.Move{moves.ByID.Struggle}, availableMoves(pokemon))
}
