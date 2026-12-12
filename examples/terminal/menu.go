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
	menuPivot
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
		if !supportedMenuMove(move) {
			continue
		}

		var (
			selectedMove  *moves.Move = move
			effectiveness string
			priorityLabel string
		)

		if move.Category == moves.CategoryStatus {
			effectiveness = "status"
		} else {
			effectiveness = moveEffectiveness(game.view, move)
		}

		if move.Priority != 0 {
			priorityLabel = fmt.Sprintf(" · priority %+d", move.Priority)
		}

		var description string
		if move.Category == moves.CategoryStatus && move.AlwaysHits {
			description = fmt.Sprintf("%s · status · always hits%s", move.Name, priorityLabel)
		} else if move.Category == moves.CategoryStatus {
			description = fmt.Sprintf("%s · status · %d%% acc%s", move.Name, move.Accuracy, priorityLabel)
		} else if move.AlwaysHits {
			description = fmt.Sprintf("%s · %s · %d power · always hits · %s%s", move.Name, move.Type, move.BasePower, effectiveness, priorityLabel)
		} else {
			description = fmt.Sprintf("%s · %s · %d power · %d%% acc · %s%s", move.Name, move.Type, move.BasePower, move.Accuracy, effectiveness, priorityLabel)
		}

		game.choices.AddItem(description, "", 0, func() {
			game.submitPlayerAction(game.request, engine.Action{Kind: engine.ActionUseMove, Move: selectedMove})
		})
	}

	game.addBackOption()
	game.choices.SetCurrentItem(0)
}

// supportedMenuMove keeps the example aligned with mechanics implemented by the resolver.
func supportedMenuMove(move *moves.Move) (supported bool) {
	if move == nil {
		return
	}

	if move.Category == moves.CategoryStatus {
		switch move.Target {
		case moves.TargetNormal, moves.TargetSelf, moves.TargetAllAdjacentFoes:
		default:
			return
		}

		if move.Effects.Status != "" && !supportedMenuStatus(move.Effects.Status) {
			return
		}

		if move.Effects.SelfStatus != "" && !supportedMenuStatus(move.Effects.SelfStatus) {
			return
		}

		if move.Effects.VolatileStatus != "" && !supportedMenuVolatile(move.Effects.VolatileStatus) {
			return
		}

		if move.Effects.SelfVolatile != "" && !supportedMenuVolatile(move.Effects.SelfVolatile) {
			return
		}

		if len(move.Effects.Secondaries) > 0 {
			return
		}

		supported = move.Effects.Boosts != (moves.StatStages{}) || move.Effects.SelfBoosts != (moves.StatStages{}) || move.Effects.Status != "" || move.Effects.SelfStatus != "" || move.Effects.Heal != (moves.EffectRatio{}) || move.Effects.VolatileStatus != "" || move.Effects.SelfVolatile != ""
		return
	}

	supported = (move.Category == moves.CategoryPhysical || move.Category == moves.CategorySpecial) && move.BasePower > 0 && (move.Target == moves.TargetNormal || move.Target == moves.TargetAllAdjacentFoes)
	return
}

// supportedMenuVolatile matches volatile effects resolved by the current engine slice.
func supportedMenuVolatile(status moves.VolatileStatus) (supported bool) {
	switch status {
	case moves.VolatileAquaring, moves.VolatileAttract, moves.VolatileBanefulbunker, moves.VolatileBurningbulwark, moves.VolatileCharge, moves.VolatileConfusion, moves.VolatileCurse, moves.VolatileDefensecurl, moves.VolatileDestinybond, moves.VolatileDisable, moves.VolatileDragoncheer, moves.VolatileElectrify, moves.VolatileEmbargo, moves.VolatileEncore, moves.VolatileEndure, moves.VolatileFlinch, moves.VolatileFocusenergy, moves.VolatileFollowme, moves.VolatileForesight, moves.VolatileGastroacid, moves.VolatileGlaiverush, moves.VolatileGrudge, moves.VolatileHealblock, moves.VolatileHelpinghand, moves.VolatileImprison, moves.VolatileIngrain, moves.VolatileKingsshield, moves.VolatileLaserfocus, moves.VolatileLeechseed, moves.VolatileLockedmove, moves.VolatileMagiccoat, moves.VolatileMagnetrise, moves.VolatileMaxguard, moves.VolatileMinimize, moves.VolatileMiracleeye, moves.VolatileMustrecharge, moves.VolatileNightmare, moves.VolatileNoretreat, moves.VolatileObstruct, moves.VolatileOctolock, moves.VolatilePartiallytrapped, moves.VolatilePowder, moves.VolatilePowershift, moves.VolatilePowertrick, moves.VolatileProtect, moves.VolatileRage, moves.VolatileRagepowder, moves.VolatileRoost, moves.VolatileSaltcure, moves.VolatileSilktrap, moves.VolatileSmackdown, moves.VolatileSnatch, moves.VolatileSparklingaria, moves.VolatileSpikyshield, moves.VolatileSpotlight, moves.VolatileStockpile, moves.VolatileSubstitute, moves.VolatileSyrupbomb, moves.VolatileTarshot, moves.VolatileTaunt, moves.VolatileTelekinesis, moves.VolatileTorment, moves.VolatileUproar, moves.VolatileYawn:
		supported = true
	}

	return
}

// supportedMenuStatus matches the major status conditions resolved by the engine.
func supportedMenuStatus(status moves.Status) (supported bool) {
	switch status {
	case moves.StatusBurn, moves.StatusFreeze, moves.StatusParalysis, moves.StatusPoison, moves.StatusToxic, moves.StatusSleep:
		supported = true
	}

	return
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

// showPivotOptions requires an immediate reserve choice after U-turn succeeds.
func (game *terminalBattle) showPivotOptions() {
	game.menuMode = menuPivot
	game.choices.Clear()
	game.choices.SetTitle(fmt.Sprintf(" %s used U-turn · choose a replacement ", game.request.Active.Species.Name))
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
