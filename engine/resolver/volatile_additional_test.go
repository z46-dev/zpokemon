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

// TestResolveAttractUsesConfiguredGenderAndCanStopTheTargetAction checks infatuation's gender rule and action block.
func TestResolveAttractUsesConfiguredGenderAndCanStopTheTargetAction(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Clefairy, moves.ByID.Attract, 100, 100, engine.StatSpread{Speed: 60})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50})
		state    engine.StateSnapshot
		result   engine.Resolution
		err      error
	)

	attacker.Gender = engine.GenderMale
	defender.Gender = engine.GenderFemale
	state = mechanicState(attacker, defender)
	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Attract}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
	}); !assert.NoError(t, err) {
		return
	}

	assert.True(t, result.State.Players[1].Team[0].Volatile.Attracted)
	assert.Equal(t, 100, result.State.Players[1].Team[0].HP)
}

// TestResolveGhostCursePaysHalfMaxHPAndDamagesItsTargetAtResidual checks both sides of the ghost Curse mechanic.
func TestResolveGhostCursePaysHalfMaxHPAndDamagesItsTargetAtResidual(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Gastly, moves.ByID.Curse, 600, 1000, engine.StatSpread{Speed: 60})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Speed: 50})
		result   engine.Resolution
		err      error
	)

	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(mechanicState(attacker, defender), []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Curse},
	}}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, 100, result.State.Players[0].Team[0].HP)
	assert.Equal(t, 750, result.State.Players[1].Team[0].HP)
}

// TestResolveBideStoresDamageAndReturnsItTwice checks both charge turns and the eventual release.
func TestResolveBideStoresDamageAndReturnsItTwice(t *testing.T) {
	var (
		attacker       engine.Pokemon       = mechanicPokemon(species.ByID.Snorlax, moves.ByID.Bide, 1000, 1000, engine.StatSpread{Defense: 100, Speed: 60})
		defender       engine.Pokemon       = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Attack: 100, Speed: 50})
		state          engine.StateSnapshot = mechanicState(attacker, defender)
		battleResolver *resolver.Resolver   = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		bideActor      engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		foeActor       engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		result         engine.Resolution
		err            error
	)

	for turn := 0; turn < 2; turn++ {
		if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
			{PlayerID: "p1", Actor: bideActor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bide}},
			{PlayerID: "p2", Actor: foeActor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &bideActor}},
		}); !assert.NoError(t, err) {
			return
		}

		state = result.State
	}

	var hpBeforeRelease int = state.Players[1].Team[0].HP
	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: bideActor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bide},
	}}); !assert.NoError(t, err) {
		return
	}

	assert.Less(t, result.State.Players[1].Team[0].HP, hpBeforeRelease)
	assert.Equal(t, moves.ByID.Bide, result.Events[0].Move)
	assert.Greater(t, result.Events[0].Amount, 0)
}

// mechanicState builds a one-on-one state for focused effect tests.
func mechanicState(attacker, defender engine.Pokemon) (state engine.StateSnapshot) {
	state = engine.StateSnapshot{
		Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
		Players: []engine.Player{
			{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
			{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
		},
	}

	return
}
