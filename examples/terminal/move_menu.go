package main

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// showBattleOptions lists supported moves and a way back to the action menu.
func (game *terminalBattle) showBattleOptions() {
	game.menuMode = menuBattle
	game.choices.Clear()

	var title string = " Battle · choose a move "
	if game.request.Active.ChoiceLockedMove != nil {
		title = fmt.Sprintf(" Battle · Choice locked to %s ", game.request.Active.ChoiceLockedMove.Name)
	} else if game.request.Active.Item == items.ByID.Choiceband || game.request.Active.Item == items.ByID.Choicespecs || game.request.Active.Item == items.ByID.Choicescarf {
		title = " Battle · choose a move (Choice item locks after use) "
	}

	game.choices.SetTitle(title)
	if game.request.CanMegaEvolve {
		var label string = "Mega Evolution: off"
		if game.megaEvolutionSelected {
			label = "Mega Evolution: on"
		}

		game.choices.AddItem(label, "Toggle before choosing a move", 0, func() {
			game.megaEvolutionSelected = !game.megaEvolutionSelected
			game.showBattleOptions()
		})
	}

	if game.request.CanUseZMove {
		var label string = "Z-Move: off"
		if game.zMoveSelected {
			label = "Z-Move: on"
		}

		game.choices.AddItem(label, "Use the compatible crystal with the selected move", 0, func() {
			game.zMoveSelected = !game.zMoveSelected
			game.showBattleOptions()
		})
	}

	for _, move := range game.request.Moves {
		if !supportedMenuMove(move) {
			continue
		}

		var displayMove *moves.Move = move
		if game.zMoveSelected {
			displayMove = zMoveMenuMove(game.request.Active.Item, move)
			if displayMove == nil {
				continue
			}
		}

		var (
			selectedMove  *moves.Move = move
			effectiveness string
			priorityLabel string
		)

		if displayMove.Category == moves.CategoryStatus {
			effectiveness = "status"
		} else {
			effectiveness = moveEffectiveness(game.view, displayMove)
		}

		if displayMove.Priority != 0 {
			priorityLabel = fmt.Sprintf(" · priority %+d", displayMove.Priority)
		}

		var description string
		if displayMove.Category == moves.CategoryStatus && displayMove.AlwaysHits {
			description = fmt.Sprintf("%s · status · always hits%s", displayMove.Name, priorityLabel)
		} else if displayMove.Category == moves.CategoryStatus {
			description = fmt.Sprintf("%s · status · %d%% acc%s", displayMove.Name, displayMove.Accuracy, priorityLabel)
		} else if displayMove.AlwaysHits {
			description = fmt.Sprintf("%s · %s · %d power · always hits · %s%s", displayMove.Name, displayMove.Type, displayMove.BasePower, effectiveness, priorityLabel)
		} else {
			description = fmt.Sprintf("%s · %s · %d power · %d%% acc · %s%s", displayMove.Name, displayMove.Type, displayMove.BasePower, displayMove.Accuracy, effectiveness, priorityLabel)
		}

		description += terminalMovePPLabel(game.request, move)
		game.choices.AddItem(description, "", 0, func() {
			game.submitPlayerAction(game.request, engine.Action{Kind: engine.ActionUseMove, Move: selectedMove, MegaEvolve: game.megaEvolutionSelected, UseZMove: game.zMoveSelected})
		})
	}

	game.addDepletedMoveOptions()
	game.addBackOption()
	game.choices.SetCurrentItem(0)
}

// addDepletedMoveOptions leaves exhausted moves visible with their zero PP count.
func (game *terminalBattle) addDepletedMoveOptions() {
	for index, move := range game.request.Active.Moves {
		if index >= len(game.request.Active.PP) || game.request.Active.PP[index].Current > 0 || !supportedMenuMove(move) {
			continue
		}

		game.choices.AddItem(fmt.Sprintf("%s · no PP (0/%d)", move.Name, game.request.Active.PP[index].Maximum), "", 0, nil)
	}
}

// zMoveMenuMove returns the powered move preview for a compatible held crystal.
func zMoveMenuMove(item *items.Item, move *moves.Move) (powered *moves.Move) {
	if item == nil || move == nil || item.ZMoveFrom != nil && item.ZMoveFrom != move || item.ZMoveType.IsValid() && move.Category != moves.CategoryStatus && item.ZMoveType != move.Type {
		return
	}

	var poweredMove moves.Move = *move
	if move.Category == moves.CategoryStatus {
		poweredMove.Name = "Z-" + move.Name
	} else if item.ZMove != nil {
		poweredMove.Name = item.ZMove.Name
		poweredMove.BasePower = item.ZMove.BasePower
		poweredMove.Effects = item.ZMove.Effects
	} else {
		var universalMove *moves.Move = engine.ZMoveForType(item.ZMoveType)
		if universalMove == nil {
			return
		}

		poweredMove.Name = universalMove.Name
		poweredMove.BasePower = terminalZMoveBasePower(move.BasePower)
	}

	if move.Category != moves.CategoryStatus {
		poweredMove.AlwaysHits = true
	}

	poweredMove.Flags = move.Flags
	powered = &poweredMove
	return
}

// terminalZMoveBasePower maps a source move power to its universal Z-Move power.
func terminalZMoveBasePower(basePower int) (power int) {
	switch {
	case basePower <= 55:
		power = 100
	case basePower <= 65:
		power = 120
	case basePower <= 75:
		power = 140
	case basePower <= 85:
		power = 160
	case basePower <= 95:
		power = 175
	case basePower <= 100:
		power = 180
	case basePower <= 110:
		power = 185
	case basePower <= 120:
		power = 190
	case basePower <= 130:
		power = 195
	default:
		power = 200
	}

	return
}

// supportedMenuMove keeps the example aligned with mechanics implemented by the resolver.
func supportedMenuMove(move *moves.Move) (supported bool) {
	if move == nil {
		return
	}

	if move.Category == moves.CategoryStatus {
		switch move.Target {
		case moves.TargetNormal, moves.TargetSelf, moves.TargetAllAdjacentFoes, moves.TargetAny:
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

	supported = (move.Category == moves.CategoryPhysical || move.Category == moves.CategorySpecial) && move.BasePower > 0 && (move.Target == moves.TargetNormal || move.Target == moves.TargetAny || move.Target == moves.TargetAllAdjacentFoes || move.Target == moves.TargetAllAdjacent)
	return
}

// terminalMovePPLabel shows current PP for the move choice when the request provides it.
func terminalMovePPLabel(request engine.ActionRequest, move *moves.Move) (label string) {
	for _, option := range request.Options {
		if option.Move == move {
			label = fmt.Sprintf(" · PP %d/%d", option.PP.Current, option.PP.Maximum)
			return
		}
	}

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
