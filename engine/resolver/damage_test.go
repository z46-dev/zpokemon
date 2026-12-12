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

// TestResolveDamageMatchesExpectedRolls checks stats, level, STAB, type, and random damage inputs.
func TestResolveDamageMatchesExpectedRolls(t *testing.T) {
	var cases = []struct {
		name            string
		attackerSpecies *species.Species
		defenderSpecies *species.Species
		move            *moves.Move
		attackerStats   engine.StatSpread
		defenderStats   engine.StatSpread
		randomRoll      int
		expectedDamage  int
	}{
		{
			name:            "physical neutral damage uses Attack and Defense",
			attackerSpecies: species.ByID.Bulbasaur,
			defenderSpecies: species.ByID.Squirtle,
			move:            moves.ByID.Tackle,
			attackerStats:   engine.StatSpread{Attack: 100, SpecialAttack: 1},
			defenderStats:   engine.StatSpread{Defense: 100, SpecialDefense: 1},
			randomRoll:      0,
			expectedDamage:  16,
		},
		{
			name:            "special STAB super-effective damage uses Special Attack and Special Defense",
			attackerSpecies: species.ByID.Squirtle,
			defenderSpecies: species.ByID.Charizard,
			move:            moves.ByID.Watergun,
			attackerStats:   engine.StatSpread{Attack: 1, SpecialAttack: 100},
			defenderStats:   engine.StatSpread{Defense: 1, SpecialDefense: 100},
			randomRoll:      0,
			expectedDamage:  48,
		},
		{
			name:            "maximum random roll",
			attackerSpecies: species.ByID.Bulbasaur,
			defenderSpecies: species.ByID.Squirtle,
			move:            moves.ByID.Tackle,
			attackerStats:   engine.StatSpread{Attack: 100},
			defenderStats:   engine.StatSpread{Defense: 100},
			randomRoll:      15,
			expectedDamage:  19,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var (
				state engine.StateSnapshot = engine.StateSnapshot{
					Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
					Players: []engine.Player{
						{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: testCase.attackerSpecies, Moves: []*moves.Move{testCase.move}, Level: 50, Stats: testCase.attackerStats, HP: 1000, MaxHP: 1000}}},
						{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: testCase.defenderSpecies, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50, Stats: testCase.defenderStats, HP: 1000, MaxHP: 1000}}},
					},
				}
				battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: testCase.randomRoll})
				result         engine.Resolution
				err            error
			)

			if result, err = battleResolver.Resolve(state, []engine.PlayerAction{{
				PlayerID: "p1",
				Actor:    engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0},
				Action:   engine.Action{Kind: engine.ActionUseMove, Move: testCase.move},
			}}); !assert.NoError(t, err) {
				return
			}

			assert.Equal(t, engine.EventMoveUsed, result.Events[0].Kind)
			assert.Equal(t, testCase.expectedDamage, result.Events[0].Amount)
			assert.Equal(t, 1000-testCase.expectedDamage, result.State.Players[1].Team[0].HP)
		})
	}
}

// TestResolveLaserFocusForcesCriticalDamage verifies a focused attack uses the critical damage modifier.
func TestResolveLaserFocusForcesCriticalDamage(t *testing.T) {
	var (
		attacker engine.Pokemon = engine.Pokemon{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50, Stats: engine.StatSpread{Attack: 100}, HP: 1000, MaxHP: 1000}
		defender engine.Pokemon = engine.Pokemon{Species: species.ByID.Squirtle, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50, Stats: engine.StatSpread{Defense: 100}, HP: 1000, MaxHP: 1000}
		state    engine.StateSnapshot
		result   engine.Resolution
		err      error
	)

	attacker.Volatile.LaserFocus = true
	state = engine.StateSnapshot{
		Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
		Players: []engine.Player{
			{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
			{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
		},
	}

	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle},
	}}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, 24, result.Events[0].Amount)
	assert.True(t, result.Events[0].Critical)
}

// TestResolveMovePriorityPrecedesSpeed verifies a positive move priority beats higher Speed.
func TestResolveMovePriorityPrecedesSpeed(t *testing.T) {
	var (
		quickAttack *moves.Move          = moves.ByID.Quickattack
		tackle      *moves.Move          = moves.ByID.Tackle
		state       engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{quickAttack}, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, Speed: 1}, HP: 1000, MaxHP: 1000}}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Squirtle, Moves: []*moves.Move{tackle}, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, Speed: 500}, HP: 1000, MaxHP: 1000}}},
			},
		}
		actions []engine.PlayerAction = []engine.PlayerAction{
			{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: quickAttack}},
			{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: tackle}},
		}
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		result         engine.Resolution
		err            error
	)

	assert.Equal(t, 1, quickAttack.Priority)
	if result, err = battleResolver.Resolve(state, actions); !assert.NoError(t, err) {
		return
	}

	if assert.Len(t, result.Events, 2) {
		assert.Equal(t, "p1", result.Events[0].PlayerID)
		assert.Equal(t, "p2", result.Events[1].PlayerID)
	}
}

// TestResolveHigherMovePriorityPrecedesLowerPriority verifies +2 acts before +1 regardless of Speed.
func TestResolveHigherMovePriorityPrecedesLowerPriority(t *testing.T) {
	var (
		extremeSpeed *moves.Move          = moves.ByID.Extremespeed
		quickAttack  *moves.Move          = moves.ByID.Quickattack
		state        engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{extremeSpeed}, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, Speed: 1}, HP: 1000, MaxHP: 1000}}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Squirtle, Moves: []*moves.Move{quickAttack}, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, Speed: 500}, HP: 1000, MaxHP: 1000}}},
			},
		}
		actions []engine.PlayerAction = []engine.PlayerAction{
			{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: extremeSpeed}},
			{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: quickAttack}},
		}
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		result         engine.Resolution
		err            error
	)

	assert.Equal(t, 2, extremeSpeed.Priority)
	assert.Equal(t, 1, quickAttack.Priority)

	if result, err = battleResolver.Resolve(state, actions); !assert.NoError(t, err) {
		return
	}

	if assert.Len(t, result.Events, 2) {
		assert.Equal(t, "p1", result.Events[0].PlayerID)
		assert.Equal(t, "p2", result.Events[1].PlayerID)
	}
}
