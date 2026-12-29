package main

import (
	"context"
	"fmt"

	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

const (
	firstPlayerID  string = "red-player"
	secondPlayerID string = "blue-player"
)

type battleObserver func(clembot.Decision, []clembot.Suggestion) (err error)

// playBattle runs one complete public-API battle between an advisor and random play.
func playBattle(advisor clembot.Advisor, seed uint64, maxTurns int, available []speciesBuild) (advisorWon bool, draw bool, err error) {
	advisorWon, draw, err = playBattleObserved(advisor, seed, maxTurns, available, nil)
	return
}

// playBattleObserved runs one battle and reports advisor decisions to an optional observer.
func playBattleObserved(advisor clembot.Advisor, seed uint64, maxTurns int, available []speciesBuild, observer battleObserver) (advisorWon bool, draw bool, err error) {
	if maxTurns < 1 || maxTurns > 10_000 {
		err = fmt.Errorf("max turns must be between 1 and 10000")
		return
	}

	var (
		random *randomSource          = &randomSource{state: seed}
		rules  *regulation.Regulation = regulation.Champions()
		first  []engine.PokemonConfig
		second []engine.PokemonConfig
	)
	if first, err = randomTeam(random, available); err != nil {
		return
	}
	if second, err = randomTeam(random, available); err != nil {
		return
	}

	var game *engine.Battle
	game, err = engine.NewBattle(engine.Config{
		Regulation: rules,
		Resolver:   resolver.NewWithRandomSource(rules, random),
		Players: []engine.PlayerConfig{
			{ID: firstPlayerID, Name: "Advisor", Team: first},
			{ID: secondPlayerID, Name: "Random", Team: second},
		},
	})
	if err != nil {
		return
	}

	var modelPlayerID string = firstPlayerID
	if seed%2 == 1 {
		modelPlayerID = secondPlayerID
	}

	var (
		lastTurn  uint64
		lastPhase engine.Phase
	)
	for step := 0; step < maxTurns*8+32; step++ {
		var view engine.PlayerView
		if view, err = game.ViewFor(modelPlayerID); err != nil {
			return
		}
		lastTurn, lastPhase = view.Turn, view.Phase
		if view.Turn > uint64(maxTurns) {
			draw = true
			return
		}

		switch view.Phase {
		case engine.PhaseAwaitingActions, engine.PhaseAwaitingPivot, engine.PhaseAwaitingReplacements:
			if err = submitWindowActions(game, advisor, random, view.Phase, modelPlayerID, observer); err != nil {
				return
			}
		case engine.PhaseResolving:
			if err = game.ResolveTurn(); err != nil {
				return
			}
		case engine.PhaseAwaitingPresentation:
			for _, playerID := range []string{firstPlayerID, secondPlayerID} {
				if _, err = game.AcknowledgePresentation(playerID, view.Turn); err != nil {
					return
				}
			}
		case engine.PhaseFinished:
			advisorWon = view.WinnerSideID == sideForPlayer(modelPlayerID)
			draw = view.Draw
			return
		default:
			err = fmt.Errorf("unexpected battle phase %q", view.Phase)
			return
		}
	}

	err = fmt.Errorf("battle protocol did not finish within %d lifecycle steps (turn %d, phase %q)", maxTurns*8+32, lastTurn, lastPhase)
	return
}

// submitWindowActions obtains each participant's private requests and submits one action apiece.
func submitWindowActions(game *engine.Battle, advisor clembot.Advisor, random *randomSource, phase engine.Phase, modelPlayerID string, observer battleObserver) (err error) {
	for _, playerID := range []string{firstPlayerID, secondPlayerID} {
		var view engine.PlayerView
		if view, err = game.ViewFor(playerID); err != nil {
			return
		}

		for _, request := range view.Requests {
			var candidates []engine.Action
			if candidates, err = candidateActions(request, phase); err != nil {
				return
			}

			var action engine.Action
			if playerID == modelPlayerID && advisor != nil {
				var ranked []clembot.Suggestion
				var decision clembot.Decision = clembot.Decision{View: view, Request: request, Candidates: candidates}
				if ranked, err = advisor.Rank(context.Background(), decision); err != nil {
					return
				}
				if observer != nil {
					if err = observer(decision, ranked); err != nil {
						return
					}
				}
				action = ranked[0].Action
			} else if action, err = chooseRandomAction(random, candidates); err != nil {
				return
			}

			if _, err = game.SubmitAction(engine.ActionResponse{RequestID: request.RequestID, PlayerID: playerID, Action: action}); err != nil {
				return
			}
		}
	}

	return
}

// candidateActions creates the legal move and switch choices exposed by one request.
func candidateActions(request engine.ActionRequest, phase engine.Phase) (actions []engine.Action, err error) {
	if phase == engine.PhaseAwaitingPivot || phase == engine.PhaseAwaitingReplacements || request.Active.HP <= 0 {
		for _, teamIndex := range request.Switches {
			actions = append(actions, engine.Action{Kind: engine.ActionSwitch, SwitchTo: teamIndex})
		}
	} else {
		for _, option := range request.Options {
			if option.Move == nil || option.PP.Current <= 0 && option.Move != moves.ByID.Struggle {
				continue
			}
			actions = append(actions, engine.Action{Kind: engine.ActionUseMove, Move: option.Move})
			if request.CanMegaEvolve {
				actions = append(actions, engine.Action{Kind: engine.ActionUseMove, Move: option.Move, MegaEvolve: true})
			}
			if request.CanUseZMove {
				actions = append(actions, engine.Action{Kind: engine.ActionUseMove, Move: option.Move, UseZMove: true})
			}
		}
		for _, teamIndex := range request.Switches {
			actions = append(actions, engine.Action{Kind: engine.ActionSwitch, SwitchTo: teamIndex})
		}
	}

	if len(actions) == 0 {
		err = fmt.Errorf("request %d has no candidate actions", request.RequestID)
	}
	return
}

// chooseRandomAction selects one uniformly sampled candidate for the baseline advisor.
func chooseRandomAction(random *randomSource, actions []engine.Action) (action engine.Action, err error) {
	var index int
	if index, err = random.Intn(len(actions)); err != nil {
		return
	}
	action = actions[index]
	return
}

// sideForPlayer maps the configured participant to its public side identifier.
func sideForPlayer(playerID string) (sideID string) {
	if playerID == firstPlayerID {
		sideID = firstPlayerID
	} else {
		sideID = secondPlayerID
	}
	return
}
