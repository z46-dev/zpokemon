package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// applyResidualDamage applies major status, seed, and partial-trapping damage at the end of a turn.
func applyResidualDamage(state *engine.StateSnapshot, events *[]engine.Event) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		for _, teamIndex := range player.ActiveIndices {
			var pokemon *engine.Pokemon = &player.Team[teamIndex]
			if pokemon.HP <= 0 {
				continue
			}

			applyAdditionalResidual(state, pokemon, engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}, events)
			if pokemon.HP <= 0 {
				continue
			}

			var target engine.PokemonTarget = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
			if state.Field.Weather.Kind == moves.WeatherSandstorm && !sandstormImmune(pokemon) {
				applyWeatherResidualHit(pokemon, target, max(1, pokemon.MaxHP/16), state.Field.Weather.Kind, events)
				if pokemon.HP <= 0 {
					continue
				}
			}

			if state.Field.Weather.Kind == moves.WeatherHail && !hailImmune(pokemon) {
				applyWeatherResidualHit(pokemon, target, max(1, pokemon.MaxHP/16), state.Field.Weather.Kind, events)
				if pokemon.HP <= 0 {
					continue
				}
			}

			var residual int
			switch pokemon.Status {
			case moves.StatusBurn:
				residual = max(1, pokemon.MaxHP/16)
			case moves.StatusPoison:
				residual = max(1, pokemon.MaxHP/8)
			case moves.StatusToxic:
				residual = max(1, pokemon.MaxHP*int(pokemon.ToxicTurns+1)/16)
				if pokemon.ToxicTurns < 15 {
					pokemon.ToxicTurns++
				}
			}

			if residual > 0 {
				applyResidualHit(pokemon, target, residual, pokemon.Status, "", events)
				if pokemon.HP == 0 {
					continue
				}
			}

			if pokemon.LeechSeeded {
				var drained int = applyResidualHit(pokemon, target, max(1, pokemon.MaxHP/8), "", moves.VolatileLeechseed, events)
				if pokemon.HP == 0 {
					continue
				}

				var (
					source    *engine.Pokemon
					sourceErr error
				)

				if source, sourceErr = activePokemon(state, pokemon.LeechSeedSource); sourceErr == nil && source.HP > 0 {
					if healPokemonAmount(source, drained) > 0 {
						*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: pokemon.LeechSeedSource, Target: &pokemon.LeechSeedSource, Move: moves.ByID.Leechseed})
					}
				}
			}

			if pokemon.PartialTrapTurns > 0 {
				var (
					source    *engine.Pokemon
					sourceErr error
				)

				if source, sourceErr = activePokemon(state, pokemon.PartialTrapSource); sourceErr != nil || source.HP <= 0 {
					pokemon.PartialTrapTurns = 0
					pokemon.PartialTrapSource = engine.PokemonTarget{}
					*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatilePartiallytrapped})
				} else {
					applyResidualHit(pokemon, target, max(1, pokemon.MaxHP/8), "", moves.VolatilePartiallytrapped, events)
					if pokemon.PartialTrapTurns > 0 {
						pokemon.PartialTrapTurns--
					}

					if pokemon.HP == 0 {
						continue
					}

					if pokemon.PartialTrapTurns == 0 {
						pokemon.PartialTrapSource = engine.PokemonTarget{}
						*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatilePartiallytrapped})
					}
				}
			}

			if pokemon.Nightmared {
				if pokemon.Status != moves.StatusSleep {
					pokemon.Nightmared = false
					*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: target, Target: &target, Volatile: moves.VolatileNightmare})
				} else {
					applyResidualHit(pokemon, target, max(1, pokemon.MaxHP/4), "", moves.VolatileNightmare, events)
					if pokemon.HP == 0 {
						continue
					}
				}
			}

			if pokemon.SaltCured {
				var saltDamage int = pokemon.MaxHP / 8
				if speciesHasType(pokemon, types.Water) || speciesHasType(pokemon, types.Steel) {
					saltDamage = pokemon.MaxHP / 4
				}

				applyResidualHit(pokemon, target, max(1, saltDamage), "", moves.VolatileSaltcure, events)
				if pokemon.HP == 0 {
					continue
				}
			}

			if pokemon.AquaRing || pokemon.Ingrained || (state.Field.Terrain.Kind == moves.TerrainGrassy && isGrounded(pokemon)) {
				if healPokemonAmount(pokemon, max(1, pokemon.MaxHP/16)) > 0 {
					*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: target, Target: &target})
				}
			}

			var context effectContext = effectContext{state: state, pokemon: pokemon, target: target, events: events}
			dispatchEffects(effectResidual, &context)
		}
	}
}

// hailImmune reports whether ice typing, Overcoat, or Safety Goggles block hail chip.
func hailImmune(pokemon *engine.Pokemon) (immune bool) {
	immune = speciesHasType(pokemon, types.Ice) || (pokemon.Ability == abilities.ByID.Overcoat && !abilitySuppressed(pokemon)) || (pokemon.Item == items.ByID.Safetygoggles && !itemSuppressed(pokemon))
	return
}

// applyWeatherResidualHit applies field chip damage and identifies its weather in the event.
func applyWeatherResidualHit(pokemon *engine.Pokemon, target engine.PokemonTarget, amount int, weather moves.Weather, events *[]engine.Event) {
	var damage int = min(amount, pokemon.HP)
	pokemon.HP -= damage
	*events = append(*events, engine.Event{Kind: engine.EventResidualDamage, Actor: target, Target: &target, Amount: damage, Weather: weather})
	if pokemon.HP == 0 {
		*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: target, Target: &target})
	}
}

// sandstormImmune reports whether a type or ability prevents sand damage.
func sandstormImmune(pokemon *engine.Pokemon) (immune bool) {
	immune = speciesHasType(pokemon, types.Rock) || speciesHasType(pokemon, types.Ground) || speciesHasType(pokemon, types.Steel) || (pokemon.Ability == abilities.ByID.Overcoat && !abilitySuppressed(pokemon)) || (pokemon.Item == items.ByID.Safetygoggles && !itemSuppressed(pokemon))
	return
}

// applyResidualHit subtracts a capped residual hit and emits a faint event when needed.
func applyResidualHit(pokemon *engine.Pokemon, target engine.PokemonTarget, amount int, status moves.Status, volatile moves.VolatileStatus, events *[]engine.Event) (damage int) {
	damage = min(amount, pokemon.HP)
	pokemon.HP -= damage
	*events = append(*events, engine.Event{Kind: engine.EventResidualDamage, Actor: target, Target: &target, Amount: damage, Status: status, Volatile: volatile})
	if pokemon.HP == 0 {
		*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: target, Target: &target})
	}

	return
}
