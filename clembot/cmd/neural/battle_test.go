package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestSideForPlayerMatchesLegacyBattleSideIDs protects win/loss scoring from side-ID mismatches.
func TestSideForPlayerMatchesLegacyBattleSideIDs(t *testing.T) {
	assert.Equal(t, firstPlayerID, sideForPlayer(firstPlayerID))
	assert.Equal(t, secondPlayerID, sideForPlayer(secondPlayerID))
}

// TestCandidateActionsKeepsStruggleWhenEveryMoveSlotIsEmptyPP ensures the engine fallback remains selectable.
func TestCandidateActionsKeepsStruggleWhenEveryMoveSlotIsEmptyPP(t *testing.T) {
	var (
		request engine.ActionRequest = engine.ActionRequest{
			RequestID: 1,
			Active:    engine.Pokemon{HP: 100},
			Options:   []engine.MoveOption{{Move: moves.ByID.Struggle}},
		}
		actions []engine.Action
		err     error
	)

	actions, err = candidateActions(request, engine.PhaseAwaitingActions)
	if !assert.NoError(t, err) {
		return
	}
	if assert.Len(t, actions, 1) {
		assert.Same(t, moves.ByID.Struggle, actions[0].Move)
		assert.Equal(t, engine.ActionUseMove, actions[0].Kind)
	}
}

// TestUsableMoveIncludesGeneratedWeightCallbackMoves checks the neural team pool accepts resolver-backed moves.
func TestUsableMoveIncludesGeneratedWeightCallbackMoves(t *testing.T) {
	assert.True(t, usableMove(moves.ByID.Grassknot))
	assert.True(t, usableMove(moves.ByID.Lowkick))
	assert.True(t, usableMove(moves.ByID.Heavyslam))
	assert.True(t, usableMove(moves.ByID.Heatcrash))
}

// TestPlayBattleCountsTurnLimitAsDraw prevents a long match from aborting population evaluation.
func TestPlayBattleCountsTurnLimitAsDraw(t *testing.T) {
	var (
		available []speciesBuild
		modelWon  bool
		draw      bool
		err       error
	)
	available, err = availableSpecies(regulation.Champions())
	if !assert.NoError(t, err) {
		return
	}
	modelWon, draw, err = playBattle(nil, 91, 1, available)
	if !assert.NoError(t, err) {
		return
	}
	assert.False(t, modelWon)
	assert.True(t, draw)
}
