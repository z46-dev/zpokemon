package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestResolveHealingDrainAndRecoil verifies generated recovery and recoil ratios.
func TestResolveHealingDrainAndRecoil(t *testing.T) {
	var (
		actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Recover, 50, 100, engine.StatSpread{SpecialAttack: 100, Speed: 50})
		foe   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 40})

		result engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Recover}, &sequenceRandom{values: []int{0}})
	)

	assert.Equal(t, 100, result.State.Players[0].Team[0].HP)
	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Gigadrain, 50, 100, engine.StatSpread{SpecialAttack: 100, Speed: 50})
	foe = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 40})
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Gigadrain}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, 93, result.State.Players[0].Team[0].HP)
	actor = mechanicPokemon(species.ByID.Charizard, moves.ByID.Flareblitz, 500, 500, engine.StatSpread{Attack: 100, Speed: 50})
	foe = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 40})
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flareblitz}, &sequenceRandom{values: []int{0, 0, 0, 99}})
	assert.Equal(t, 456, result.State.Players[0].Team[0].HP)
	assert.Empty(t, result.State.Players[1].Team[0].Status)
}

// TestResolveMultiHitProtectAndSubstitute covers multi-hit resolution and defensive volatiles.
func TestResolveMultiHitProtectAndSubstitute(t *testing.T) {
	var (
		actor  engine.Pokemon    = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Doubleslap, 100, 100, engine.StatSpread{Attack: 100, Speed: 50})
		foe    engine.Pokemon    = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 40})
		result engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Doubleslap}, &sequenceRandom{values: []int{0, 0, 0, 0, 0}})
	)

	assert.Equal(t, 2, result.Events[0].HitCount)
	assert.Equal(t, 12, result.Events[0].Amount)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Substitute, 100, 100, engine.StatSpread{Defense: 100, Speed: 100})
	foe = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 50})

	var (
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
		}
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), &sequenceRandom{values: []int{0, 0, 0, 0}})
		err            error
	)

	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Substitute}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &[]engine.PokemonTarget{{SideID: "red", PlayerID: "p1", TeamIndex: 0}}[0]}},
	}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, 75, result.State.Players[0].Team[0].HP)
	assert.Equal(t, 9, result.State.Players[0].Team[0].SubstituteHP)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Protect, 100, 100, engine.StatSpread{Defense: 100, Speed: 100})
	foe = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 50})
	state.Players[0].Team[0] = actor
	state.Players[1].Team[0] = foe
	state.Players[1].Team[0].Moves = []*moves.Move{moves.ByID.Tackle}

	var protectedTarget engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Protect}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &protectedTarget}},
	}); assert.NoError(t, err) {
		assert.Equal(t, 100, result.State.Players[0].Team[0].HP)
		assert.Equal(t, engine.EventMoveBlocked, result.Events[len(result.Events)-1].Kind)
	}
}
