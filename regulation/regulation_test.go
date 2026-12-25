package regulation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestHideOpponentHealthBuilderOption verifies the display rule is fixed by the regulation.
func TestHideOpponentHealthBuilderOption(t *testing.T) {
	var (
		custom *regulation.Regulation
		err    error
	)

	custom, err = regulation.NewRegulation().SetHideOpponentHealth(true).Build()
	assert.NoError(t, err)
	assert.True(t, custom.HidesOpponentHealth())
	assert.True(t, regulation.Champions().HidesOpponentHealth())
	assert.False(t, regulation.Traditional().HidesOpponentHealth())
}

// TestShowcaseMechanicPermissionsRoundTrip checks format flags for present and planned mechanics.
func TestShowcaseMechanicPermissionsRoundTrip(t *testing.T) {
	var (
		custom *regulation.Regulation
		err    error
	)

	custom, err = regulation.NewRegulation().EnableMegaEvolution().EnableZMoves().EnableDynamax().EnableTerastallization().Build()
	assert.NoError(t, err)
	assert.True(t, custom.MegaEvolutionEnabled())
	assert.True(t, custom.ZMovesEnabled())
	assert.True(t, custom.DynamaxEnabled())
	assert.True(t, custom.TerastallizationEnabled())
}
