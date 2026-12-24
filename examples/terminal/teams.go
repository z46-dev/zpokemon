package main

import (
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/natures"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// playerTeam returns a ranked-style singles roster with Champions builds and complete movesets.
func playerTeam() (team []engine.PokemonConfig) {
	team = []engine.PokemonConfig{
		{
			Species: species.ByID.Meowscarada, Moves: []*moves.Move{moves.ByID.Leafblade, moves.ByID.Playrough, moves.ByID.Knockoff, moves.ByID.Uturn}, Item: items.ByID.Choiceband,
			Nature: natures.ByName.Jolly, StatPoints: engine.StatSpread{HP: 2, Attack: 32, Speed: 32}, Level: 50,
		},
		{
			Species: species.ByID.Garchomp, Moves: []*moves.Move{moves.ByID.Dragonclaw, moves.ByID.Poisonjab, moves.ByID.Rockslide, moves.ByID.Swordsdance}, Item: items.ByID.Garchompite,
			Nature: natures.ByName.Jolly, StatPoints: engine.StatSpread{HP: 2, Attack: 32, Speed: 32}, Level: 50,
		},
		{
			Species: species.ByID.Primarina, Moves: []*moves.Move{moves.ByID.Moonblast, moves.ByID.Icebeam, moves.ByID.Psychic, moves.ByID.Hydropump}, Item: items.ByID.Wateriumz,
			Nature: natures.ByName.Modest, StatPoints: engine.StatSpread{HP: 32, SpecialAttack: 32, Speed: 2}, Level: 50,
		},
	}

	return
}

// aiTeam returns a varied opposing roster with move sets using the same battle systems.
func aiTeam() (team []engine.PokemonConfig) {
	team = []engine.PokemonConfig{
		{
			Species: species.ByID.Cinderace, Moves: []*moves.Move{moves.ByID.Pyroball, moves.ByID.Uturn, moves.ByID.Quickattack, moves.ByID.Doublekick}, Item: items.ByID.Firiumz,
			Nature: natures.ByName.Jolly, StatPoints: engine.StatSpread{HP: 2, Attack: 32, Speed: 32}, Level: 50,
		},
		{
			Species: species.ByID.Glimmora, Moves: []*moves.Move{moves.ByID.Sludgebomb, moves.ByID.Powergem, moves.ByID.Earthpower, moves.ByID.Energyball}, Item: items.ByID.Focussash,
			Nature: natures.ByName.Timid, StatPoints: engine.StatSpread{HP: 2, SpecialAttack: 32, Speed: 32}, Level: 50,
		},
		{
			Species: species.ByID.Mimikyu, Moves: []*moves.Move{moves.ByID.Playrough, moves.ByID.Shadowclaw, moves.ByID.Shadowsneak, moves.ByID.Swordsdance}, Item: items.ByID.Lifeorb,
			Nature: natures.ByName.Jolly, StatPoints: engine.StatSpread{HP: 2, Attack: 32, Speed: 32}, Level: 50,
		},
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

	action = engine.Action{Kind: engine.ActionUseMove, Move: selected, UseZMove: request.CanUseZMove}
	return
}

// chooseAIReplacementAction picks the first available reserve for a required pivot switch.
func chooseAIReplacementAction(request engine.ActionRequest) (action engine.Action) {
	action = engine.Action{Kind: engine.ActionSwitch, SwitchTo: request.Switches[0]}
	return
}
