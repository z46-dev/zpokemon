package main

import (
	"fmt"
	"os"

	"github.com/alexflint/go-arg"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/clembot/heuristic"
)

type arguments struct {
	Model string `arg:"--model" help:"optional trained neural model JSON; default uses the heuristic advisor"`
}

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
	var options arguments
	arg.MustParse(&options)
	var advisor clembot.Advisor = heuristic.New()
	if options.Model != "" {
		if advisor, err = advisorForModel(options.Model); err != nil {
			return
		}
	}

	var game *terminalBattle
	if game, err = newRandomTerminalBattle(advisor); err != nil {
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

	game.advisor = heuristic.New()
	game.hideOpponentHealth = game.battle.Regulation().HidesOpponentHealth()
	game.buildLayout()
	return
}
