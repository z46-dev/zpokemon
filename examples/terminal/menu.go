package main

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

type menuMode uint8

const (
	menuAction menuMode = iota
	menuBattle
	menuSwitch
	menuReplacement
	menuFinished
)

// showActionOptions displays the top-level Battle and Switch choices.
func (game *terminalBattle) showActionOptions() {
	game.menuMode = menuAction
	game.choices.Clear()
	game.choices.SetTitle(" Choose an action ")
	game.choices.AddItem("Battle", "", 0, func() {
		game.showBattleOptions()
	})

	game.choices.AddItem("Switch", "", 0, func() {
		game.showSwitchOptions()
	})

	game.choices.SetCurrentItem(0)
}

// showBattleOptions lists supported moves and a way back to the action menu.
func (game *terminalBattle) showBattleOptions() {
	game.menuMode = menuBattle
	game.choices.Clear()
	game.choices.SetTitle(" Battle · choose a move ")
	for _, move := range game.request.Moves {
		if move.Category == moves.CategoryStatus || move.BasePower <= 0 || move.Target != moves.TargetNormal {
			continue
		}

		var (
			selectedMove  *moves.Move = move
			effectiveness string      = moveEffectiveness(game.view, move)
			priorityLabel string
		)

		if move.Priority != 0 {
			priorityLabel = fmt.Sprintf(" · priority %+d", move.Priority)
		}

		game.choices.AddItem(fmt.Sprintf("%s · %s · %d power · %d%% acc · %s%s", move.Name, move.Type, move.BasePower, move.Accuracy, effectiveness, priorityLabel), "", 0, func() {
			game.submitPlayerAction(game.request, engine.Action{Kind: engine.ActionUseMove, Move: selectedMove})
		})
	}

	game.addBackOption()
	game.choices.SetCurrentItem(0)
}

// showSwitchOptions lists available reserves and a way back to the action menu.
func (game *terminalBattle) showSwitchOptions() {
	game.menuMode = menuSwitch
	game.choices.Clear()
	game.choices.SetTitle(" Switch · choose a replacement ")
	for _, teamIndex := range game.request.Switches {
		var (
			index   int = teamIndex
			pokemon engine.PokemonView
		)

		pokemon, _ = teamPokemon(game.view, playerID, index)
		game.choices.AddItem(fmt.Sprintf("%s · %.0f/%.0f HP", pokemon.Species.Name, pokemon.Health.Value, pokemon.Health.Maximum), "", 0, func() {
			game.submitPlayerAction(game.request, engine.Action{Kind: engine.ActionSwitch, SwitchTo: index})
		})
	}

	game.addBackOption()
	game.choices.SetCurrentItem(0)
}

// showReplacementOptions lists mandatory replacements for a fainted active Pokémon.
func (game *terminalBattle) showReplacementOptions() {
	game.menuMode = menuReplacement
	game.choices.Clear()
	game.choices.SetTitle(fmt.Sprintf(" %s fainted · choose a replacement ", game.request.Active.Species.Name))
	for _, teamIndex := range game.request.Switches {
		var (
			index   int = teamIndex
			pokemon engine.PokemonView
		)

		pokemon, _ = teamPokemon(game.view, playerID, index)
		game.choices.AddItem(fmt.Sprintf("%s · %.0f/%.0f HP", pokemon.Species.Name, pokemon.Health.Value, pokemon.Health.Maximum), "", 0, func() {
			game.submitPlayerAction(game.request, engine.Action{Kind: engine.ActionSwitch, SwitchTo: index})
		})
	}

	game.choices.SetCurrentItem(0)
}

// addBackOption returns from a move or switch submenu to the action menu.
func (game *terminalBattle) addBackOption() {
	game.choices.AddItem("Back", "", 0, func() { game.showActionOptions() })
}
