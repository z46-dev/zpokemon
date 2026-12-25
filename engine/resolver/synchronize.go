package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// applySynchronize reflects eligible major status to the opposing source.
func (resolver *Resolver) applySynchronize(state *engine.StateSnapshot, reflector *engine.Pokemon, reflectorRef engine.PokemonTarget, status moves.Status, action engine.PlayerAction, events *[]engine.Event) {
	if reflector.Ability != abilities.ByID.Synchronize || abilitySuppressed(reflector) || reflectorRef.SideID == action.Actor.SideID {
		return
	}

	switch status {
	case moves.StatusBurn, moves.StatusPoison, moves.StatusToxic, moves.StatusParalysis:
	default:
		return
	}

	var source *engine.Pokemon
	if source, _ = activePokemon(state, action.Actor); source == nil || source.Status != "" || source.HP <= 0 {
		return
	}

	if terrainPreventsStatus(state, action.Actor, status) || statusImmune(state, source, action.Actor, status, types.Normal, false) {
		return
	}

	source.Status = status
	if status == moves.StatusToxic {
		source.ToxicTurns = 0
	}

	*events = append(*events, engine.Event{Kind: engine.EventStatusChanged, Actor: reflectorRef, Move: action.Action.Move, Target: &action.Actor, Status: status})
	dispatchEffects(effectStatusApplied, &effectContext{state: state, pokemon: source, target: action.Actor, status: status, events: events})
}
