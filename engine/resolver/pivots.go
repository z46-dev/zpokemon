package resolver

import (
	"slices"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// canPivot checks that the attacker landed its pivot move and has a legal reserve.
func canPivot(state engine.StateSnapshot, actor engine.PokemonTarget) (allowed bool) {
	var (
		pokemon   *engine.Pokemon
		lookupErr error
	)

	if pokemon, lookupErr = activePokemon(&state, actor); lookupErr != nil || pokemon.HP <= 0 {
		return
	}

	if !shedShellActive(pokemon) && (pokemon.PartialTrapTurns > 0 || pokemon.Ingrained || pokemon.Volatile.OctolockSource != (engine.PokemonTarget{}) || pokemon.Volatile.NoRetreat || trappedByAbility(&state, actor, pokemon)) {
		return
	}

	for _, player := range state.Players {
		if player.ID != actor.PlayerID || player.SideID != actor.SideID {
			continue
		}

		for teamIndex, reserve := range player.Team {
			if !slices.Contains(player.ActiveIndices, teamIndex) && reserve.HP > 0 {
				allowed = true
				return
			}
		}
	}

	return
}

// moveUsedSince reports whether the selected damaging move landed during this action.
func moveUsedSince(events []engine.Event, start int, actor engine.PokemonTarget, move *moves.Move) (used bool) {
	for _, event := range events[start:] {
		if event.Kind == engine.EventMoveUsed && event.Actor == actor && event.Move == move {
			used = true
			return
		}
	}

	return
}
