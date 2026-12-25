package main

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/natures"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

type demoTeam struct {
	Name    string
	Pokemon []engine.PokemonConfig
}

// demoTeams returns ten level-50 three-Pokémon showcases with varied roles and mechanics.
func demoTeams() (teams []demoTeam) {
	var (
		offense engine.StatSpread = engine.StatSpread{HP: 2, Attack: 32, Speed: 32}
		special engine.StatSpread = engine.StatSpread{HP: 2, SpecialAttack: 32, Speed: 32}
		bulky   engine.StatSpread = engine.StatSpread{HP: 32, Defense: 18, SpecialDefense: 16}
	)

	teams = []demoTeam{
		{Name: "Verdant Crown", Pokemon: []engine.PokemonConfig{
			buildPokemon(species.ByID.Meowscarada, natures.ByName.Jolly, offense, items.ByID.Lifeorb, moves.ByID.Leafblade, moves.ByID.Playrough, moves.ByID.Knockoff, moves.ByID.Uturn),
			buildPokemon(species.ByID.Garchomp, natures.ByName.Jolly, offense, items.ByID.Garchompite, moves.ByID.Dragonclaw, moves.ByID.Poisonjab, moves.ByID.Rockslide, moves.ByID.Swordsdance),
			buildPokemon(species.ByID.Primarina, natures.ByName.Modest, special, items.ByID.Wateriumz, moves.ByID.Moonblast, moves.ByID.Icebeam, moves.ByID.Psychic, moves.ByID.Hydropump),
		}},
		{Name: "Bright Pressure", Pokemon: []engine.PokemonConfig{
			buildPokemon(species.ByID.Cinderace, natures.ByName.Jolly, offense, items.ByID.Firiumz, moves.ByID.Pyroball, moves.ByID.Uturn, moves.ByID.Quickattack, moves.ByID.Doublekick),
			buildPokemon(species.ByID.Glimmora, natures.ByName.Timid, special, items.ByID.Focussash, moves.ByID.Sludgebomb, moves.ByID.Powergem, moves.ByID.Earthpower, moves.ByID.Energyball),
			buildPokemon(species.ByID.Mimikyu, natures.ByName.Jolly, offense, items.ByID.Lifeorb, moves.ByID.Playrough, moves.ByID.Shadowclaw, moves.ByID.Shadowsneak, moves.ByID.Swordsdance),
		}},
		{Name: "Sky and Stone", Pokemon: []engine.PokemonConfig{
			buildPokemon(species.ByID.Dragonite, natures.ByName.Adamant, offense, items.ByID.Heavydutyboots, moves.ByID.Dragondance, moves.ByID.Extremespeed, moves.ByID.Dragonclaw, moves.ByID.Earthquake),
			buildPokemon(species.ByID.Rillaboom, natures.ByName.Adamant, offense, items.ByID.Miracleseed, moves.ByID.Grassyglide, moves.ByID.Woodhammer, moves.ByID.Knockoff, moves.ByID.Uturn),
			buildPokemon(species.ByID.Heatran, natures.ByName.Modest, special, items.ByID.Leftovers, moves.ByID.Magmastorm, moves.ByID.Earthpower, moves.ByID.Flashcannon, moves.ByID.Protect),
		}},
		{Name: "Tidal Control", Pokemon: []engine.PokemonConfig{
			buildPokemon(species.ByID.Gardevoir, natures.ByName.Timid, special, items.ByID.Gardevoirite, moves.ByID.Moonblast, moves.ByID.Psychic, moves.ByID.Shadowball, moves.ByID.Focusblast),
			buildPokemon(species.ByID.Kingambit, natures.ByName.Adamant, offense, items.ByID.Blackglasses, moves.ByID.Kowtowcleave, moves.ByID.Suckerpunch, moves.ByID.Ironhead, moves.ByID.Swordsdance),
			buildPokemon(species.ByID.Toxapex, natures.ByName.Bold, bulky, items.ByID.Blacksludge, moves.ByID.Scald, moves.ByID.Recover, moves.ByID.Toxic, moves.ByID.Protect),
		}},
		{Name: "Pressure Point", Pokemon: []engine.PokemonConfig{
			buildPokemon(species.ByID.Salamence, natures.ByName.Jolly, offense, items.ByID.Salamencite, moves.ByID.Dragondance, moves.ByID.Doubleedge, moves.ByID.Earthquake, moves.ByID.Roost),
			buildPokemon(species.ByID.Rotomwash, natures.ByName.Bold, bulky, items.ByID.Leftovers, moves.ByID.Hydropump, moves.ByID.Voltswitch, moves.ByID.Willowisp, moves.ByID.Protect),
			buildPokemon(species.ByID.Excadrill, natures.ByName.Jolly, offense, items.ByID.Airballoon, moves.ByID.Earthquake, moves.ByID.Ironhead, moves.ByID.Rapidspin, moves.ByID.Rockslide),
		}},
		{Name: "Steel Curtain", Pokemon: []engine.PokemonConfig{
			buildPokemon(species.ByID.Lucario, natures.ByName.Jolly, offense, items.ByID.Lucarionite, moves.ByID.Closecombat, moves.ByID.Extremespeed, moves.ByID.Ironhead, moves.ByID.Swordsdance),
			buildPokemon(species.ByID.Corviknight, natures.ByName.Impish, bulky, items.ByID.Leftovers, moves.ByID.Drillpeck, moves.ByID.Roost, moves.ByID.Uturn, moves.ByID.Irondefense),
			buildPokemon(species.ByID.Gastrodon, natures.ByName.Calm, bulky, items.ByID.Rindoberry, moves.ByID.Scald, moves.ByID.Earthpower, moves.ByID.Recover, moves.ByID.Icebeam),
		}},
		{Name: "Flame Circuit", Pokemon: []engine.PokemonConfig{
			buildPokemon(species.ByID.Metagross, natures.ByName.Jolly, offense, items.ByID.Metagrossite, moves.ByID.Meteormash, moves.ByID.Zenheadbutt, moves.ByID.Earthquake, moves.ByID.Bulletpunch),
			buildPokemon(species.ByID.Volcarona, natures.ByName.Timid, special, items.ByID.Heavydutyboots, moves.ByID.Quiverdance, moves.ByID.Flamethrower, moves.ByID.Bugbuzz, moves.ByID.Gigadrain),
			buildPokemon(species.ByID.Azumarill, natures.ByName.Adamant, offense, items.ByID.Sitrusberry, moves.ByID.Aquajet, moves.ByID.Playrough, moves.ByID.Liquidation, moves.ByID.Protect),
		}},
		{Name: "Ancient Spark", Pokemon: []engine.PokemonConfig{
			buildPokemon(species.ByID.Tyranitar, natures.ByName.Adamant, offense, items.ByID.Assaultvest, moves.ByID.Stoneedge, moves.ByID.Crunch, moves.ByID.Earthquake, moves.ByID.Icefang),
			buildPokemon(species.ByID.Gengar, natures.ByName.Timid, special, items.ByID.Gengarite, moves.ByID.Shadowball, moves.ByID.Sludgebomb, moves.ByID.Focusblast, moves.ByID.Thunderbolt),
			buildPokemon(species.ByID.Clefable, natures.ByName.Bold, bulky, items.ByID.Leftovers, moves.ByID.Moonblast, moves.ByID.Protect, moves.ByID.Thunderwave, moves.ByID.Flamethrower),
		}},
		{Name: "Solar Current", Pokemon: []engine.PokemonConfig{
			buildPokemon(species.ByID.Charizard, natures.ByName.Timid, special, items.ByID.Charizarditex, moves.ByID.Fireblast, moves.ByID.Flamethrower, moves.ByID.Dragondance, moves.ByID.Roost),
			buildPokemon(species.ByID.Greninja, natures.ByName.Timid, special, items.ByID.Expertbelt, moves.ByID.Hydropump, moves.ByID.Icebeam, moves.ByID.Darkpulse, moves.ByID.Uturn),
			buildPokemon(species.ByID.Ferrothorn, natures.ByName.Relaxed, bulky, items.ByID.Rockyhelmet, moves.ByID.Powerwhip, moves.ByID.Ironhead, moves.ByID.Leafstorm, moves.ByID.Protect),
		}},
		{Name: "Measured Force", Pokemon: []engine.PokemonConfig{
			buildPokemon(species.ByID.Scizor, natures.ByName.Adamant, offense, items.ByID.Scizorite, moves.ByID.Bulletpunch, moves.ByID.Uturn, moves.ByID.Knockoff, moves.ByID.Swordsdance),
			buildPokemon(species.ByID.Sylveon, natures.ByName.Modest, special, items.ByID.Fairiumz, moves.ByID.Hypervoice, moves.ByID.Psyshock, moves.ByID.Shadowball, moves.ByID.Quickattack),
			buildPokemon(species.ByID.Mamoswine, natures.ByName.Jolly, offense, items.ByID.Lifeorb, moves.ByID.Iciclecrash, moves.ByID.Earthquake, moves.ByID.Iceshard, moves.ByID.Protect),
		}},
	}

	return
}

// buildPokemon creates a level-50 showcase build with the requested role, item, and moves.
func buildPokemon(mon *species.Species, nature *natures.Nature, points engine.StatSpread, item *items.Item, moveSet ...*moves.Move) (pokemon engine.PokemonConfig) {
	pokemon = engine.PokemonConfig{Species: mon, Moves: moveSet, Item: item, Nature: nature, StatPoints: points, Level: 50}
	return
}

// randomDemoTeams picks distinct teams using a cryptographically secure index source.
func randomDemoTeams() (player demoTeam, opponent demoTeam, err error) {
	var teams []demoTeam = demoTeams()
	var first, second int
	if first, err = randomIndex(len(teams)); err != nil {
		return
	}
	if second, err = randomIndex(len(teams) - 1); err != nil {
		return
	}
	if second >= first {
		second++
	}

	player, opponent = teams[first], teams[second]
	return
}

// randomIndex returns a uniformly selected index below the supplied limit.
func randomIndex(limit int) (index int, err error) {
	if limit <= 0 {
		err = fmt.Errorf("random selection limit must be positive")
		return
	}

	var selected *big.Int
	if selected, err = rand.Int(rand.Reader, big.NewInt(int64(limit))); err != nil {
		return
	}

	index = int(selected.Int64())
	return
}

// playerTeam returns the first preset team for deterministic test battles.
func playerTeam() (team []engine.PokemonConfig) {
	team = demoTeams()[0].Pokemon
	return
}

// aiTeam returns the second preset team for deterministic test battles.
func aiTeam() (team []engine.PokemonConfig) {
	team = demoTeams()[1].Pokemon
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

	action = engine.Action{Kind: engine.ActionUseMove, Move: selected, MegaEvolve: request.CanMegaEvolve, UseZMove: request.CanUseZMove}
	return
}

// chooseAIReplacementAction picks the first available reserve for a required pivot switch.
func chooseAIReplacementAction(request engine.ActionRequest) (action engine.Action) {
	action = engine.Action{Kind: engine.ActionSwitch, SwitchTo: request.Switches[0]}
	return
}
