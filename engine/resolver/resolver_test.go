package resolver_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

type fixedRandom struct {
	value int
}

type failingRandom struct{}

// Intn returns a fixed bounded value for deterministic resolver tests.
func (random fixedRandom) Intn(limit int) (value int, err error) {
	if limit == 24 {
		value = 1
		return
	}
	value = random.value % limit
	return
}

// Intn reports a random-source failure for error-propagation tests.
func (failingRandom) Intn(limit int) (value int, err error) {
	err = errors.New("random source failed")
	return
}

// TestResolveOrdersActionsAndRecordsKnockout verifies speed order, damage, fainting, and victory.
func TestResolveOrdersActionsAndRecordsKnockout(t *testing.T) {
	var (
		bulbasaur, squirtle *species.Species = species.ByID.Bulbasaur, species.ByID.Squirtle
		vineWhip, tackle    *moves.Move      = moves.ByID.Vinewhip, moves.ByID.Tackle
		state               engine.StateSnapshot
		actions             []engine.PlayerAction
	)

	state.Sides = []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}}
	state.Players = []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: bulbasaur, Moves: []*moves.Move{vineWhip}, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100}, HP: 100, MaxHP: 100}}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: squirtle, Moves: []*moves.Move{tackle}, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50}, HP: 1, MaxHP: 1}}},
	}

	actions = []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: vineWhip}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: tackle}},
	}

	var (
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		result         engine.Resolution
		err            error
	)

	result, err = battleResolver.Resolve(state, actions)

	assert.NoError(t, err)
	assert.Equal(t, "red", result.WinnerSideID)
	assert.Equal(t, "p1", result.WinnerID)
	assert.Len(t, result.Events, 3)
	assert.Equal(t, engine.EventMoveUsed, result.Events[0].Kind)
	assert.Equal(t, engine.EventPokemonFainted, result.Events[1].Kind)
	assert.Equal(t, engine.EventMoveFailed, result.Events[2].Kind)
	assert.Equal(t, 0, result.State.Players[1].Team[0].HP)
}

// TestResolveRecordsMiss verifies an inaccurate move can miss without changing target HP.
func TestResolveRecordsMiss(t *testing.T) {
	var (
		bulbasaur *species.Species = species.ByID.Bulbasaur
		squirtle  *species.Species = species.ByID.Squirtle
		fireBlast *moves.Move      = moves.ByID.Fireblast
		state     engine.StateSnapshot
	)

	state.Sides = []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}}
	state.Players = []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: bulbasaur, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100}, HP: 100, MaxHP: 100}}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: squirtle, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50}, HP: 100, MaxHP: 100}}},
	}

	var (
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: 99})
		result         engine.Resolution
		err            error
	)

	result, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: fireBlast}}})

	assert.NoError(t, err)
	assert.Len(t, result.Events, 1)
	assert.Equal(t, engine.EventMoveMissed, result.Events[0].Kind)
	assert.Equal(t, 100, result.State.Players[1].Team[0].HP)
}

// TestResolveSwitchesBeforeMoves verifies switching replaces the target before queued attacks land.
func TestResolveSwitchesBeforeMoves(t *testing.T) {
	var (
		bulbasaur *species.Species = species.ByID.Bulbasaur
		squirtle  *species.Species = species.ByID.Squirtle
		tackle    *moves.Move      = moves.ByID.Tackle
		state     engine.StateSnapshot
	)

	state.Sides = []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}}
	state.Players = []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{
			{Species: bulbasaur, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50}, HP: 100, MaxHP: 100},
			{Species: bulbasaur, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50}, HP: 100, MaxHP: 100},
		}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: squirtle, Moves: []*moves.Move{tackle}, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100}, HP: 100, MaxHP: 100}}},
	}

	var (
		actor   engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		target  engine.PokemonTarget = actor
		actions []engine.PlayerAction
	)

	actions = []engine.PlayerAction{
		{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: tackle, Target: &target}},
	}

	var (
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		result         engine.Resolution
		err            error
	)

	result, err = battleResolver.Resolve(state, actions)
	assert.NoError(t, err)
	assert.Len(t, result.Events, 2)
	assert.Equal(t, engine.EventPokemonSwitched, result.Events[0].Kind)
	assert.Equal(t, 1, result.Events[0].Target.TeamIndex)
	assert.Equal(t, engine.EventMoveUsed, result.Events[1].Kind)
	assert.Equal(t, 1, result.Events[1].Target.TeamIndex)
	assert.Less(t, result.State.Players[0].Team[1].HP, 100)
	assert.Equal(t, 1, result.State.Players[0].ActiveIndices[0])
}

// TestResolvePropagatesRandomSourceError verifies entropy errors abort resolution cleanly.
func TestResolvePropagatesRandomSourceError(t *testing.T) {
	var (
		actor engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red"}, {ID: "blue"}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Bulbasaur, Level: 50, Stats: engine.StatSpread{Speed: 50}, HP: 100, MaxHP: 100}}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Squirtle, HP: 100, MaxHP: 100}}},
			},
		}
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), failingRandom{})
		resolution     engine.Resolution
		err            error
	)

	resolution, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}}})
	assert.ErrorContains(t, err, "random source failed")
	assert.Empty(t, resolution.Events)
}
