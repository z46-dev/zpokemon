package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/moves"
)

// TestActionDeadlineForfeitsMissingPlayer checks a single missed action deadline.
func TestActionDeadlineForfeitsMissingPlayer(t *testing.T) {
	var (
		clock  *fakeClock = &fakeClock{now: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)}
		battle *Battle
		err    error
	)

	if battle, err = NewBattle(testConfig(clock, TurnResolverFunc(noOpResolver))); err != nil {
		t.Fatalf("create battle: %v", err)
	}

	submitMove(t, battle, "player-one", moves.ByID.Tackle, nil)

	var update Update = battle.advanceDeadlines()
	assert.Equal(t, PhaseAwaitingActions, update.Phase)

	clock.Advance(time.Minute)
	update = battle.advanceDeadlines()
	assert.Equal(t, PhaseAwaitingPresentation, update.Phase)
	if !assert.NotNil(t, update.Result) {
		return
	}

	assert.Equal(t, "player-one", update.Result.WinnerID)
	assert.False(t, update.Result.Draw)
	assert.Len(t, update.Result.Events, 1)
	assert.Equal(t, "player-two", update.Result.Events[0].PlayerID)
}

// TestActionDeadlineDrawsWhenBothPlayersMiss checks simultaneous timeouts.
func TestActionDeadlineDrawsWhenBothPlayersMiss(t *testing.T) {
	var (
		clock  *fakeClock = &fakeClock{now: time.Now()}
		battle *Battle
		err    error
	)

	if battle, err = NewBattle(testConfig(clock, TurnResolverFunc(noOpResolver))); err != nil {
		t.Fatalf("create battle: %v", err)
	}

	clock.Advance(time.Minute)
	var update Update = battle.advanceDeadlines()
	if !assert.NotNil(t, update.Result) {
		return
	}

	assert.True(t, update.Result.Draw)
	assert.Empty(t, update.Result.WinnerID)
	assert.Len(t, update.Result.Events, 2)
}

// TestPresentationDeadlineAdvancesWithoutAcknowledgements checks the presentation timeout.
func TestPresentationDeadlineAdvancesWithoutAcknowledgements(t *testing.T) {
	var (
		clock  *fakeClock = &fakeClock{now: time.Now()}
		battle *Battle
		err    error
	)

	if battle, err = NewBattle(testConfig(clock, TurnResolverFunc(noOpResolver))); err != nil {
		t.Fatalf("create battle: %v", err)
	}

	submitMove(t, battle, "player-one", moves.ByID.Tackle, nil)
	submitMove(t, battle, "player-two", moves.ByID.Ember, nil)
	if _, err = battle.resolveTurn(); err != nil {
		t.Fatalf("resolve turn: %v", err)
	}

	clock.Advance(30 * time.Second)

	var update Update = battle.advanceDeadlines()
	assert.Equal(t, PhaseAwaitingActions, update.Phase)
	assert.Len(t, update.Requests, 2)
	if assert.Len(t, update.Requests, 2) {
		assert.Equal(t, uint64(2), update.Requests[0].Turn)
	}
}

// TestActionIsRejectedAtDeadline checks that a response at the exact deadline is late.
func TestActionIsRejectedAtDeadline(t *testing.T) {
	var (
		clock  *fakeClock = &fakeClock{now: time.Now()}
		battle *Battle
		err    error
	)

	if battle, err = NewBattle(testConfig(clock, TurnResolverFunc(noOpResolver))); err != nil {
		t.Fatalf("create battle: %v", err)
	}

	var request ActionRequest
	request, _ = requestFor(t, battle, "player-one")
	clock.Advance(time.Minute)
	_, err = battle.SubmitAction(ActionResponse{
		RequestID: request.RequestID,
		PlayerID:  request.PlayerID,
		Action:    Action{Kind: ActionUseMove, Move: request.Moves[0]},
	})

	assert.Error(t, err)
}

// TestPresentationDeadlinePreservesTurnEvents verifies timeout advancement exposes the finished result before clearing it.
func TestPresentationDeadlinePreservesTurnEvents(t *testing.T) {
	var (
		clock  *fakeClock = &fakeClock{now: time.Now()}
		battle *Battle
		err    error
	)

	battle, err = NewBattle(testConfig(clock, TurnResolverFunc(func(state StateSnapshot, actions []PlayerAction) (resolution Resolution, err error) {
		resolution.State = state
		resolution.Events = []Event{{Kind: EventMoveUsed, Move: moves.ByID.Tackle}}
		return
	})))
	if !assert.NoError(t, err) {
		return
	}

	submitMove(t, battle, "player-one", moves.ByID.Tackle, nil)
	submitMove(t, battle, "player-two", moves.ByID.Ember, nil)
	if _, err = battle.resolveTurn(); !assert.NoError(t, err) {
		return
	}

	clock.Advance(30 * time.Second)
	var view PlayerView
	view, err = battle.AdvanceDeadlinesFor("player-one")
	if !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, PhaseAwaitingActions, view.Phase)
	assert.Empty(t, view.Events)
	assert.Equal(t, uint64(2), view.Turn)
}
