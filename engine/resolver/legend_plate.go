package resolver

import (
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// legendPlateJudgmentType chooses the highest-effectiveness type for Arceus's Judgment.
func legendPlateJudgmentType(target *engine.Pokemon) (element types.Type, found bool) {
	if target == nil || target.Species == nil {
		return
	}

	var bestEffectiveness float64 = 1
	for _, candidate := range types.All() {
		var (
			effectiveness float64
			err           error
		)

		if effectiveness, err = types.Effectiveness(candidate, pokemonTypes(target)...); err != nil || effectiveness <= bestEffectiveness {
			continue
		}

		element = candidate
		bestEffectiveness = effectiveness
		found = true
	}

	return
}
