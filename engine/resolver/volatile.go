package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// resetTurnConditions clears one-turn protection and stale protection chains.
func resetTurnConditions(state *engine.StateSnapshot) {
	for playerIndex := range state.Players {
		for pokemonIndex := range state.Players[playerIndex].Team {
			var pokemon *engine.Pokemon = &state.Players[playerIndex].Team[pokemonIndex]
			if !pokemon.Protecting {
				pokemon.ProtectStreak = 0
			}

			pokemon.Protecting = false
			pokemon.Protection = ""
		}
	}
}

// clearFlinch removes unused one-turn flinch conditions after action resolution.
func clearFlinch(state *engine.StateSnapshot) {
	for playerIndex := range state.Players {
		for pokemonIndex := range state.Players[playerIndex].Team {
			state.Players[playerIndex].Team[pokemonIndex].Flinched = false
			state.Players[playerIndex].Team[pokemonIndex].Enduring = false
		}
	}
}

// tickVolatileStatuses advances turn counters and removes effects that expire.
func (resolver *Resolver) tickVolatileStatuses(state *engine.StateSnapshot, events *[]engine.Event) (err error) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		for _, teamIndex := range player.ActiveIndices {
			var (
				pokemon *engine.Pokemon      = &player.Team[teamIndex]
				target  engine.PokemonTarget = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
			)

			tickAdditionalVolatiles(pokemon, target, events)

			if pokemon.MagnetRiseTurns > 0 {
				pokemon.MagnetRiseTurns--
				if pokemon.MagnetRiseTurns == 0 {
					*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatileMagnetrise})
				}
			}

			if pokemon.TelekinesisTurns > 0 {
				pokemon.TelekinesisTurns--
				if pokemon.TelekinesisTurns == 0 {
					*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatileTelekinesis})
				}
			}

			if pokemon.TauntTurns > 0 {
				pokemon.TauntTurns--
				if pokemon.TauntTurns == 0 {
					*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatileTaunt})
				}
			}

			if pokemon.DisableTurns > 0 {
				pokemon.DisableTurns--
				if pokemon.DisableTurns == 0 {
					pokemon.DisabledMove = nil
					*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatileDisable})
				}
			}

			if pokemon.EncoreTurns > 0 {
				pokemon.EncoreTurns--
				if pokemon.EncoreTurns == 0 {
					pokemon.EncoreMove = nil
					*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatileEncore})
				}
			}

			if pokemon.YawnTurns > 0 {
				pokemon.YawnTurns--
				if pokemon.YawnTurns == 0 {
					*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: pokemon.YawnSource, Target: &target, Move: pokemon.YawnMove, Volatile: moves.VolatileYawn})
					if pokemon.HP > 0 && pokemon.Status == "" {
						var sleepRoll int
						if sleepRoll, err = resolver.randomIntn(3); err != nil {
							return
						}

						pokemon.Status = moves.StatusSleep
						if pokemon.SleepTurns, err = durationForRoll(sleepRoll, 1, 2, 3); err != nil {
							return
						}
						*events = append(*events, engine.Event{Kind: engine.EventStatusChanged, Actor: pokemon.YawnSource, Target: &target, Move: pokemon.YawnMove, Status: moves.StatusSleep})
					}

					pokemon.YawnSource = engine.PokemonTarget{}
					pokemon.YawnMove = nil
				}
			}
		}
	}

	return
}

// canAct applies major-status restrictions before a combatant executes its move.
func (resolver *Resolver) canAct(pokemon *engine.Pokemon, action engine.PlayerAction, events *[]engine.Event) (canAct bool, err error) {
	canAct = true
	if pokemon.Volatile.MustRecharge {
		pokemon.Volatile.MustRecharge = false
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Volatile: moves.VolatileMustrecharge})
		*events = append(*events, engine.Event{Kind: engine.EventMoveFailed, Actor: action.Actor, Move: action.Action.Move})
		canAct = false
		return
	}

	if pokemon.Volatile.Attracted {
		var attractionRoll int
		if attractionRoll, err = resolver.randomIntn(2); err != nil {
			return
		}

		if attractionRoll == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventMoveFailed, Actor: action.Actor, Move: action.Action.Move, Volatile: moves.VolatileAttract})
			canAct = false
			return
		}
	}

	var wasFlinched bool
	switch pokemon.Status {
	case moves.StatusSleep:
		if pokemon.SleepTurns == 0 {
			pokemon.Status = ""
			*events = append(*events, engine.Event{Kind: engine.EventStatusChanged, Actor: action.Actor})
			return
		}

		pokemon.SleepTurns--
		canAct = false
	case moves.StatusFreeze:
		var thawRoll int
		if thawRoll, err = resolver.randomIntn(5); err != nil {
			return
		}

		if thawRoll == 0 {
			pokemon.Status = ""
			*events = append(*events, engine.Event{Kind: engine.EventStatusChanged, Actor: action.Actor})
			return
		}

		canAct = false
	case moves.StatusParalysis:
		var paralysisRoll int
		if paralysisRoll, err = resolver.randomIntn(4); err != nil {
			return
		}
		canAct = paralysisRoll != 0
	}

	if pokemon.Flinched {
		wasFlinched = true
		pokemon.Flinched = false
		canAct = false
	}

	if canAct && pokemon.ConfusionTurns > 0 {
		pokemon.ConfusionTurns--
		if pokemon.ConfusionTurns == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Volatile: moves.VolatileConfusion, VolatileActive: false})
		} else {
			var confusionRoll int
			if confusionRoll, err = resolver.randomIntn(3); err != nil {
				return
			}

			if confusionRoll == 0 {
				if err = resolver.applyConfusionDamage(pokemon, action, events); err != nil {
					return
				}

				canAct = false
			}
		}
	}

	if !canAct {
		var event engine.Event = engine.Event{Kind: engine.EventMoveFailed, Actor: action.Actor, Move: action.Action.Move, Status: pokemon.Status}
		if wasFlinched {
			event.Status = ""
		}

		*events = append(*events, event)
	}

	pokemon.Volatile.GlaiveRush = false
	return
}

// applyConfusionDamage computes self-hit damage without type effectiveness or STAB.
func (resolver *Resolver) applyConfusionDamage(pokemon *engine.Pokemon, action engine.PlayerAction, events *[]engine.Event) (err error) {
	var (
		attack    int = modifiedStat(pokemon.Stats.Attack, pokemon.Stages.Attack)
		defense   int = modifiedStat(pokemon.Stats.Defense, pokemon.Stages.Defense)
		variation int
	)

	if attack <= 0 || defense <= 0 || pokemon.Level == 0 {
		err = fmt.Errorf("confusion damage requires positive combat stats and level")
		return
	}

	if variation, err = resolver.randomIntn(16); err != nil {
		return
	}

	var damage int = (((2*int(pokemon.Level)/5+2)*40*attack/defense)/50 + 2) * (85 + variation) / 100
	damage = min(max(1, damage), pokemon.HP)
	pokemon.HP -= damage

	var target engine.PokemonTarget = action.Actor
	*events = append(*events, engine.Event{Kind: engine.EventConfusionDamage, Actor: action.Actor, Move: action.Action.Move, Target: &target, Amount: damage})
	if pokemon.HP == 0 {
		*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &target})
	}

	return
}
