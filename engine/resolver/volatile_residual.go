package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// applyAdditionalResidual resolves recurring damage and stage changes from newer volatile effects.
func applyAdditionalResidual(state *engine.StateSnapshot, pokemon *engine.Pokemon, target engine.PokemonTarget, events *[]engine.Event) {
	if pokemon.Status == moves.StatusSleep {
		if badDreamsSource(state, target.SideID) {
			applyResidualHit(pokemon, target, max(1, pokemon.MaxHP/8), "", moves.VolatileBaddreams, events)
			if pokemon.HP == 0 {
				return
			}
		}
	}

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

// badDreamsSource finds one active opposing Bad Dreams holder for residual damage.
func badDreamsSource(state *engine.StateSnapshot, targetSideID string) (found bool) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.SideID == targetSideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var pokemon *engine.Pokemon = &player.Team[teamIndex]
			if pokemon.HP > 0 && pokemon.Ability == abilities.ByID.Baddreams && !abilitySuppressed(pokemon) {
				found = true
				return
			}
		}
	}

	return
}
