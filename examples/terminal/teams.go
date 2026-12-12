package main

import (
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// playerTeam returns a fixed starter team with two damaging moves each.
func playerTeam() (team []engine.PokemonConfig) {
	team = []engine.PokemonConfig{
		{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Vinewhip, moves.ByID.Tackle}, Level: 50},
		{Species: species.ByID.Charmeleon, Moves: []*moves.Move{moves.ByID.Ember, moves.ByID.Scratch}, Level: 50},
		{Species: species.ByID.Wartortle, Moves: []*moves.Move{moves.ByID.Watergun, moves.ByID.Bite}, Level: 50},
	}

	return
}

// aiTeam returns a fixed opposing team with simple move choices.
func aiTeam() (team []engine.PokemonConfig) {
	team = []engine.PokemonConfig{
		{Species: species.ByID.Pikachu, Moves: []*moves.Move{moves.ByID.Thunderbolt, moves.ByID.Quickattack}, Level: 50},
		{Species: species.ByID.Geodude, Moves: []*moves.Move{moves.ByID.Rockthrow, moves.ByID.Tackle}, Level: 50},
		{Species: species.ByID.Pidgeotto, Moves: []*moves.Move{moves.ByID.Gust, moves.ByID.Quickattack}, Level: 50},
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

	action = engine.Action{Kind: engine.ActionUseMove, Move: selected}
	return
}
