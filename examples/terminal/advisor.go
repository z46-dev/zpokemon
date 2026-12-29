package main

import (
	"context"
	"fmt"
	"os"

	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/clembot/heuristic"
	"github.com/z46-dev/zpokemon/clembot/network"
	"github.com/z46-dev/zpokemon/clembot/neural"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// advisorForModel selects the heuristic by default or loads a saved battle model.
func advisorForModel(path string) (advisor clembot.Advisor, err error) {
	if path == "" {
		advisor = heuristic.New()
		return
	}

	var file *os.File
	if file, err = os.Open(path); err != nil { // #nosec G304 -- the terminal user explicitly selects a local model file.
		return
	}

	var model *network.Model
	model, err = network.Load(file)
	var closeErr error = file.Close()
	if err != nil {
		return
	}
	if closeErr != nil {
		err = closeErr
		return
	}

	advisor, err = neural.NewBattleAdvisor(model)
	return
}

// chooseAdvisorAction ranks legal moves and switches for one trainer request.
func chooseAdvisorAction(advisor clembot.Advisor, view engine.PlayerView, request engine.ActionRequest, phase engine.Phase) (action engine.Action, err error) {
	if advisor == nil {
		err = fmt.Errorf("trainer advisor is required")
		return
	}

	var candidates []engine.Action
	if candidates, err = advisorCandidates(request, phase); err != nil {
		return
	}

	var ranked []clembot.Suggestion
	if ranked, err = advisor.Rank(context.Background(), clembot.Decision{View: view, Request: request, Candidates: candidates}); err != nil {
		return
	}
	if len(ranked) == 0 {
		err = fmt.Errorf("trainer advisor returned no ranked actions for request %d", request.RequestID)
		return
	}
	action = ranked[0].Action
	return
}

// advisorCandidates builds the legal moves and switches available to one trainer request.
func advisorCandidates(request engine.ActionRequest, phase engine.Phase) (candidates []engine.Action, err error) {
	if phase == engine.PhaseAwaitingPivot || phase == engine.PhaseAwaitingReplacements || request.Active.HP <= 0 {
		for _, teamIndex := range request.Switches {
			candidates = append(candidates, engine.Action{Kind: engine.ActionSwitch, SwitchTo: teamIndex})
		}
	} else {
		for _, option := range request.Options {
			if option.Move == nil || option.PP.Current <= 0 && option.Move != moves.ByID.Struggle {
				continue
			}
			candidates = append(candidates, engine.Action{Kind: engine.ActionUseMove, Move: option.Move})
			if request.CanMegaEvolve {
				candidates = append(candidates, engine.Action{Kind: engine.ActionUseMove, Move: option.Move, MegaEvolve: true})
			}
			if request.CanUseZMove && engine.CanUseZMove(engine.StateSnapshot{Sides: []engine.Side{{ID: request.Actor.SideID}}}, request.Actor, request.Active, option.Move) {
				candidates = append(candidates, engine.Action{Kind: engine.ActionUseMove, Move: option.Move, UseZMove: true})
			}
		}
		for _, teamIndex := range request.Switches {
			candidates = append(candidates, engine.Action{Kind: engine.ActionSwitch, SwitchTo: teamIndex})
		}
	}

	if len(candidates) == 0 {
		err = fmt.Errorf("trainer request %d has no legal candidate actions", request.RequestID)
		return
	}
	return
}
