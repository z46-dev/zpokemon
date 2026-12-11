package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/natures"
	"github.com/z46-dev/zpokemon/dex/species"
)

// TestCalculateTraditionalStats matches the published level 78 Garchomp example.
func TestCalculateTraditionalStats(t *testing.T) {
	var (
		stats StatSpread
		err   error
	)
	stats, err = CalculateStats(species.ByID.Garchomp, 78, natures.ByName.Adamant,
		StatSpread{HP: 74, Attack: 190, Defense: 91, SpecialAttack: 48, SpecialDefense: 84, Speed: 23},
		StatSpread{HP: 24, Attack: 12, Defense: 30, SpecialAttack: 16, SpecialDefense: 23, Speed: 5},
		StatSpread{}, StatModeTraditional)
	assert.NoError(t, err)
	assert.Equal(t, StatSpread{HP: 289, Attack: 278, Defense: 193, SpecialAttack: 135, SpecialDefense: 171, Speed: 171}, stats)
}

// TestCalculateChampionsStats checks stat points, alignment, and HP calculation.
func TestCalculateChampionsStats(t *testing.T) {
	var (
		stats StatSpread
		err   error
	)
	stats, err = CalculateStats(species.ByID.Bulbasaur, 50, natures.ByName.Adamant, StatSpread{}, StatSpread{},
		StatSpread{HP: 2, Defense: 32, SpecialAttack: 32}, StatModeChampions)
	assert.NoError(t, err)
	assert.Equal(t, StatSpread{HP: 122, Attack: 75, Defense: 101, SpecialAttack: 105, SpecialDefense: 85, Speed: 65}, stats)
}

// TestCalculateNeutralNature leaves all five non-HP stats unmodified.
func TestCalculateNeutralNature(t *testing.T) {
	var (
		stats StatSpread
		err   error
	)
	stats, err = CalculateStats(species.ByID.Bulbasaur, 50, natures.ByName.Hardy, StatSpread{}, StatSpread{}, StatSpread{}, StatModeTraditional)
	assert.NoError(t, err)
	assert.Equal(t, StatSpread{HP: 105, Attack: 54, Defense: 54, SpecialAttack: 70, SpecialDefense: 70, Speed: 50}, stats)
}

// TestCalculateStatsRejectsInvalidBuilds enforces legal level, IV, EV, and Champions point ranges.
func TestCalculateStatsRejectsInvalidBuilds(t *testing.T) {
	var (
		stats StatSpread
		err   error
	)
	stats, err = CalculateStats(species.ByID.Bulbasaur, 0, natures.ByName.Hardy, StatSpread{}, StatSpread{}, StatSpread{}, StatModeTraditional)
	assert.Error(t, err)
	assert.Zero(t, stats)
	stats, err = CalculateStats(species.ByID.Bulbasaur, 50, natures.ByName.Hardy,
		StatSpread{HP: 253}, StatSpread{}, StatSpread{}, StatModeTraditional)
	assert.Error(t, err)
	assert.Zero(t, stats)
	stats, err = CalculateStats(species.ByID.Bulbasaur, 50, natures.ByName.Hardy,
		StatSpread{}, StatSpread{Speed: 32}, StatSpread{}, StatModeTraditional)
	assert.Error(t, err)
	assert.Zero(t, stats)
	stats, err = CalculateStats(species.ByID.Bulbasaur, 50, natures.ByName.Hardy,
		StatSpread{}, StatSpread{}, StatSpread{HP: 33}, StatModeChampions)
	assert.Error(t, err)
	assert.Zero(t, stats)
	stats, err = CalculateStats(species.ByID.Bulbasaur, 50, natures.ByName.Hardy,
		StatSpread{}, StatSpread{}, StatSpread{HP: 32, Attack: 32, Defense: 3}, StatModeChampions)
	assert.Error(t, err)
	assert.Zero(t, stats)
}
