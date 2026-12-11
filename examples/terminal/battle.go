package main

import (
	"fmt"

	"github.com/rivo/tview"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

const (
	playerID string = "player"
	aiID     string = "trainer"
)

// terminalBattle owns the interactive widgets and one in-memory battle.
type terminalBattle struct {
	app       *tview.Application
	battle    *engine.Battle
	player    *tview.TextView
	trainer   *tview.TextView
	eventView *tview.TextView
	choices   *tview.List
	requests  []engine.ActionRequest
	log       []string
}

// newBattle creates the preset three-on-three singles battle.
func newBattle() (battle *engine.Battle, err error) {
	var rules *regulation.Regulation = regulation.Champions()
	battle, err = engine.NewBattle(engine.Config{
		Regulation: rules,
		Resolver:   resolver.New(rules),
		Players: []engine.PlayerConfig{
			{ID: playerID, Name: "You", Team: playerTeam()},
			{ID: aiID, Name: "Trainer", Team: aiTeam()},
		},
	})

	return
}

// buildLayout assembles the team panels, event feed, and move menu.
func (game *terminalBattle) buildLayout() {
	game.player = tview.NewTextView()
	game.player.SetBorder(true).SetTitle(" Your team ")
	game.trainer = tview.NewTextView()
	game.trainer.SetBorder(true).SetTitle(" Trainer ")
	game.eventView = tview.NewTextView()
	game.eventView.SetBorder(true).SetTitle(" Battle log ")
	game.eventView.SetDynamicColors(false)
	game.choices = tview.NewList().ShowSecondaryText(false)
	game.choices.SetBorder(true).SetTitle(" Choose an action ")
	game.app.SetTitle("zpokemon · Singles").SetRoot(tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(game.player, 0, 1, false).
			AddItem(game.trainer, 0, 1, false), 10, 0, false).
		AddItem(game.eventView, 0, 1, false).
		AddItem(game.choices, 9, 0, true), true).SetFocus(game.choices)
}

// refresh redraws current team health, recent events, and available player choices.
func (game *terminalBattle) refresh() {
	var (
		state engine.StateSnapshot
		phase engine.Phase
	)

	state, phase, _ = game.battle.Snapshot()
	game.player.SetText(formatTeam(state, playerID))
	game.trainer.SetText(formatTeam(state, aiID))
	game.eventView.SetText(joinLines(game.log))
	game.eventView.ScrollToEnd()
	game.requests = game.battle.Requests()
	game.choices.Clear()

	if phase == engine.PhaseFinished {
		game.choices.SetTitle(" Battle complete ")
		game.choices.AddItem("Quit (q)", "", 'q', func() { game.app.Stop() })
		return
	}

	game.choices.SetTitle(fmt.Sprintf(" Turn %d · Choose an action ", state.Turn))
	for _, request := range game.requests {
		if request.PlayerID == playerID {
			game.addPlayerChoices(request, state)
			return
		}
	}
}

// addPlayerChoices populates move options or forced replacements for the current request.
func (game *terminalBattle) addPlayerChoices(request engine.ActionRequest, state engine.StateSnapshot) {
	if request.Active.HP <= 0 {
		game.choices.SetTitle(fmt.Sprintf(" %s fainted · choose a replacement ", request.Active.Species.Name))
		for _, teamIndex := range request.Switches {
			var index int = teamIndex
			game.choices.AddItem(fmt.Sprintf("%s  ·  %d/%d HP", teamName(state, playerID, index), state.Players[0].Team[index].HP, state.Players[0].Team[index].MaxHP), "", 0, func() {
				game.submitPlayerAction(request, engine.Action{Kind: engine.ActionSwitch, SwitchTo: index})
			})
		}

		return
	}

	for _, move := range request.Moves {
		if move.Category == moves.CategoryStatus || move.BasePower <= 0 || move.Target != moves.TargetNormal {
			continue
		}

		var selectedMove *moves.Move = move
		game.choices.AddItem(fmt.Sprintf("%s  ·  %s  ·  %d power  ·  %d%% acc", move.Name, move.Type, move.BasePower, move.Accuracy), "", 0, func() {
			game.submitPlayerAction(request, engine.Action{Kind: engine.ActionUseMove, Move: selectedMove})
		})
	}
}

// submitPlayerAction submits the user's choice, lets the trainer respond, resolves the turn, and advances presentation.
func (game *terminalBattle) submitPlayerAction(request engine.ActionRequest, action engine.Action) {
	if _, err := game.battle.SubmitAction(engine.ActionResponse{RequestID: request.RequestID, PlayerID: playerID, Action: action}); err != nil {
		game.appendLog(err.Error())
		game.refresh()
		return
	}

	for _, aiRequest := range game.requests {
		if aiRequest.PlayerID == aiID {
			var aiAction engine.Action = chooseAIAction(aiRequest)
			if _, err := game.battle.SubmitAction(engine.ActionResponse{RequestID: aiRequest.RequestID, PlayerID: aiID, Action: aiAction}); err != nil {
				game.appendLog(err.Error())
				game.refresh()
				return
			}

			game.appendLog(fmt.Sprintf("Trainer's %s chose %s.", aiRequest.Active.Species.Name, actionLabel(aiAction)))
		}
	}

	var (
		result engine.TurnResult
		err    error
	)

	if result, err = game.battle.ResolveTurn(); err != nil {
		game.appendLog(err.Error())
		game.refresh()
		return
	}

	var state engine.StateSnapshot
	state, _, _ = game.battle.Snapshot()
	for _, event := range result.Events {
		game.appendLog(formatEvent(state, event))
	}

	for _, participant := range []string{playerID, aiID} {
		if _, err = game.battle.AcknowledgePresentation(participant, result.Turn); err != nil {
			game.appendLog(err.Error())
			break
		}
	}

	if result.WinnerID == playerID {
		game.appendLog("You won the battle!")
	} else if result.WinnerSideID != "" {
		game.appendLog("The trainer won the battle.")
	} else if result.Draw {
		game.appendLog("The battle ended in a draw.")
	}

	game.refresh()
}

// appendLog keeps a bounded event history visible in the terminal panel.
func (game *terminalBattle) appendLog(line string) {
	game.log = append(game.log, line)
	if len(game.log) > 80 {
		game.log = append([]string(nil), game.log[len(game.log)-80:]...)
	}
}

// playerTeam returns a fixed starter team with two damaging moves each.
func playerTeam() (team []engine.PokemonConfig) {
	team = []engine.PokemonConfig{
		{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Vinewhip, moves.ByID.Tackle}, Level: 50},
		{Species: species.ByID.Charmeleon, Moves: []*moves.Move{moves.ByID.Ember, moves.ByID.Scratch}, Level: 50},
		{Species: species.ByID.Wartortle, Moves: []*moves.Move{moves.ByID.Watergun, moves.ByID.Bite}, Level: 50},
	}

	return
}

// aiTeam returns a fixed opposing team with simple move choices.
func aiTeam() (team []engine.PokemonConfig) {
	team = []engine.PokemonConfig{
		{Species: species.ByID.Pikachu, Moves: []*moves.Move{moves.ByID.Thunderbolt, moves.ByID.Quickattack}, Level: 50},
		{Species: species.ByID.Geodude, Moves: []*moves.Move{moves.ByID.Rockthrow, moves.ByID.Tackle}, Level: 50},
		{Species: species.ByID.Pidgeotto, Moves: []*moves.Move{moves.ByID.Gust, moves.ByID.Quickattack}, Level: 50},
	}

	return
}

// chooseAIAction uses its first reserve after a knockout, otherwise its strongest supported attack.
func chooseAIAction(request engine.ActionRequest) (action engine.Action) {
	if request.Active.HP <= 0 {
		action = engine.Action{Kind: engine.ActionSwitch, SwitchTo: request.Switches[0]}
		return
	}

	var selected *moves.Move
	for _, move := range request.Moves {
		if move.Category == moves.CategoryStatus || move.BasePower <= 0 || move.Target != moves.TargetNormal {
			continue
		}

		if selected == nil || move.BasePower > selected.BasePower {
			selected = move
		}
	}

	action = engine.Action{Kind: engine.ActionUseMove, Move: selected}
	return
}

// actionLabel returns a short label for the trainer's choice.
func actionLabel(action engine.Action) (label string) {
	if action.Kind == engine.ActionSwitch {
		label = fmt.Sprintf("switch to slot %d", action.SwitchTo+1)
		return
	}

	if action.Move != nil {
		label = action.Move.Name
	}

	return
}
