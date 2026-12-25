package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// TestLegendPlateChangesArceusAndJudgmentToTheBestAttackType checks the Legends-specific move behavior.
func TestLegendPlateChangesArceusAndJudgmentToTheBestAttackType(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Arceus, moves.ByID.Judgment, 500, 500, engine.StatSpread{SpecialAttack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Charizard, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
	)

	attacker.Ability = abilities.ByID.Multitype
	attacker.Item = items.ByID.Legendplate

	var (
		result engine.Resolution = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Judgment}, fixedRandom{})
		arceus engine.Pokemon    = result.State.Players[0].Team[0]
	)

	assert.Equal(t, []types.Type{types.Rock}, arceus.Types)
	assert.Contains(t, result.Events, engine.Event{Kind: engine.EventPokemonTypeChanged, Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Target: &engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Move: moves.ByID.Judgment, Types: []types.Type{types.Rock}})

	var foundMoveEvent bool
	for _, event := range result.Events {
		if event.Kind == engine.EventMoveUsed {
			foundMoveEvent = true
			assert.Equal(t, types.Rock, event.Move.Type)

			var (
				multiplier float64
				err        error
			)

			multiplier, err = types.Effectiveness(event.Move.Type, defender.Species.Types...)
			assert.NoError(t, err)
			assert.Equal(t, 4.0, multiplier)
		}
	}

	assert.True(t, foundMoveEvent)
}
