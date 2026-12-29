package heuristic

import (
	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// targetPokemon finds visible targets for the candidate without exposing hidden battle state.
func targetPokemon(decision clembot.Decision, action engine.Action) (targets []engine.PokemonView) {
	if action.Target != nil {
		for _, participant := range decision.View.Opponents {
			if participant.ID == action.Target.PlayerID && action.Target.TeamIndex >= 0 && action.Target.TeamIndex < len(participant.Team) {
				targets = append(targets, participant.Team[action.Target.TeamIndex])
				return
			}
		}
		return
	}

	for _, participant := range decision.View.Opponents {
		for _, pokemon := range participant.Team {
			if pokemon.Active && pokemon.Health.Value > 0 {
				targets = append(targets, pokemon)
			}
		}
	}
	return
}

// activeTypes returns current battle types, falling back to the species' base types.
func activeTypes(pokemon engine.Pokemon) (elements []types.Type) {
	elements = append(elements, pokemon.Types...)
	if len(elements) == 0 && pokemon.Species != nil {
		elements = append(elements, pokemon.Species.Types...)
	}
	return
}

// containsType checks whether a typed set contains the requested element.
func containsType(elements []types.Type, wanted types.Type) (found bool) {
	for _, element := range elements {
		if element == wanted {
			found = true
			return
		}
	}
	return
}

// healthRatio normalizes visible health values while preserving hidden-health policy.
func healthRatio(current, maximum int) (ratio float64) {
	if maximum > 0 {
		ratio = float64(current) / float64(maximum)
	}
	return
}

// healthReadingRatio normalizes a public HP reading without exposing hidden raw HP.
func healthReadingRatio(current, maximum float64) (ratio float64) {
	if maximum > 0 {
		ratio = current / maximum
	}
	return
}

// stageValue gives a small bounded preference to beneficial stat changes.
func stageValue(stages moves.StatStages) (score float64) {
	score = 0.12 * float64(stages.Attack+stages.Defense+stages.SpecialAttack+stages.SpecialDefense+stages.Speed)
	return
}

// sortSuggestions orders scores descending and preserves input order for ties.
func sortSuggestions(suggestions []clembot.Suggestion) {
	for index := 1; index < len(suggestions); index++ {
		for candidate := index; candidate > 0 && suggestions[candidate].Score > suggestions[candidate-1].Score; candidate-- {
			suggestions[candidate], suggestions[candidate-1] = suggestions[candidate-1], suggestions[candidate]
		}
	}
}
