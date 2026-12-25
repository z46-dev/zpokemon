package engine

import (
	"fmt"
	"strings"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/natures"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/regulation"
)

// initializeSides validates side composition and copies participant teams.
func (battle *Battle) initializeSides(sides []SideConfig, activeCounts []int) (err error) {
	var (
		playerIDs map[string]bool = make(map[string]bool)
		sideIDs   map[string]bool = make(map[string]bool, len(sides))
	)

	for sideIndex, sideConfig := range sides {
		if sideConfig.ID == "" || sideIDs[sideConfig.ID] {
			err = fmt.Errorf("side ID must be nonempty and unique")
			return
		}

		if len(sideConfig.Players) == 0 {
			err = fmt.Errorf("side %q must have at least one participant", sideConfig.ID)
			return
		}

		sideIDs[sideConfig.ID] = true

		var (
			side        Side = Side{ID: sideConfig.ID, ActiveSlots: activeCounts[sideIndex]}
			activeSlots int
		)

		for _, config := range sideConfig.Players {
			if config.ID == "" || playerIDs[config.ID] {
				err = fmt.Errorf("player ID must be nonempty and unique")
				return
			}

			if len(config.Team) == 0 || len(config.Team) > maximumTeamSize {
				err = fmt.Errorf("player %q must have between one and %d Pokémon", config.ID, maximumTeamSize)
				return
			}

			if config.ActiveSlots == 0 {
				config.ActiveSlots = 1
				if len(sideConfig.Players) == 1 {
					config.ActiveSlots = activeCounts[sideIndex]
				}
			}

			if config.ActiveSlots < 1 || config.ActiveSlots > len(config.Team) {
				err = fmt.Errorf("player %q active slots must fit its team", config.ID)
				return
			}

			playerIDs[config.ID] = true
			activeSlots += config.ActiveSlots
			var player Player = Player{
				ID: config.ID, SideID: sideConfig.ID, Name: config.Name,
				Team: make([]Pokemon, len(config.Team)),
			}

			if len(config.ActiveTeamIndices) > 0 {
				if len(config.ActiveTeamIndices) != config.ActiveSlots {
					err = fmt.Errorf("player %q active team indices do not match its active-slot count", config.ID)
					return
				}

				player.ActiveIndices = append([]int(nil), config.ActiveTeamIndices...)
			} else {
				player.ActiveIndices = make([]int, config.ActiveSlots)
				for activeIndex := range player.ActiveIndices {
					player.ActiveIndices[activeIndex] = activeIndex
				}
			}

			var seenActiveIndices map[int]bool = make(map[int]bool, len(player.ActiveIndices))
			for _, activeIndex := range player.ActiveIndices {
				if activeIndex < 0 || activeIndex >= len(config.Team) || seenActiveIndices[activeIndex] {
					err = fmt.Errorf("player %q has an invalid or duplicate active team index", config.ID)
					return
				}

				seenActiveIndices[activeIndex] = true
			}

			for teamIndex, build := range config.Team {
				if player.Team[teamIndex], err = createPokemon(build, battle.regulation.StatMode(), battle.regulation.PPMode()); err != nil {
					err = fmt.Errorf("player %q team slot %d: %w", config.ID, teamIndex, err)
					return
				}

				if err = validateRegulation(battle.regulation, player.Team[teamIndex]); err != nil {
					err = fmt.Errorf("player %q team slot %d: %w", config.ID, teamIndex, err)
					return
				}
			}

			battle.state.Players = append(battle.state.Players, player)
			side.PlayerIDs = append(side.PlayerIDs, player.ID)
		}

		if activeSlots != activeCounts[sideIndex] {
			err = fmt.Errorf("side %q configures %d active Pokémon but its format requires %d", side.ID, activeSlots, activeCounts[sideIndex])
			return
		}

		battle.state.Sides = append(battle.state.Sides, side)
	}

	return
}

// Regulation returns the immutable rules used by this battle.
func (battle *Battle) Regulation() (rules *regulation.Regulation) {
	rules = battle.regulation
	return
}

// validateRegulation enforces the regulation's species, move, ability, and item filters.
func validateRegulation(regulationData *regulation.Regulation, pokemon Pokemon) (err error) {
	if !regulationData.AllowsSpecies(pokemon.Species) {
		err = fmt.Errorf("species %q is disallowed by regulation %q", pokemon.Species.Name, regulationData.Name())
		return
	}

	for _, move := range pokemon.Moves {
		if !regulationData.AllowsMove(move) {
			err = fmt.Errorf("move %q is disallowed by regulation %q", move.Name, regulationData.Name())
			return
		}
	}

	if !regulationData.AllowsAbility(pokemon.Ability) {
		err = fmt.Errorf("ability is disallowed by regulation %q", regulationData.Name())
		return
	}

	if !regulationData.AllowsItem(pokemon.Item) {
		err = fmt.Errorf("item is disallowed by regulation %q", regulationData.Name())
		return
	}

	return
}

// createPokemon validates a build and calculates its full-health battle state.
func createPokemon(build PokemonConfig, mode StatMode, ppMode regulation.PPMode) (pokemon Pokemon, err error) {
	if build.Species == nil {
		err = fmt.Errorf("species is required")
		return
	}

	if build.Gender > GenderFemale {
		err = fmt.Errorf("gender is invalid")
		return
	}

	if len(build.Moves) == 0 || len(build.Moves) > 4 {
		err = fmt.Errorf("a battle Pokémon must have between one and four moves")
		return
	}

	var speciesData *species.Species = build.Species
	if build.Item != nil {
		for _, form := range build.Species.OtherFormes {
			if formUsesHeldItem(form, build.Item, build.Ability) && !strings.Contains(form.Forme, "Mega") && !strings.Contains(form.Forme, "Tera") && form.Forme != "Ultra" {
				speciesData = form
				break
			}
		}
	}

	for _, move := range build.Moves {
		if move == nil {
			err = fmt.Errorf("moves must not contain nil entries")
			return
		}
	}

	var pp []MovePP
	if pp, err = initializeMovePP(build.Moves, build.PPUps, ppMode); err != nil {
		return
	}

	var (
		alignment         *natures.Nature = build.StatAlignment
		nature            *natures.Nature = build.Nature
		calculationNature *natures.Nature
		battleLevel       uint8 = build.Level
		stats             StatSpread
	)

	if nature == nil {
		nature = natures.ByName.Hardy
	}

	if alignment == nil {
		alignment = nature
	}

	if build.Nature != nil && !build.Nature.IsValid() {
		err = fmt.Errorf("nature is invalid")
		return
	}

	if alignment != nil && !alignment.IsValid() {
		err = fmt.Errorf("stat alignment is invalid")
		return
	}

	calculationNature = nature
	if mode == StatModeChampions {
		calculationNature = alignment
	}

	if stats, err = CalculateStats(speciesData, build.Level, calculationNature, build.EVs, build.IVs, build.StatPoints, mode); err != nil {
		return
	}

	if mode == StatModeChampions {
		battleLevel = 50
	}

	pokemon = Pokemon{
		Species: speciesData, Types: append([]types.Type(nil), speciesData.Types...), Moves: append([]*moves.Move(nil), build.Moves...), Ability: build.Ability,
		PP: pp, Item: build.Item, Gender: build.Gender, Level: battleLevel, Nature: nature, StatAlignment: alignment,
		EVs: build.EVs, IVs: build.IVs, StatPoints: build.StatPoints, Stats: stats,
		HP: stats.HP, MaxHP: stats.HP,
	}

	if pokemon.Ability == nil {
		pokemon.Ability = speciesData.Abilities.Primary
	}

	return
}

// formUsesHeldItem matches direct required items and Multitype's alternate Arceus items.
func formUsesHeldItem(form *species.Species, item *items.Item, selectedAbility *abilities.Ability) (matches bool) {
	if form == nil || item == nil {
		return
	}

	if form.RequiredItem == item {
		matches = true
		return
	}

	if form.Abilities.Primary != abilities.ByID.Multitype || selectedAbility != nil && selectedAbility != abilities.ByID.Multitype {
		return
	}

	for _, requiredItem := range form.RequiredItems {
		if requiredItem == item {
			matches = true
			return
		}
	}

	return
}

// validatePokemon checks a combatant's runtime HP and move state.
func validatePokemon(pokemon *Pokemon) (err error) {
	if pokemon.Species == nil {
		err = fmt.Errorf("species is required")
		return
	}

	if pokemon.MaxHP <= 0 || pokemon.HP < 0 || pokemon.HP > pokemon.MaxHP {
		err = fmt.Errorf("HP must be between zero and a positive maximum")
		return
	}

	if len(pokemon.Moves) == 0 || len(pokemon.Moves) > 4 {
		err = fmt.Errorf("a battle Pokémon must have between one and four moves")
		return
	}

	for _, move := range pokemon.Moves {
		if move == nil {
			err = fmt.Errorf("moves must not contain nil entries")
			return
		}
	}

	if err = pokemon.EnsureMovePP(); err != nil {
		return
	}

	return
}
