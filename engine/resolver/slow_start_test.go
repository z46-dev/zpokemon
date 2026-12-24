package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestSlowStartReducesPhysicalDamageAndTicksFromEntry verifies its entry timer and damage effect.
func TestSlowStartReducesPhysicalDamageAndTicksFromEntry(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Regigigas, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 150, Speed: 120})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Defense: 100, Speed: 50})
		baseline engine.Resolution
		result   engine.Resolution
	)

	attacker.Ability = abilities.ByID.Slowstart
	baseline = resolveOneMove(t, mechanicPokemon(species.ByID.Regigigas, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 150, Speed: 120}), defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})

	assert.Less(t, moveDamage(result), moveDamage(baseline))
	assert.Equal(t, uint8(4), result.State.Players[0].Team[0].SlowStartTurns)
}

// TestSlowStartHalvesSpeedForActionOrdering verifies its speed penalty before the first turn.
func TestSlowStartHalvesSpeedForActionOrdering(t *testing.T) {
	var (
		actor engine.Pokemon       = mechanicPokemon(species.ByID.Regigigas, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, Speed: 220})
		foe   engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, Speed: 150})
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
		}
		result         engine.Resolution
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		err            error
	)

	state.Players[0].Team[0].Ability = abilities.ByID.Slowstart

	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
	}); err != nil {
		t.Fatalf("resolve Slow Start action order: %v", err)
	}

	for _, event := range result.Events {
		if event.Kind == engine.EventMoveUsed {
			assert.Equal(t, "p2", event.PlayerID)
			return
		}
	}

	t.Fatal("expected a move to resolve")
}
