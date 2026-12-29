package main

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/learnsets"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/natures"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/regulation"
)

type speciesBuild struct {
	species   *species.Species
	moves     []*moves.Move
	abilities []*abilities.Ability
}

var heldItemIDs []string = []string{
	"leftovers", "sitrusberry", "lifeorb", "focussash", "choicescarf", "choiceband",
	"choicespecs", "assaultvest", "rockyhelmet", "heavydutyboots", "expertbelt", "lumberry",
}

// randomTeam builds a three-member team from species with generated learnsets.
func randomTeam(random *randomSource, available []speciesBuild) (team []engine.PokemonConfig, err error) {
	if len(available) < 3 {
		err = fmt.Errorf("only %d eligible species are available", len(available))
		return
	}

	team = make([]engine.PokemonConfig, 0, 3)
	var chosen map[*species.Species]bool = make(map[*species.Species]bool, 3)
	for len(team) < 3 {
		var selectedIndex int
		if selectedIndex, err = random.Intn(len(available)); err != nil {
			return
		}

		var selected speciesBuild = available[selectedIndex]
		if chosen[selected.species] {
			continue
		}

		var build engine.PokemonConfig
		if build, err = randomPokemon(random, selected); err != nil {
			return
		}

		team = append(team, build)
		chosen[selected.species] = true
	}

	return
}

// availableSpecies collects base species with four allowed learnset moves.
func availableSpecies(rules *regulation.Regulation) (available []speciesBuild, err error) {
	for _, entry := range species.SpeciesDex.All() {
		if entry == nil || entry.Forme != "" || entry.BaseSpecies != nil || !rules.AllowsSpecies(entry) {
			continue
		}

		var learnset *learnsets.Learnset
		if learnset, _ = learnsets.LearnsetDex.BySpecies(entry); learnset == nil {
			continue
		}

		var build speciesBuild = speciesBuild{species: entry}
		for _, learned := range learnset.Moves {
			if learned.Move != nil && rules.AllowsMove(learned.Move) && usableMove(learned.Move) {
				build.moves = append(build.moves, learned.Move)
			}
		}

		var abilityOptions []*abilities.Ability = compactAbilities([]*abilities.Ability{
			entry.Abilities.Primary, entry.Abilities.Secondary, entry.Abilities.Hidden, entry.Abilities.Special,
		})
		for _, ability := range abilityOptions {
			if rules.AllowsAbility(ability) {
				build.abilities = append(build.abilities, ability)
			}
		}
		if len(build.moves) >= 4 && len(build.abilities) > 0 {
			available = append(available, build)
		}
	}

	if len(available) == 0 {
		err = fmt.Errorf("no eligible species have four allowed moves and an ability")
	}

	return
}

// usableMove limits random teams to damaging moves with directly supported power values.
func usableMove(move *moves.Move) (usable bool) {
	if move == nil {
		return
	}
	if move.BasePowerCallback {
		usable = move.Effects.BasePowerMode != moves.BasePowerModeNone
		return
	}
	usable = move.BasePower > 0 && (move.Category == moves.CategoryPhysical || move.Category == moves.CategorySpecial)
	return
}

// randomPokemon selects a moveset, ability, item, nature, and stat-point spread.
func randomPokemon(random *randomSource, build speciesBuild) (pokemon engine.PokemonConfig, err error) {
	pokemon = engine.PokemonConfig{Species: build.species, Level: 50}
	var selectedMoves map[*moves.Move]bool = make(map[*moves.Move]bool, 4)
	for len(pokemon.Moves) < 4 {
		var index int
		if index, err = random.Intn(len(build.moves)); err != nil {
			return
		}

		if selectedMoves[build.moves[index]] {
			continue
		}

		pokemon.Moves = append(pokemon.Moves, build.moves[index])
		selectedMoves[build.moves[index]] = true
	}

	var index int
	if index, err = random.Intn(len(build.abilities)); err != nil {
		return
	}
	pokemon.Ability = build.abilities[index]

	var allNatures []*natures.Nature = natures.All()
	if index, err = random.Intn(len(allNatures)); err != nil {
		return
	}
	pokemon.Nature = allNatures[index]
	pokemon.StatPoints, err = randomStatPoints(random)
	if err != nil {
		return
	}

	var item *items.Item
	if index, err = random.Intn(len(heldItemIDs) + 1); err != nil {
		return
	}
	if index > 0 {
		item, _ = items.ItemDex.ByID(heldItemIDs[index-1])
	}
	pokemon.Item = item
	return
}

// randomStatPoints distributes the Champions 66-point budget with a 32-point cap.
func randomStatPoints(random *randomSource) (spread engine.StatSpread, err error) {
	var stats []*int = []*int{&spread.HP, &spread.Attack, &spread.Defense, &spread.SpecialAttack, &spread.SpecialDefense, &spread.Speed}
	for remaining := 66; remaining > 0; remaining-- {
		var index int
		if index, err = random.Intn(len(stats)); err != nil {
			return
		}
		if *stats[index] < 32 {
			*stats[index]++
		} else {
			remaining++
		}
	}
	return
}

// compactAbilities drops absent slots and duplicate ability pointers.
func compactAbilities(input []*abilities.Ability) (output []*abilities.Ability) {
	var seen map[*abilities.Ability]bool = make(map[*abilities.Ability]bool, len(input))
	for _, ability := range input {
		if ability != nil && !seen[ability] {
			output = append(output, ability)
			seen[ability] = true
		}
	}
	return
}
