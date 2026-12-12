package main

import (
	"fmt"
	"time"

	"github.com/z46-dev/zpokemon/engine"
)

// startClock starts the UI ticker that displays and enforces action deadlines.
func (game *terminalBattle) startClock() {
	game.stopClock = make(chan struct{})
	go game.runClock(game.stopClock)
}

// stopActionClock stops the action deadline ticker when the TUI exits.
func (game *terminalBattle) stopActionClock() {
	if game.stopClock != nil {
		close(game.stopClock)
	}
}

// runClock refreshes the deadline display once per second on the application thread.
func (game *terminalBattle) runClock(stop <-chan struct{}) {
	var ticker *time.Ticker = time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			game.app.QueueUpdateDraw(func() { game.handleClockTick() })
		case <-stop:
			return
		}
	}
}

// handleClockTick advances expired deadlines or updates the visible countdown.
func (game *terminalBattle) handleClockTick() {
	var (
		view engine.PlayerView
		err  error
	)

	if view, err = game.battle.AdvanceDeadlinesFor(playerID); err != nil {
		return
	}

	if view.Phase == engine.PhaseAwaitingPresentation {
		for _, event := range view.Events {
			if event.Kind == engine.EventTimeout {
				game.appendLog("A player timed out.")
			} else {
				game.appendLog(formatEvent(view, event))
			}
		}

		game.logOutcome(view)
		for _, participant := range []string{playerID, aiID} {
			if _, err = game.battle.AcknowledgePresentation(participant, view.Turn); err != nil {
				continue
			}
		}

		game.refresh()
		return
	}

	game.updateTimerText()
}

// updateTimerText displays remaining action time and the enemy HP visibility setting.
func (game *terminalBattle) updateTimerText() {
	var (
		phase engine.Phase
		view  engine.PlayerView
		text  string
	)

	view, _ = game.battle.ViewFor(playerID)
	phase = view.Phase

	var requests []engine.ActionRequest = view.Requests
	if (phase == engine.PhaseAwaitingActions || phase == engine.PhaseAwaitingReplacements) && len(requests) > 0 {
		var (
			remaining time.Duration = time.Until(requests[0].Deadline)
			seconds   int
		)

		if remaining > 0 {
			seconds = int((remaining + time.Second - 1) / time.Second)
		}

		text = fmt.Sprintf("Action timer: %02ds", seconds)
	} else {
		text = "Action timer: --"
	}

	if game.hideOpponentHealth {
		text += "   Enemy HP: percentage only"
	} else {
		text += "   Enemy HP: exact"
	}

	game.timerView.SetText(text)
}

// refreshTeamPanels redraws both teams while preserving the current action submenu.
func (game *terminalBattle) refreshTeamPanels() {
	game.player.SetText(formatTeam(game.view.Player))
	if len(game.view.Opponents) > 0 {
		game.trainer.SetText(formatTeam(game.view.Opponents[0]))
	}

	if game.hideOpponentHealth {
		game.trainer.SetTitle(" Trainer · HP % ")
	} else {
		game.trainer.SetTitle(" Trainer · exact HP ")
	}
}
