package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// TestTerminalBattleRefreshAndChoice verifies the TUI model renders teams and advances after a move choice.
func TestTerminalBattleRefreshAndChoice(t *testing.T) {
	var (
		game *terminalBattle
		err  error
	)

	game, err = newTerminalBattle()
	if !assert.NoError(t, err) {
		return
	}

	game.refresh()
	assert.Contains(t, game.player.GetText(true), "Bulbasaur")
	assert.Contains(t, game.player.GetText(true), "Lv.50")
	assert.Contains(t, game.player.GetText(true), "120/120 HP")
	assert.Contains(t, game.trainer.GetText(true), "Pikachu")
	assert.Contains(t, game.trainer.GetText(true), "100.0% HP")
	assert.NotContains(t, game.trainer.GetText(true), "110/110 HP")
	assert.True(t, game.battle.Regulation().HidesOpponentHealth())
	assert.Contains(t, game.timerView.GetText(true), "Action timer:")
	assert.Equal(t, menuAction, game.menuMode)
	assert.Equal(t, 2, game.choices.GetItemCount())

	var item string
	item, _ = game.choices.GetItemText(0)
	assert.Equal(t, "Battle", item)
	item, _ = game.choices.GetItemText(1)
	assert.Equal(t, "Switch", item)
	assert.Empty(t, game.log)

	game.choices.GetItemSelectedFunc(0)()
	assert.Equal(t, menuBattle, game.menuMode)
	assert.Equal(t, 3, game.choices.GetItemCount())
	item, _ = game.choices.GetItemText(0)
	assert.Contains(t, item, "1×")
	item, _ = game.choices.GetItemText(2)
	assert.Equal(t, "Back", item)
	game.choices.GetItemSelectedFunc(2)()
	assert.Equal(t, menuAction, game.menuMode)
	game.choices.GetItemSelectedFunc(1)()
	assert.Equal(t, menuSwitch, game.menuMode)
	assert.Equal(t, 3, game.choices.GetItemCount())
	item, _ = game.choices.GetItemText(2)
	assert.Equal(t, "Back", item)
	game.choices.GetItemSelectedFunc(2)()
	assert.Equal(t, menuAction, game.menuMode)

	var request engine.ActionRequest
	for _, candidate := range game.requests {
		if candidate.PlayerID == playerID {
			request = candidate
			break
		}
	}

	game.submitPlayerAction(request, engine.Action{Kind: engine.ActionUseMove, Move: request.Moves[0]})

	var view engine.PlayerView
	view, err = game.battle.ViewFor(playerID)
	assert.NoError(t, err)
	assert.Equal(t, uint64(2), view.Turn)
	assert.NotEmpty(t, game.log)
	assert.True(t, strings.Contains(game.eventView.GetText(true), "used"))
}

// TestEffectivenessLabelsCombineDualTypes verifies every expected displayed multiplier.
func TestEffectivenessLabelsCombineDualTypes(t *testing.T) {
	assert.Equal(t, "0×", effectivenessLabel(types.Normal, []types.Type{types.Ghost}))
	assert.Equal(t, "0.25×", effectivenessLabel(types.Grass, []types.Type{types.Fire, types.Poison}))
	assert.Equal(t, "0.5×", effectivenessLabel(types.Water, []types.Type{types.Grass}))
	assert.Equal(t, "1×", effectivenessLabel(types.Normal, []types.Type{types.Water}))
	assert.Equal(t, "2×", effectivenessLabel(types.Water, []types.Type{types.Fire}))
	assert.Equal(t, "4×", effectivenessLabel(types.Water, []types.Type{types.Rock, types.Ground}))
}
