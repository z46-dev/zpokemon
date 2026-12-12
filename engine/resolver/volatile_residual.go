package resolver

import (
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// applyAdditionalResidual resolves recurring damage and stage changes from newer volatile effects.
func applyAdditionalResidual(state *engine.StateSnapshot, pokemon *engine.Pokemon, target engine.PokemonTarget, events *[]engine.Event) {
	if pokemon.Volatile.Cursed {
		applyResidualHit(pokemon, target, max(1, pokemon.MaxHP/4), "", moves.VolatileCurse, events)
		if pokemon.HP == 0 {
			return
		}
	}

	if pokemon.Volatile.SyrupBombTurns > 0 {
		if applied := applyStatStages(pokemon, moves.StatStages{Speed: -1}); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: target, Target: &target, Volatile: moves.VolatileSyrupbomb, Stages: applied})
		}
	}

	if pokemon.Volatile.OctolockSource != (engine.PokemonTarget{}) {
		if _, err := activePokemon(state, pokemon.Volatile.OctolockSource); err == nil {
			if applied := applyStatStages(pokemon, moves.StatStages{Defense: -1, SpecialDefense: -1}); applied != (moves.StatStages{}) {
				*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: pokemon.Volatile.OctolockSource, Target: &target, Volatile: moves.VolatileOctolock, Stages: applied})
			}
		} else {
			pokemon.Volatile.OctolockSource = engine.PokemonTarget{}
		}
	}
}
