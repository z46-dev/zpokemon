package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/clembot/heuristic"
	"github.com/z46-dev/zpokemon/clembot/network"
	"github.com/z46-dev/zpokemon/clembot/neural"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestAdvisorForModelUsesHeuristicByDefault verifies the ordinary terminal opponent policy.
func TestAdvisorForModelUsesHeuristicByDefault(t *testing.T) {
	var advisor clembot.Advisor
	var err error
	if advisor, err = advisorForModel(""); !assert.NoError(t, err) {
		return
	}
	assert.IsType(t, (*heuristic.Advisor)(nil), advisor)
}

// TestChooseAdvisorActionOffersTheAvailableFireZMove checks legal gimmick candidates reach the shared policy.
func TestChooseAdvisorActionOffersTheAvailableFireZMove(t *testing.T) {
	var (
		game   *terminalBattle
		view   engine.PlayerView
		action engine.Action
		err    error
	)
	if game, err = newTerminalBattle(); !assert.NoError(t, err) {
		return
	}
	if view, err = game.battle.ViewFor(aiID); !assert.NoError(t, err) {
		return
	}
	if !assert.NotEmpty(t, view.Requests) {
		return
	}
	var request engine.ActionRequest = view.Requests[0]
	if request.Active.Species == nil || request.Active.Species != species.ByID.Cinderace {
		return
	}
	if !assert.True(t, request.CanUseZMove) {
		return
	}
	assert.True(t, engine.CanUseZMove(engine.StateSnapshot{Sides: []engine.Side{{ID: request.Actor.SideID}}}, request.Actor, request.Active, moves.ByID.Pyroball))
	var candidates []engine.Action
	if candidates, err = advisorCandidates(request, view.Phase); !assert.NoError(t, err) {
		return
	}
	assert.Contains(t, candidates, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Pyroball, UseZMove: true})
	if action, err = chooseAdvisorAction(heuristic.New(), view, request, view.Phase); !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, engine.ActionUseMove, action.Kind)
	assert.NotNil(t, action.Move)
}

// TestAdvisorForModelLoadsSavedNeuralWeights verifies a model path selects the neural advisor.
func TestAdvisorForModelLoadsSavedNeuralWeights(t *testing.T) {
	var (
		model *network.Model
		file  *os.File
		err   error
	)
	if model, err = neural.NewBattleModel(41); !assert.NoError(t, err) {
		return
	}
	if file, err = os.Create(filepath.Join(t.TempDir(), "model.json")); !assert.NoError(t, err) {
		return
	}
	if err = model.Save(file); !assert.NoError(t, err) {
		file.Close()
		return
	}
	if err = file.Close(); !assert.NoError(t, err) {
		return
	}

	var advisor clembot.Advisor
	if advisor, err = advisorForModel(file.Name()); !assert.NoError(t, err) {
		return
	}
	assert.IsType(t, (*neural.Advisor)(nil), advisor)
}
