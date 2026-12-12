package resolver

import (
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// tickAdditionalVolatiles expires timed effects and one-turn flags after residual damage.
func tickAdditionalVolatiles(pokemon *engine.Pokemon, target engine.PokemonTarget, events *[]engine.Event) {
	if pokemon.Volatile.EmbargoTurns > 0 {
		pokemon.Volatile.EmbargoTurns--
	}

	if pokemon.Volatile.HealBlockTurns > 0 {
		pokemon.Volatile.HealBlockTurns--
	}

	if pokemon.Volatile.SyrupBombTurns > 0 {
		pokemon.Volatile.SyrupBombTurns--
		if pokemon.Volatile.SyrupBombTurns == 0 {
			appendVolatileEnd(events, target, moves.VolatileSyrupbomb)
		}
	}

	if pokemon.Volatile.LockedTurns > 0 {
		pokemon.Volatile.LockedTurns--
		if pokemon.Volatile.LockedTurns == 0 {
			pokemon.Volatile.LockedMove = nil
			pokemon.Volatile.LockedMoveUses = 0
			appendVolatileEnd(events, target, moves.VolatileLockedmove)
		}
	}

	if pokemon.Volatile.UproarTurns > 0 {
		pokemon.Volatile.UproarTurns--
		if pokemon.Volatile.UproarTurns == 0 {
			pokemon.Volatile.UproarMove = nil
			appendVolatileEnd(events, target, moves.VolatileUproar)
		}
	}

	if pokemon.Volatile.PowderTurns > 0 {
		pokemon.Volatile.PowderTurns--
		if pokemon.Volatile.PowderTurns == 0 {
			pokemon.Volatile.Powdered = false
			appendVolatileEnd(events, target, moves.VolatilePowder)
		}
	}

	if pokemon.Volatile.ElectrifyTurns > 0 {
		pokemon.Volatile.ElectrifyTurns--
		if pokemon.Volatile.ElectrifyTurns == 0 {
			pokemon.Volatile.Electrified = false
			appendVolatileEnd(events, target, moves.VolatileElectrify)
		}
	}

	for _, status := range []moves.VolatileStatus{moves.VolatileFollowme, moves.VolatileRagepowder, moves.VolatileSpotlight, moves.VolatileHelpinghand, moves.VolatileSnatch, moves.VolatileMagiccoat, moves.VolatileRoost, moves.VolatileLaserfocus} {
		if clearOneTurnVolatile(pokemon, status) {
			appendVolatileEnd(events, target, status)
		}
	}
}

// clearOneTurnVolatile clears a flag whose effect only lasts through the current turn.
func clearOneTurnVolatile(pokemon *engine.Pokemon, status moves.VolatileStatus) (cleared bool) {
	switch status {
	case moves.VolatileFollowme:
		cleared, pokemon.Volatile.FollowMe = pokemon.Volatile.FollowMe, false
	case moves.VolatileRagepowder:
		cleared, pokemon.Volatile.RagePowder = pokemon.Volatile.RagePowder, false
	case moves.VolatileSpotlight:
		cleared, pokemon.Volatile.Spotlight = pokemon.Volatile.Spotlight, false
	case moves.VolatileHelpinghand:
		cleared, pokemon.Volatile.HelpingHand = pokemon.Volatile.HelpingHand, false
	case moves.VolatileSnatch:
		cleared, pokemon.Volatile.Snatching = pokemon.Volatile.Snatching, false
	case moves.VolatileMagiccoat:
		cleared, pokemon.Volatile.MagicCoat = pokemon.Volatile.MagicCoat, false
	case moves.VolatileRoost:
		cleared, pokemon.Volatile.Roosting = pokemon.Volatile.Roosting, false
	case moves.VolatileLaserfocus:
		cleared, pokemon.Volatile.LaserFocus = pokemon.Volatile.LaserFocus, false
	}

	return
}

// appendVolatileEnd records when a temporary condition stops affecting battle actions.
func appendVolatileEnd(events *[]engine.Event, target engine.PokemonTarget, status moves.VolatileStatus) {
	*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: status})
}
