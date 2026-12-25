package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/natures"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/regulation"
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

// TestCreatePokemonAppliesRequiredHeldItemForm checks Origin and Primal form setup from typed links.
func TestCreatePokemonAppliesRequiredHeldItemForm(t *testing.T) {
	var (
		pokemon Pokemon
		err     error
	)

	pokemon, err = createPokemon(PokemonConfig{Species: species.ByID.Dialga, Moves: []*moves.Move{moves.ByID.Tackle}, Item: items.ByID.Adamantcrystal, Level: 50}, StatModeTraditional, regulation.PPModeTraditional)
	assert.NoError(t, err)
	assert.Equal(t, species.ByID.Dialgaorigin, pokemon.Species)
	assert.Equal(t, species.ByID.Dialgaorigin.Abilities.Primary, pokemon.Ability)
	assert.Equal(t, species.ByID.Dialgaorigin.Types, pokemon.Types)

	pokemon, err = createPokemon(PokemonConfig{Species: species.ByID.Groudon, Moves: []*moves.Move{moves.ByID.Tackle}, Item: items.ByID.Redorb, Level: 50}, StatModeTraditional, regulation.PPModeTraditional)
	assert.NoError(t, err)
	assert.Equal(t, species.ByID.Groudonprimal, pokemon.Species)

	pokemon, err = createPokemon(PokemonConfig{Species: species.ByID.Silvally, Moves: []*moves.Move{moves.ByID.Tackle}, Item: items.ByID.Bugmemory, Level: 50}, StatModeTraditional, regulation.PPModeTraditional)
	assert.NoError(t, err)
	assert.Equal(t, species.ByID.Silvallybug, pokemon.Species)

	pokemon, err = createPokemon(PokemonConfig{Species: species.ByID.Charizard, Moves: []*moves.Move{moves.ByID.Tackle}, Item: items.ByID.Charizarditex, Level: 50}, StatModeTraditional, regulation.PPModeTraditional)
	assert.NoError(t, err)
	assert.Equal(t, species.ByID.Charizard, pokemon.Species)

	pokemon, err = createPokemon(PokemonConfig{Species: species.ByID.Genesect, Moves: []*moves.Move{moves.ByID.Tackle}, Item: items.ByID.Burndrive, Level: 50}, StatModeTraditional, regulation.PPModeTraditional)
	assert.NoError(t, err)
	assert.Equal(t, species.ByID.Genesectburn, pokemon.Species)

	pokemon, err = createPokemon(PokemonConfig{Species: species.ByID.Ogerpon, Moves: []*moves.Move{moves.ByID.Tackle}, Item: items.ByID.Cornerstonemask, Level: 50}, StatModeTraditional, regulation.PPModeTraditional)
	assert.NoError(t, err)
	assert.Equal(t, species.ByID.Ogerponcornerstone, pokemon.Species)

	pokemon, err = createPokemon(PokemonConfig{Species: species.ByID.Arceus, Moves: []*moves.Move{moves.ByID.Hydropump}, Item: items.ByID.Splashplate, Level: 50}, StatModeTraditional, regulation.PPModeTraditional)
	assert.NoError(t, err)
	assert.Equal(t, species.ByID.Arceuswater, pokemon.Species)
	assert.Equal(t, []types.Type{types.Water}, pokemon.Types)
	assert.Equal(t, abilities.ByID.Multitype, pokemon.Ability)
}

// TestCalculateChampionsStats checks stat points, alignment, and HP calculation.
func TestCalculateChampionsStats(t *testing.T) {
	var (
		stats StatSpread
		err   error
	)

	stats, err = CalculateStats(species.ByID.Bulbasaur, 50, natures.ByName.Adamant, StatSpread{}, StatSpread{}, StatSpread{HP: 2, Defense: 32, SpecialAttack: 32}, StatModeChampions)
	assert.NoError(t, err)
	assert.Equal(t, StatSpread{HP: 122, Attack: 75, Defense: 101, SpecialAttack: 105, SpecialDefense: 85, Speed: 65}, stats)
}

// TestCreatePokemonNormalizesChampionsLevel ensures move damage uses the format's level cap.
func TestCreatePokemonNormalizesChampionsLevel(t *testing.T) {
	var expectedStats StatSpread
	for _, level := range []uint8{1, 50, 100} {
		var (
			pokemon Pokemon
			err     error
		)

		if pokemon, err = createPokemon(PokemonConfig{
			Species: species.ByID.Bulbasaur,
			Moves:   []*moves.Move{moves.ByID.Tackle},
			Level:   level,
		}, StatModeChampions, regulation.PPModeChampions); !assert.NoError(t, err) {
			return
		}

		assert.Equal(t, uint8(50), pokemon.Level)
		if level == 1 {
			expectedStats = pokemon.Stats
		} else {
			assert.Equal(t, expectedStats, pokemon.Stats)
		}
	}
}

// TestCreatePokemonKeepsTraditionalLevel verifies traditional stats still scale with configured level.
func TestCreatePokemonKeepsTraditionalLevel(t *testing.T) {
	var (
		lowLevel  Pokemon
		highLevel Pokemon
		err       error
	)

	if lowLevel, err = createPokemon(PokemonConfig{
		Species: species.ByID.Bulbasaur,
		Moves:   []*moves.Move{moves.ByID.Tackle},
		Level:   1,
	}, StatModeTraditional, regulation.PPModeTraditional); !assert.NoError(t, err) {
		return
	}

	if highLevel, err = createPokemon(PokemonConfig{
		Species: species.ByID.Bulbasaur,
		Moves:   []*moves.Move{moves.ByID.Tackle},
		Level:   50,
	}, StatModeTraditional, regulation.PPModeTraditional); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, uint8(1), lowLevel.Level)
	assert.Equal(t, uint8(50), highLevel.Level)
	assert.Less(t, lowLevel.MaxHP, highLevel.MaxHP)
	assert.Less(t, lowLevel.Stats.Attack, highLevel.Stats.Attack)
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
	stats, err = CalculateStats(species.ByID.Bulbasaur, 50, natures.ByName.Hardy, StatSpread{HP: 253}, StatSpread{}, StatSpread{}, StatModeTraditional)
	assert.Error(t, err)
	assert.Zero(t, stats)
	stats, err = CalculateStats(species.ByID.Bulbasaur, 50, natures.ByName.Hardy, StatSpread{}, StatSpread{Speed: 32}, StatSpread{}, StatModeTraditional)
	assert.Error(t, err)
	assert.Zero(t, stats)
	stats, err = CalculateStats(species.ByID.Bulbasaur, 50, natures.ByName.Hardy, StatSpread{}, StatSpread{}, StatSpread{HP: 33}, StatModeChampions)
	assert.Error(t, err)
	assert.Zero(t, stats)
	stats, err = CalculateStats(species.ByID.Bulbasaur, 50, natures.ByName.Hardy, StatSpread{}, StatSpread{}, StatSpread{HP: 32, Attack: 32, Defense: 3}, StatModeChampions)
	assert.Error(t, err)
	assert.Zero(t, stats)
}
