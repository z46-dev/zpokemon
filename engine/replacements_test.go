package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestKnockoutReplacementDoesNotConsumeRegularTurn verifies forced and voluntary switches occupy separate choices.
func TestKnockoutReplacementDoesNotConsumeRegularTurn(t *testing.T) {
	var (
		resolvedActions []PlayerAction
		turnResolver    TurnResolver = TurnResolverFunc(func(state StateSnapshot, actions []PlayerAction) (resolution Resolution, err error) {
			resolution.State = state
			if state.Turn == 1 {
				resolution.State.Players[1].Team[0].HP = 0
				return
			}

			for _, action := range actions {
				resolvedActions = append(resolvedActions, action)
				if action.Action.Kind == ActionSwitch {
					for playerIndex := range resolution.State.Players {
						if resolution.State.Players[playerIndex].ID == action.PlayerID {
							for activeSlot, teamIndex := range resolution.State.Players[playerIndex].ActiveIndices {
								if teamIndex == action.Actor.TeamIndex {
									resolution.State.Players[playerIndex].ActiveIndices[activeSlot] = action.Action.SwitchTo
								}
							}
						}
					}
				}
			}
			return
		})
		battle *Battle
		err    error
	)

	if battle, err = NewBattle(Config{
		Regulation: regulation.Champions(),
		Resolver:   turnResolver,
		Players: []PlayerConfig{
			{ID: "player-one", Team: []PokemonConfig{
				{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50},
				{Species: species.ByID.Pikachu, Moves: []*moves.Move{moves.ByID.Quickattack}, Level: 50},
			}},
			{ID: "player-two", Team: []PokemonConfig{
				{Species: species.ByID.Squirtle, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50},
				{Species: species.ByID.Wartortle, Moves: []*moves.Move{moves.ByID.Watergun}, Level: 50},
			}},
		},
	}); !assert.NoError(t, err) {
		return
	}

	for _, request := range battle.requestsSnapshot() {
		submitTestAction(t, battle, request, Action{Kind: ActionUseMove, Move: request.Moves[0]})
	}

	var turnResult TurnResult
	turnResult, err = battle.resolveTurn()
	if !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, uint64(1), turnResult.Turn)
	acknowledgeTestPresentation(t, battle, "player-one", turnResult.Turn)
	acknowledgeTestPresentation(t, battle, "player-two", turnResult.Turn)

	var requests []ActionRequest = battle.requestsSnapshot()
	if !assert.Equal(t, PhaseAwaitingReplacements, battlePhase(battle)) || !assert.Len(t, requests, 1) {
		return
	}

	assert.Equal(t, "player-two", requests[0].PlayerID)
	assert.Equal(t, uint64(2), requests[0].Turn)
	assert.Equal(t, []int{1}, requests[0].Switches)
	submitTestAction(t, battle, requests[0], Action{Kind: ActionSwitch, SwitchTo: 1})
	turnResult, err = battle.resolveTurn()
	if !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, uint64(2), turnResult.Turn)
	acknowledgeTestPresentation(t, battle, "player-one", turnResult.Turn)
	acknowledgeTestPresentation(t, battle, "player-two", turnResult.Turn)
	resolvedActions = nil
	requests = battle.requestsSnapshot()
	if !assert.Equal(t, PhaseAwaitingActions, battlePhase(battle)) || !assert.Len(t, requests, 2) {
		return
	}

	for _, request := range requests {
		assert.Equal(t, uint64(2), request.Turn)
		assert.Greater(t, request.Active.HP, 0)
		if request.PlayerID == "player-one" {
			submitTestAction(t, battle, request, Action{Kind: ActionSwitch, SwitchTo: 1})
		} else {
			submitTestAction(t, battle, request, Action{Kind: ActionUseMove, Move: request.Moves[0]})
		}
	}

	turnResult, err = battle.resolveTurn()
	if !assert.NoError(t, err) {
		return
	}

	var state StateSnapshot
	state, _, _ = battle.snapshot()
	assert.Equal(t, 1, state.Players[1].ActiveIndices[0])
	assert.Len(t, resolvedActions, 2)
	assert.Equal(t, ActionSwitch, resolvedActions[0].Action.Kind)
	assert.Equal(t, ActionUseMove, resolvedActions[1].Action.Kind)
}

// TestForcedReplacementDoesNotTickStatusBeforeTheTurn verifies replacements do not advance residual effects.
func TestForcedReplacementDoesNotTickStatusBeforeTheTurn(t *testing.T) {
	var (
		turnResolver TurnResolver = TurnResolverFunc(noOpResolver)
		battle       *Battle
		err          error
	)
	battle, err = NewBattle(Config{
		Regulation: regulation.Champions(),
		Resolver:   turnResolver,
		Players: []PlayerConfig{
			{ID: "p1", Team: []PokemonConfig{{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50}}},
			{ID: "p2", Team: []PokemonConfig{
				{Species: species.ByID.Squirtle, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50},
				{Species: species.ByID.Wartortle, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50},
			}},
		},
	})
	if !assert.NoError(t, err) {
		return
	}

	battle.mutex.Lock()
	battle.state.Players[1].Team[0].HP = 0
	battle.state.Players[1].Team[1].Status = moves.StatusBurn
	battle.state.Players[1].Team[1].HP = 100
	battle.state.Players[1].Team[1].MaxHP = 160
	battle.mutex.Unlock()
	if !assert.True(t, battle.startReplacementWindow(battle.clock.Now())) {
		return
	}

	var request ActionRequest = battle.requestsSnapshot()[0]
	submitTestAction(t, battle, request, Action{Kind: ActionSwitch, SwitchTo: 1})
	var result TurnResult
	result, err = battle.resolveTurn()
	if !assert.NoError(t, err) {
		return
	}

	var state StateSnapshot
	state, _, _ = battle.snapshot()
	assert.Equal(t, 100, state.Players[1].Team[1].HP)
	assert.Len(t, result.Events, 1)
	assert.Equal(t, 1, state.Players[1].ActiveIndices[0])
	assert.Equal(t, EventPokemonSwitched, result.Events[0].Kind)
}

// TestForcedReplacementEventsRemainVisibleThroughTheFollowingTurn verifies switch events survive their animation phase.
func TestForcedReplacementEventsRemainVisibleThroughTheFollowingTurn(t *testing.T) {
	var (
		battle *Battle
		err    error
		rules  *regulation.Regulation
	)

	rules, err = regulation.NewRegulation().SetFormat(regulation.SinglesFormat()).Build()
	if !assert.NoError(t, err) {
		return
	}

	battle, err = NewBattle(Config{
		Clock:      &fakeClock{now: time.Now()},
		Resolver:   TurnResolverFunc(noOpResolver),
		Regulation: rules,
		Players: []PlayerConfig{
			{ID: "player-one", Team: []PokemonConfig{{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50}, {Species: species.ByID.Ivysaur, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50}}},
			{ID: "player-two", Team: []PokemonConfig{{Species: species.ByID.Charmander, Moves: []*moves.Move{moves.ByID.Ember}, Level: 50}, {Species: species.ByID.Charmeleon, Moves: []*moves.Move{moves.ByID.Ember}, Level: 50}}},
		},
	})
	if !assert.NoError(t, err) {
		return
	}

	battle.mutex.Lock()
	battle.state.Players[1].Team[0].HP = 0
	battle.mutex.Unlock()
	if !assert.True(t, battle.startReplacementWindow(battle.clock.Now())) {
		return
	}

	var request ActionRequest = battle.requestsSnapshot()[0]
	submitTestAction(t, battle, request, Action{Kind: ActionSwitch, SwitchTo: 1})
	var result TurnResult
	result, err = battle.resolveTurn()
	if !assert.NoError(t, err) {
		return
	}

	assert.Len(t, result.Events, 1)
	assert.Equal(t, EventPokemonSwitched, result.Events[0].Kind)
	acknowledgeTestPresentation(t, battle, "player-one", result.Turn)
	acknowledgeTestPresentation(t, battle, "player-two", result.Turn)

	var requests []ActionRequest = battle.requestsSnapshot()
	if !assert.Equal(t, PhaseAwaitingActions, battlePhase(battle)) || !assert.Len(t, requests, 2) {
		return
	}

	for _, actionRequest := range requests {
		submitTestAction(t, battle, actionRequest, Action{Kind: ActionUseMove, Move: actionRequest.Moves[0]})
	}

	result, err = battle.resolveTurn()
	if !assert.NoError(t, err) {
		return
	}

	assert.Len(t, result.Events, 1)
	assert.Equal(t, EventPokemonSwitched, result.Events[0].Kind)
	var state StateSnapshot
	state, _, _ = battle.snapshot()
	assert.Equal(t, 133, state.Players[1].Team[1].HP)
}

// TestPivotChoiceRejectsResponsesFromOtherPlayers verifies only the pivoting player controls its replacement.
func TestPivotChoiceRejectsResponsesFromOtherPlayers(t *testing.T) {
	var (
		battle *Battle
		err    error
	)

	battle, err = NewBattle(testConfig(&fakeClock{now: time.Now()}, TurnResolverFunc(noOpResolver)))
	if !assert.NoError(t, err) {
		return
	}

	var (
		actor     PokemonTarget = PokemonTarget{SideID: "player-one", PlayerID: "player-one", TeamIndex: 0}
		remaining []PlayerAction
	)

	battle.mutex.Lock()
	if !assert.True(t, battle.startPivotWindow(actor, remaining, battle.clock.Now())) {
		battle.mutex.Unlock()
		return
	}

	var request ActionRequest = battle.requests[0]
	battle.mutex.Unlock()

	_, err = battle.SubmitAction(ActionResponse{RequestID: request.RequestID, PlayerID: "player-two", Action: Action{Kind: ActionSwitch, SwitchTo: 1}})
	assert.ErrorContains(t, err, "only the pivoting player")
}

// submitTestAction submits one request response and fails the test on validation errors.
func submitTestAction(t *testing.T, battle *Battle, request ActionRequest, action Action) {
	t.Helper()
	if _, err := battle.SubmitAction(ActionResponse{RequestID: request.RequestID, PlayerID: request.PlayerID, Action: action}); err != nil {
		t.Fatal(err)
	}
}

// acknowledgeTestPresentation advances one participant through the current presentation.
func acknowledgeTestPresentation(t *testing.T, battle *Battle, playerID string, turn uint64) {
	t.Helper()
	if _, err := battle.acknowledgePresentation(playerID, turn); err != nil {
		t.Fatal(err)
	}
}

// battlePhase returns the current lifecycle phase for assertions.
func battlePhase(battle *Battle) (phase Phase) {
	_, phase, _ = battle.snapshot()
	return
}
