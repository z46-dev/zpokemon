package resolver

import (
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// tickAdditionalVolatiles expires timed effects and one-turn flags after residual damage.
func (resolver *Resolver) tickAdditionalVolatiles(pokemon *engine.Pokemon, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	if pokemon.Volatile.EmbargoTurns > 0 {
		pokemon.Volatile.EmbargoTurns--
		if pokemon.Volatile.EmbargoTurns == 0 {
			appendVolatileEnd(events, target, moves.VolatileEmbargo)
		}
	}

	if pokemon.Volatile.HealBlockTurns > 0 {
		pokemon.Volatile.HealBlockTurns--
		if pokemon.Volatile.HealBlockTurns == 0 {
			appendVolatileEnd(events, target, moves.VolatileHealblock)
		}
	}

	if pokemon.Volatile.SyrupBombTurns > 0 {
		pokemon.Volatile.SyrupBombTurns--
		if pokemon.Volatile.SyrupBombTurns == 0 {
			appendVolatileEnd(events, target, moves.VolatileSyrupbomb)
		}
	}

	if pokemon.Volatile.LockedTurns > 0 {
		var lockedMove *moves.Move = pokemon.Volatile.LockedMove
		if pokemon.Status == moves.StatusSleep {
			pokemon.Volatile.LockedTurns = 0
			pokemon.Volatile.LockedMove = nil
			pokemon.Volatile.LockedMoveUses = 0
			appendVolatileEnd(events, target, moves.VolatileLockedmove)
		} else {
			pokemon.Volatile.LockedTurns--
		}

		if pokemon.Volatile.LockedTurns == 0 && pokemon.Volatile.LockedMove != nil {
			pokemon.Volatile.LockedMove = nil
			pokemon.Volatile.LockedMoveUses = 0
			appendVolatileEnd(events, target, moves.VolatileLockedmove)
			if isConfusingLockedMove(lockedMove) && pokemon.ConfusionTurns == 0 {
				var confusionRoll int
				if confusionRoll, err = resolver.randomIntn(4); err != nil {
					return
				}

				if pokemon.ConfusionTurns, err = durationForRoll(confusionRoll, 2, 3, 4, 5); err != nil {
					return
				}

				*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatileConfusion, VolatileActive: true})
			}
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

	if pokemon.Volatile.LaserFocusTurns > 0 {
		pokemon.Volatile.LaserFocusTurns--
		if pokemon.Volatile.LaserFocusTurns == 0 {
			pokemon.Volatile.LaserFocus = false
			appendVolatileEnd(events, target, moves.VolatileLaserfocus)
		}
	}

	if pokemon.Volatile.RoostTurns > 0 {
		pokemon.Volatile.RoostTurns--
		if pokemon.Volatile.RoostTurns == 0 {
			pokemon.Volatile.Roosting = false
			pokemon.Volatile.RoostedFlying = false
			appendVolatileEnd(events, target, moves.VolatileRoost)
		}
	}

	if pokemon.Volatile.TauntTurns > 0 {
		pokemon.Volatile.TauntTurns--
		if pokemon.Volatile.TauntTurns == 0 {
			appendVolatileEnd(events, target, moves.VolatileTaunt)
		}
	}

	if pokemon.Volatile.DisableTurns > 0 {
		pokemon.Volatile.DisableTurns--
		if pokemon.Volatile.DisableTurns == 0 {
			pokemon.Volatile.DisabledMove = nil
			appendVolatileEnd(events, target, moves.VolatileDisable)
		}
	}

	if pokemon.Volatile.EncoreTurns > 0 {
		pokemon.Volatile.EncoreTurns--
		if pokemon.Volatile.EncoreTurns == 0 {
			pokemon.Volatile.EncoreMove = nil
			appendVolatileEnd(events, target, moves.VolatileEncore)
		}
	}

	if pokemon.Volatile.ElectrifyTurns > 0 {
		pokemon.Volatile.ElectrifyTurns--
		if pokemon.Volatile.ElectrifyTurns == 0 {
			pokemon.Volatile.Electrified = false
			appendVolatileEnd(events, target, moves.VolatileElectrify)
		}
	}

	for _, status := range []moves.VolatileStatus{moves.VolatileFollowme, moves.VolatileRagepowder, moves.VolatileSpotlight, moves.VolatileHelpinghand, moves.VolatileSnatch, moves.VolatileMagiccoat} {
		if clearOneTurnVolatile(pokemon, status) {
			appendVolatileEnd(events, target, status)
		}
	}

	return
}

// isConfusingLockedMove identifies attacks that confuse their user when a lock naturally ends.
func isConfusingLockedMove(move *moves.Move) (confuses bool) {
	if move == nil {
		return
	}

	switch move.ID {
	case moves.ByID.Outrage.ID, moves.ByID.Petaldance.ID, moves.ByID.Ragingfury.ID, moves.ByID.Thrash.ID:
		confuses = true
	}

	return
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
	}

	return
}

// appendVolatileEnd records when a temporary condition stops affecting battle actions.
func appendVolatileEnd(events *[]engine.Event, target engine.PokemonTarget, status moves.VolatileStatus) {
	*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: status})
}
