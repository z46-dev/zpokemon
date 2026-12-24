package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// aromaVeilProtects checks whether the target or an active ally blocks a mental volatile.
func aromaVeilProtects(state *engine.StateSnapshot, target engine.PokemonTarget, status moves.VolatileStatus) (protected bool) {
	switch status {
	case moves.VolatileAttract, moves.VolatileDisable, moves.VolatileEncore, moves.VolatileHealblock, moves.VolatileTaunt, moves.VolatileTorment:
	default:
		return
	}

	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.SideID != target.SideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var pokemon *engine.Pokemon = &player.Team[teamIndex]
			if pokemon.Ability == abilities.ByID.Aromaveil && !abilitySuppressed(pokemon) {
				protected = true
				return
			}
		}
	}

	return
}
