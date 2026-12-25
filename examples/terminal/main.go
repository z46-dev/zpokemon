package main

import (
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// main starts the terminal battle interface.
func main() {
	var err error
	if err = run(); err != nil {
		fmt.Fprintf(os.Stderr, "battle ended: %v\n", err)
		os.Exit(1)
	}
}

// run builds the battle screen and starts the interactive application.
func run() (err error) {
	var game *terminalBattle
	if game, err = newRandomTerminalBattle(); err != nil {
		return
	}

	game.refresh()
	game.startClock()
	defer game.stopActionClock()

	game.app.SetInputCapture(func(event *tcell.EventKey) (out *tcell.EventKey) {
		if event.Key() == tcell.KeyEscape || event.Rune() == 'q' {
			game.app.Stop()
			out = nil
			return
		}

		out = event
		return
	})

	err = game.app.Run()
	if len(game.history) > 0 {
		fmt.Fprintln(os.Stdout, "\nBattle history:")
		fmt.Fprintln(os.Stdout, joinLines(game.history))
	}

	return
}

// newTerminalBattle creates the engine battle and its screen widgets.
func newTerminalBattle() (game *terminalBattle, err error) {
	game = &terminalBattle{app: tview.NewApplication()}
	if game.battle, err = newBattle(); err != nil {
		return
	}

	game.hideOpponentHealth = game.battle.Regulation().HidesOpponentHealth()
	game.buildLayout()
	return
}
