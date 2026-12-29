package main

import (
	"fmt"

	"github.com/rivo/tview"
	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/clembot/heuristic"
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
	app                   *tview.Application
	battle                *engine.Battle
	advisor               clembot.Advisor
	player                *tview.TextView
	trainer               *tview.TextView
	timerView             *tview.TextView
	eventView             *tview.TextView
	choices               *tview.List
	requests              []engine.ActionRequest
	request               engine.ActionRequest
	view                  engine.PlayerView
	menuMode              menuMode
	hideOpponentHealth    bool
	loggedTurn            uint64
	loggedEventTurn       uint64
	loggedEventCount      int
	continuingPivotLog    bool
	megaEvolutionSelected bool
	zMoveSelected         bool
	loggedEventPrefix     []engine.EventView
	stopClock             chan struct{}
	log                   []string
	history               []string
}

// newBattle creates the preset three-on-three singles battle.
func newBattle() (battle *engine.Battle, err error) {
	var teams []demoTeam = demoTeams()
	battle, err = newBattleWithTeams(teams[0], teams[1])
	return
}

// newBattleWithTeams creates the modified Champions 3v3 showcase using two selected rosters.
func newBattleWithTeams(playerTeam demoTeam, trainerTeam demoTeam) (battle *engine.Battle, err error) {
	var rules *regulation.Regulation
	if rules, err = regulation.NewRegulation().SetName("Modified Champions 3v3 Showcase").EnableMegaEvolution().EnableZMoves().EnableDynamax().EnableTerastallization().SetHideOpponentHealth(true).Build(); err != nil {
		return
	}

	battle, err = engine.NewBattle(engine.Config{
		Regulation: rules,
		Resolver:   resolver.New(rules),
		Players: []engine.PlayerConfig{
			{ID: playerID, Name: "You", Team: playerTeam.Pokemon},
			{ID: aiID, Name: trainerTeam.Name, Team: trainerTeam.Pokemon},
		},
	})

	return
}

// newRandomTerminalBattle starts an interactive match with two distinct random rosters.
func newRandomTerminalBattle(advisor clembot.Advisor) (game *terminalBattle, err error) {
	var (
		playerTeam  demoTeam
		trainerTeam demoTeam
		battle      *engine.Battle
	)

	if playerTeam, trainerTeam, err = randomDemoTeams(); err != nil {
		return
	}

	if battle, err = newBattleWithTeams(playerTeam, trainerTeam); err != nil {
		return
	}

	game = &terminalBattle{app: tview.NewApplication()}
	game.battle = battle
	if advisor == nil {
		advisor = heuristic.New()
	}
	game.advisor = advisor
	game.hideOpponentHealth = battle.Regulation().HidesOpponentHealth()
	game.buildLayout()
	game.app.SetTitle(fmt.Sprintf("zpokemon · %s vs %s", playerTeam.Name, trainerTeam.Name))
	return
}

// buildLayout assembles the team panels, event feed, and move menu.
func (game *terminalBattle) buildLayout() {
	game.player = tview.NewTextView()
	game.player.SetBorder(true).SetTitle(" Your team ")
	game.trainer = tview.NewTextView()
	game.trainer.SetBorder(true).SetTitle(" Trainer ")
	game.timerView = tview.NewTextView()
	game.timerView.SetTextAlign(tview.AlignCenter)
	game.eventView = tview.NewTextView()
	game.eventView.SetBorder(true).SetTitle(" Battle log ")
	game.eventView.SetDynamicColors(false)
	game.choices = tview.NewList().ShowSecondaryText(false)
	game.choices.SetBorder(true).SetTitle(" Choose an action ")
	game.app.SetTitle("zpokemon · Singles").SetRoot(tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(game.timerView, 1, 0, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexColumn).
			AddItem(game.player, 0, 1, false).
			AddItem(game.trainer, 0, 1, false), 10, 0, false).
		AddItem(game.eventView, 0, 1, false).
		AddItem(game.choices, 9, 0, true), true).SetFocus(game.choices)
}

// refresh redraws current team health, recent events, and available player choices.
func (game *terminalBattle) refresh() {
	var (
		view  engine.PlayerView
		err   error
		phase engine.Phase
	)

	if view, err = game.battle.ViewFor(playerID); err != nil {
		game.appendLog(err.Error())
		return
	}

	game.view = view
	phase = view.Phase
	game.refreshTeamPanels()
	game.eventView.SetText(joinLines(game.log))
	game.eventView.ScrollToEnd()
	game.updateTimerText()
	game.requests = view.Requests
	game.choices.Clear()

	if phase == engine.PhaseFinished {
		game.menuMode = menuFinished
		game.choices.SetTitle(" Battle complete ")
		game.choices.AddItem("Quit (q)", "", 'q', func() { game.app.Stop() })
		return
	}

	if phase == engine.PhaseAwaitingPivot {
		game.choices.SetTitle(fmt.Sprintf(" Turn %d - U-turn replacement ", view.Turn))
	} else if phase == engine.PhaseAwaitingReplacements {
		game.choices.SetTitle(fmt.Sprintf(" Turn %d · Forced replacement ", view.Turn))
	} else {
		game.choices.SetTitle(fmt.Sprintf(" Turn %d · Choose an action ", view.Turn))
	}

	if phase == engine.PhaseAwaitingActions || phase == engine.PhaseAwaitingReplacements || phase == engine.PhaseAwaitingPivot {
		var aiView engine.PlayerView
		if aiView, err = game.battle.ViewFor(aiID); err != nil {
			game.appendLog(err.Error())
			return
		}

		for _, request := range aiView.Requests {
			var (
				action   engine.Action
				allReady bool
				err      error
			)
			if action, err = chooseAdvisorAction(game.advisor, aiView, request, phase); err != nil {
				game.appendLog(err.Error())
				game.choices.AddItem("Trainer action failed · press q to quit", "", 0, nil)
				return
			}

			if allReady, err = game.battle.SubmitAction(engine.ActionResponse{RequestID: request.RequestID, PlayerID: aiID, Action: action}); err != nil {
				game.appendLog(err.Error())
				game.choices.AddItem("Trainer replacement failed · press q to quit", "", 0, nil)
				return
			}

			if allReady {
				game.resolveCompletedWindow()
				return
			}
		}
	}

	for _, request := range game.requests {
		if request.PlayerID == playerID {
			game.request = request
			if phase == engine.PhaseAwaitingPivot {
				game.showPivotOptions()
			} else if request.Active.HP <= 0 {
				game.showReplacementOptions()
			} else {
				game.showActionOptions()
			}

			return
		}
	}
}

// submitPlayerAction submits the user's choice, lets the trainer respond, resolves the turn, and advances presentation.
func (game *terminalBattle) submitPlayerAction(request engine.ActionRequest, action engine.Action) {
	var (
		allReady bool
		err      error
	)

	if allReady, err = game.battle.SubmitAction(engine.ActionResponse{RequestID: request.RequestID, PlayerID: playerID, Action: action}); err != nil {
		game.appendLog(err.Error())
		game.refresh()
		return
	}

	if allReady {
		game.resolveCompletedWindow()
	} else {
		game.refresh()
	}
}

// resolveCompletedWindow calculates a ready turn and advances its presentation.
func (game *terminalBattle) resolveCompletedWindow() {
	var err error
	if err = game.battle.ResolveTurn(); err != nil {
		game.appendLog(err.Error())
		game.refresh()
		return
	}

	var view engine.PlayerView
	view, err = game.battle.ViewFor(playerID)
	if err != nil {
		game.appendLog(err.Error())
		game.refresh()
		return
	}

	game.appendBattleEvents(view)
	if view.Phase == engine.PhaseAwaitingPivot {
		game.refresh()
		return
	}

	for _, participant := range []string{playerID, aiID} {
		if _, err = game.battle.AcknowledgePresentation(participant, view.Turn); err != nil {
			game.appendLog(err.Error())
			break
		}
	}

	game.logOutcome(view)
	game.refresh()
}

// appendBattleEvents logs only events that have not appeared in an earlier pivot pause.
func (game *terminalBattle) appendBattleEvents(view engine.PlayerView) {
	if game.loggedEventTurn != view.Turn {
		game.loggedEventTurn = view.Turn
		game.loggedEventCount = 0
		game.loggedEventPrefix = nil
	}

	if game.continuingPivotLog && !sameEventPrefix(game.loggedEventPrefix, view.Events) {
		game.loggedEventCount = 0
	}

	game.appendTurnSeparator(view.Turn)
	for index := game.loggedEventCount; index < len(view.Events); index++ {
		if view.Events[index].Kind == engine.EventTimeout {
			game.appendLog("A player timed out.")
		} else {
			game.appendLog(formatEvent(view, view.Events[index]))
		}
	}

	game.loggedEventCount = len(view.Events)
	game.loggedEventPrefix = cloneEventViews(view.Events)
	game.continuingPivotLog = view.Phase == engine.PhaseAwaitingPivot
}

// sameEventPrefix reports whether a pivot continuation retains its previously logged events.
func sameEventPrefix(prefix, events []engine.EventView) (same bool) {
	if len(prefix) > len(events) {
		return
	}

	for index := range prefix {
		if !sameEventView(prefix[index], events[index]) {
			return
		}
	}

	same = true
	return
}

// sameEventView compares the public fields needed to identify a previously logged event.
func sameEventView(first, second engine.EventView) (same bool) {
	same = first.Kind == second.Kind && first.Actor == second.Actor && first.Move == second.Move && first.Status == second.Status && first.Volatile == second.Volatile && first.VolatileActive == second.VolatileActive && first.Stages == second.Stages && first.Critical == second.Critical && first.Effectiveness == second.Effectiveness
	if !same {
		return
	}

	if first.Target == nil || second.Target == nil {
		same = first.Target == nil && second.Target == nil
		return
	}

	same = *first.Target == *second.Target
	return
}

// cloneEventViews detaches event identities retained across pivot pauses.
func cloneEventViews(events []engine.EventView) (cloned []engine.EventView) {
	cloned = make([]engine.EventView, len(events))
	for index, event := range events {
		cloned[index] = event
		if event.Target != nil {
			var target engine.PokemonTarget = *event.Target
			cloned[index].Target = &target
		}
	}

	return
}

// logOutcome appends the terminal result when a side wins or the battle draws.
func (game *terminalBattle) logOutcome(view engine.PlayerView) {
	if view.WinnerID == playerID {
		game.appendLog("You won the battle!")
	} else if view.WinnerSideID != "" {
		game.appendLog("The trainer won the battle.")
	} else if view.Draw {
		game.appendLog("The battle ended in a draw.")
	}
}

// appendLog keeps a bounded event history visible in the terminal panel.
func (game *terminalBattle) appendLog(line string) {
	game.history = append(game.history, line)
	game.log = append(game.log, line)
	if len(game.log) > 80 {
		game.log = append([]string(nil), game.log[len(game.log)-80:]...)
	}
}

// appendTurnSeparator marks the first log entry for each completed turn.
func (game *terminalBattle) appendTurnSeparator(turn uint64) {
	if game.loggedTurn == turn {
		return
	}

	game.appendLog(fmt.Sprintf("────── Turn %d ──────", turn))
	game.loggedTurn = turn
}
