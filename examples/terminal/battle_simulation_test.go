package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestTerminalImmunityMessageNamesTheMoveAndTargetTypeContext verifies readable immunity evidence.
func TestTerminalImmunityMessageNamesTheMoveAndTargetTypeContext(t *testing.T) {
	var target engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: playerID, TeamIndex: 0}
	var view engine.PlayerView = engine.PlayerView{
		Player:    engine.ParticipantView{ID: playerID, Team: []engine.PokemonView{{Species: species.ByID.Salamencemega}}},
		Opponents: []engine.ParticipantView{{ID: aiID, Team: []engine.PokemonView{{Species: species.ByID.Gastrodon}}}},
	}
	var event engine.EventView = engine.EventView{
		Kind: engine.EventMoveImmune, Actor: engine.PokemonTarget{SideID: "blue", PlayerID: aiID, TeamIndex: 0}, Target: &target, Move: moves.ByID.Earthpower,
	}

	assert.Equal(t, "Gastrodon's Earth Power had no effect on Salamence-Mega", formatEvent(view, event))
}

// TestTerminalMoveMessageIncludesCriticalAndEffectivenessFeedback checks visible damage context.
func TestTerminalMoveMessageIncludesCriticalAndEffectivenessFeedback(t *testing.T) {
	var (
		actor  engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: playerID, TeamIndex: 0}
		target engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: aiID, TeamIndex: 0}
		view   engine.PlayerView    = engine.PlayerView{
			Player:    engine.ParticipantView{ID: playerID, Team: []engine.PokemonView{{Species: species.ByID.Meowscarada}}},
			Opponents: []engine.ParticipantView{{ID: aiID, Team: []engine.PokemonView{{Species: species.ByID.Charizard}}}},
		}
		event engine.EventView = engine.EventView{Kind: engine.EventMoveUsed, Actor: actor, Target: &target, Move: moves.ByID.Hydropump, Critical: true, Effectiveness: 2}
	)

	assert.Equal(t, "Meowscarada used Hydro Pump on Charizard · critical hit · super effective", formatEvent(view, event))

	event.Effectiveness = 0.5
	assert.Contains(t, formatEvent(view, event), "not very effective")
}

// TestTerminalShowcaseTeamsCanCompleteBattles exercises each roster against a different one.
func TestTerminalShowcaseTeamsCanCompleteBattles(t *testing.T) {
	var teams []demoTeam = demoTeams()
	for index, team := range teams {
		var battle *engine.Battle
		var err error
		battle, err = newBattleWithTeams(team, teams[(index+1)%len(teams)])
		if !assert.NoError(t, err, team.Name) {
			continue
		}

		assert.NoError(t, runTerminalBattleToEnd(battle), team.Name)
	}
}

// runTerminalBattleToEnd advances both showcase teams through actions, pivots, and replacements.
func runTerminalBattleToEnd(battle *engine.Battle) (err error) {
	for step := 0; step < 200; step++ {
		var view engine.PlayerView
		if view, err = battle.ViewFor(playerID); err != nil {
			return
		}

		switch view.Phase {
		case engine.PhaseAwaitingActions, engine.PhaseAwaitingPivot, engine.PhaseAwaitingReplacements:
			for _, participantID := range []string{playerID, aiID} {
				if view, err = battle.ViewFor(participantID); err != nil {
					return
				}

				for _, request := range view.Requests {
					var action engine.Action
					if view.Phase == engine.PhaseAwaitingPivot || request.Active.HP <= 0 {
						if len(request.Switches) == 0 {
							err = fmt.Errorf("%s has no replacement during %s", participantID, view.Phase)
							return
						}
						action = chooseAIReplacementAction(request)
					} else {
						action = chooseAIAction(request)
					}

					if _, err = battle.SubmitAction(engine.ActionResponse{RequestID: request.RequestID, PlayerID: participantID, Action: action}); err != nil {
						return
					}
				}
			}
		case engine.PhaseResolving:
			if err = battle.ResolveTurn(); err != nil {
				return
			}
		case engine.PhaseAwaitingPresentation:
			for _, participantID := range []string{playerID, aiID} {
				if _, err = battle.AcknowledgePresentation(participantID, view.Turn); err != nil {
					return
				}
			}
		case engine.PhaseFinished:
			return
		default:
			err = fmt.Errorf("unexpected battle phase %q", view.Phase)
			return
		}
	}

	err = fmt.Errorf("battle did not finish within 200 resolution steps")
	return
}
