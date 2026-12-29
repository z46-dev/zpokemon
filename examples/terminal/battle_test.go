package main

import (
	"strings"
	"testing"

	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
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
	assert.Contains(t, game.player.GetText(true), "Garchomp")
	assert.Contains(t, game.player.GetText(true), "Lv.50")
	assert.Contains(t, game.player.GetText(true), "185/185 HP")
	assert.Contains(t, game.trainer.GetText(true), "Cinderace")
	assert.Contains(t, game.trainer.GetText(true), "100.0% HP")
	assert.NotContains(t, game.trainer.GetText(true), "110/110 HP")
	assert.True(t, game.battle.Regulation().HidesOpponentHealth())
	assert.Contains(t, game.timerView.GetText(true), "Action timer:")
	assert.Contains(t, game.timerView.GetText(true), "Turn 1")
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
	assert.Equal(t, 5, game.choices.GetItemCount())
	item, _ = game.choices.GetItemText(0)
	assert.Contains(t, item, "0.5×")
	item, _ = game.choices.GetItemText(4)
	assert.Equal(t, "Back", item)
	game.choices.GetItemSelectedFunc(4)()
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
	assert.Contains(t, game.log[0], "Turn 1")
	assert.True(t, strings.Contains(game.eventView.GetText(true), "used"))
	assert.Contains(t, game.eventView.GetText(true), "Turn 1")
}

// TestShowcaseRostersAreValidAndRandomizedAsDistinctThreeMemberTeams verifies the full preset pool.
func TestShowcaseRostersAreValidAndRandomizedAsDistinctThreeMemberTeams(t *testing.T) {
	var teams []demoTeam = demoTeams()
	assert.Len(t, teams, 10)

	for teamIndex, team := range teams {
		assert.Len(t, team.Pokemon, 3, team.Name)
		for _, pokemon := range team.Pokemon {
			for _, move := range pokemon.Moves {
				assert.True(t, supportedMenuMove(move), "%s includes unavailable move %s on %s", team.Name, move.Name, pokemon.Species.Name)
			}
		}

		var (
			battle *engine.Battle
			err    error
		)

		battle, err = newBattleWithTeams(team, teams[(teamIndex+1)%len(teams)])
		assert.NoError(t, err, team.Name)
		if battle != nil {
			assert.True(t, battle.Regulation().MegaEvolutionEnabled())
			assert.True(t, battle.Regulation().ZMovesEnabled())
			assert.True(t, battle.Regulation().DynamaxEnabled())
			assert.True(t, battle.Regulation().TerastallizationEnabled())

			var view engine.PlayerView
			view, err = battle.ViewFor(playerID)
			assert.NoError(t, err, team.Name)
			if assert.Len(t, view.Requests, 1, team.Name) {
				assert.Len(t, view.Requests[0].Moves, 4, team.Name)
			}
		}
	}

	var (
		playerTeam, trainerTeam demoTeam
		err                     error
	)

	playerTeam, trainerTeam, err = randomDemoTeams()
	assert.NoError(t, err)
	assert.NotEqual(t, playerTeam.Name, trainerTeam.Name)
}

// TestBattleMenuExplainsChoiceLockAndRemainingPP checks move restrictions stay visible.
func TestBattleMenuExplainsChoiceLockAndRemainingPP(t *testing.T) {
	var game terminalBattle
	game.choices = tview.NewList().ShowSecondaryText(false)
	game.request = engine.ActionRequest{
		Active: engine.Pokemon{
			Item:             items.ByID.Choicespecs,
			ChoiceLockedMove: moves.ByID.Hydropump,
			Moves:            []*moves.Move{moves.ByID.Hydropump, moves.ByID.Icebeam},
			PP:               []engine.MovePP{{Current: 3, Maximum: 8}, {Current: 0, Maximum: 8}},
		},
		Moves: []*moves.Move{moves.ByID.Hydropump},
		Options: []engine.MoveOption{{
			Move: moves.ByID.Hydropump,
			PP:   engine.MovePP{Current: 3, Maximum: 8},
		}},
	}

	game.view.Opponents = []engine.ParticipantView{{Team: []engine.PokemonView{{Species: species.ByID.Charizard, Active: true, Health: engine.HealthReading{Value: 100, Maximum: 100}}}}}
	game.showBattleOptions()

	var moveChoice string
	moveChoice, _ = game.choices.GetItemText(0)
	assert.Contains(t, game.choices.GetTitle(), "Choice locked to Hydro Pump")
	assert.Contains(t, moveChoice, "PP 3/8")
	moveChoice, _ = game.choices.GetItemText(1)
	assert.Contains(t, moveChoice, "Ice Beam · no PP (0/8)")
}

// TestTerminalZMoveSelectionShowsOnlyPoweredCompatibleMoves checks the Z toggle changes move choices.
func TestTerminalZMoveSelectionShowsOnlyPoweredCompatibleMoves(t *testing.T) {
	var game terminalBattle
	game.choices = tview.NewList().ShowSecondaryText(false)
	game.request = engine.ActionRequest{
		Active:        engine.Pokemon{Item: items.ByID.Wateriumz},
		Moves:         []*moves.Move{moves.ByID.Hydropump, moves.ByID.Psychic, moves.ByID.Protect},
		CanUseZMove:   true,
		CanMegaEvolve: false,
	}

	game.view.Opponents = []engine.ParticipantView{{Team: []engine.PokemonView{{Species: species.ByID.Charizard, Active: true, Health: engine.HealthReading{Value: 100, Maximum: 100}}}}}
	game.showBattleOptions()
	game.choices.GetItemSelectedFunc(0)()

	var options []string
	for index := 0; index < game.choices.GetItemCount(); index++ {
		var option string
		option, _ = game.choices.GetItemText(index)
		options = append(options, option)
	}

	assert.Contains(t, options, "Hydro Vortex · Water · 185 power · always hits · 2×")
	assert.NotContains(t, options, "Psychic · Psychic · 90 power · 100% acc · 1×")
	assert.Contains(t, options, "Z-Protect · status · always hits · priority +4")
}

// TestTerminalBattleLogAddsOneSeparatorPerTurn verifies separators stay unique as the log advances.
func TestTerminalBattleLogAddsOneSeparatorPerTurn(t *testing.T) {
	var game terminalBattle
	game.appendTurnSeparator(1)
	game.appendLog("First turn action")
	game.appendTurnSeparator(1)
	game.appendTurnSeparator(2)

	assert.Equal(t, []string{"────── Turn 1 ──────", "First turn action", "────── Turn 2 ──────"}, game.log)
}

// TestTerminalKeepsCompleteConsoleHistoryPastTheVisibleLogLimit checks longer matches retain all lines.
func TestTerminalKeepsCompleteConsoleHistoryPastTheVisibleLogLimit(t *testing.T) {
	var game terminalBattle
	for range 100 {
		game.appendLog("battle event")
	}

	assert.Len(t, game.log, 80)
	assert.Len(t, game.history, 100)
}

// TestTerminalLogNamesLifeOrbInsteadOfCallingItsDamageRecoil checks the damage cause text.
func TestTerminalLogNamesLifeOrbInsteadOfCallingItsDamageRecoil(t *testing.T) {
	var actor engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: playerID, TeamIndex: 0}
	var view engine.PlayerView = engine.PlayerView{
		Player: engine.ParticipantView{ID: playerID, Name: "You", Team: []engine.PokemonView{{Species: species.ByID.Meowscarada}}},
	}
	var event engine.EventView = engine.EventView{
		Kind: engine.EventRecoilDamage, Actor: actor, Target: &actor, Move: moves.ByID.Uturn, Amount: 50, Item: items.ByID.Lifeorb,
	}

	assert.Equal(t, "Meowscarada took 50 damage from Life Orb", formatEvent(view, event))
}

// TestTerminalBattleLogsFreshResolutionEventsWithinSameTurn verifies replacements do not hide the next move event.
func TestTerminalBattleLogsFreshResolutionEventsWithinSameTurn(t *testing.T) {
	var game terminalBattle
	game.appendBattleEvents(engine.PlayerView{Turn: 3, Phase: engine.PhaseAwaitingPresentation, Player: engine.ParticipantView{ID: "p1", Name: "Player", Team: []engine.PokemonView{{Species: species.ByID.Bulbasaur}, {Species: species.ByID.Squirtle}}}, Opponents: []engine.ParticipantView{{ID: "p2", Name: "Trainer", Team: []engine.PokemonView{{Species: species.ByID.Charmander}, {Species: species.ByID.Charizard}}}}, Events: []engine.EventView{{Kind: engine.EventPokemonSwitched, Actor: engine.PokemonTarget{PlayerID: "p2"}, Target: &engine.PokemonTarget{PlayerID: "p2", TeamIndex: 1}}}})
	game.appendBattleEvents(engine.PlayerView{Turn: 3, Phase: engine.PhaseAwaitingPresentation, Player: engine.ParticipantView{ID: "p1", Name: "Player", Team: []engine.PokemonView{{Species: species.ByID.Bulbasaur}, {Species: species.ByID.Squirtle}}}, Opponents: []engine.ParticipantView{{ID: "p2", Name: "Trainer", Team: []engine.PokemonView{{Species: species.ByID.Charmander}, {Species: species.ByID.Charizard}}}}, Events: []engine.EventView{{Kind: engine.EventMoveUsed, Actor: engine.PokemonTarget{PlayerID: "p1"}, Move: moves.ByID.Tackle, Target: &engine.PokemonTarget{PlayerID: "p2"}}}})

	assert.Len(t, game.log, 2)
	assert.Contains(t, game.log[1], "switched")
	assert.NotContains(t, game.log[1], "used")
}

// TestTerminalBattlePivotLogRestartsWhenEventsAreNotCumulative verifies a changed event list does not hide events.
func TestTerminalBattlePivotLogRestartsWhenEventsAreNotCumulative(t *testing.T) {
	var (
		game  terminalBattle
		first engine.EventView  = engine.EventView{Kind: engine.EventMoveUsed, Actor: engine.PokemonTarget{PlayerID: "p1"}, Move: moves.ByID.Tackle}
		view  engine.PlayerView = engine.PlayerView{
			Turn: 3, Phase: engine.PhaseAwaitingPivot,
			Player:    engine.ParticipantView{ID: "p1", Name: "Player", Team: []engine.PokemonView{{Species: species.ByID.Bulbasaur}}},
			Opponents: []engine.ParticipantView{{ID: "p2", Name: "Trainer", Team: []engine.PokemonView{{Species: species.ByID.Charmander}}}},
			Events:    []engine.EventView{first},
		}
	)

	game.appendBattleEvents(view)
	view.Events = []engine.EventView{{Kind: engine.EventPokemonSwitched, Actor: engine.PokemonTarget{PlayerID: "p1"}, Target: &engine.PokemonTarget{PlayerID: "p1"}}}
	game.appendBattleEvents(view)

	assert.Len(t, game.log, 3)
	assert.Contains(t, game.log[1], "used")
	assert.Contains(t, game.log[2], "switched")
}

// TestTerminalBattlePausesForUTurnReplacementBeforeTheRemainingMove checks the pivot decision is mid-turn.
func TestTerminalBattlePausesForUTurnReplacementBeforeTheRemainingMove(t *testing.T) {
	var (
		game *terminalBattle
		err  error
	)

	game, err = newTerminalBattle()
	if !assert.NoError(t, err) {
		return
	}

	game.refresh()
	game.submitPlayerAction(game.request, engine.Action{Kind: engine.ActionUseMove, Move: game.findMove(game.request, "uturn")})

	var view engine.PlayerView
	view, err = game.battle.ViewFor(playerID)
	if !assert.NoError(t, err) {
		return
	}

	if !assert.Equal(t, engine.PhaseAwaitingPivot, view.Phase) {
		return
	}

	assert.Equal(t, menuPivot, game.menuMode)
	assert.Equal(t, 2, game.choices.GetItemCount())
	assert.Contains(t, game.eventView.GetText(true), "used U-turn")
	assert.NotContains(t, game.eventView.GetText(true), "Earth Power")

	game.choices.GetItemSelectedFunc(0)()
	view, err = game.battle.ViewFor(playerID)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, uint64(2), view.Turn)
	assert.Contains(t, game.eventView.GetText(true), "switched out")
	assert.Contains(t, game.eventView.GetText(true), "Cinderace used Pyro Ball")

	var garchomp engine.PokemonView
	garchomp, _ = teamPokemon(view, playerID, 1)
	assert.True(t, garchomp.Active)
	if strings.Contains(game.eventView.GetText(true), "Inferno Overdrive missed") {
		assert.Equal(t, garchomp.Health.Maximum, garchomp.Health.Value)
	} else {
		assert.Less(t, garchomp.Health.Value, garchomp.Health.Maximum)
	}
}

// findMove returns the selected move by generated ID for a request.
func (game *terminalBattle) findMove(request engine.ActionRequest, id string) (move *moves.Move) {
	for _, candidate := range request.Moves {
		if candidate.ID == id {
			move = candidate
			return
		}
	}

	return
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
