package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// clearMajorStatus resets all state attached to a major status condition.
func clearMajorStatus(pokemon *engine.Pokemon) {
	pokemon.Status = ""
	pokemon.SleepTurns = 0
	pokemon.ToxicTurns = 0
}

// applyMajorStatus applies an effect when the target has no status and the type permits it.
func (resolver *Resolver) applyMajorStatus(state *engine.StateSnapshot, target *engine.Pokemon, targetRef engine.PokemonTarget, status moves.Status, moveType types.Type, action engine.PlayerAction, events *[]engine.Event) (applied bool, err error) {
	if action.Action.Move != nil && action.Action.Move.Flags.Has(moves.FlagPowder) && powderImmune(target) {
		return
	}

	var corrosion bool
	if source, sourceErr := activePokemon(state, action.Actor); sourceErr == nil {
		corrosion = source.Ability == abilities.ByID.Corrosion && !abilitySuppressed(source)
	}

	if status == "" || target.Status != "" || terrainPreventsStatus(state, targetRef, status) || statusImmune(state, target, targetRef, status, moveType, corrosion) {
		return
	}

	if status == moves.StatusSleep && battleHasUproar(state) {
		return
	}

	if status == moves.StatusSleep {
		var sleepRoll int
		if sleepRoll, err = resolver.randomIntn(3); err != nil {
			return
		}

		if target.SleepTurns, err = durationForRoll(sleepRoll, 1, 2, 3); err != nil {
			return
		}
	}

	target.Status = status
	if status == moves.StatusToxic {
		target.ToxicTurns = 0
	}

	applied = true
	*events = append(*events, engine.Event{Kind: engine.EventStatusChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Status: status})

	var context effectContext = effectContext{state: state, pokemon: target, target: targetRef, status: status, events: events}
	dispatchEffects(effectStatusApplied, &context)
	resolver.applySynchronize(state, target, targetRef, status, action, events)
	return
}

// terrainPreventsStatus reports whether the target's grounded terrain blocks this condition.
func terrainPreventsStatus(state *engine.StateSnapshot, target engine.PokemonTarget, status moves.Status) (blocked bool) {
	if state.Field.Terrain.Kind != moves.TerrainMisty && !(state.Field.Terrain.Kind == moves.TerrainElectric && status == moves.StatusSleep) {
		return
	}

	var pokemon *engine.Pokemon
	if pokemon, _ = activePokemon(state, target); pokemon != nil {
		blocked = isGrounded(pokemon)
	}

	return
}

// statusImmune reports type immunities for the supported major status conditions.
func statusImmune(state *engine.StateSnapshot, pokemon *engine.Pokemon, target engine.PokemonTarget, status moves.Status, moveType types.Type, corrosion bool) (immune bool) {
	var context effectContext = effectContext{state: state, pokemon: pokemon, target: target, status: status}
	dispatchEffects(effectStatusImmunity, &context)

	if context.immune {
		immune = true
		return
	}

	if flowerVeilProtects(state, target) {
		immune = true
		return
	}

	if status == moves.StatusSleep && sweetVeilProtects(state, target) {
		immune = true
		return
	}

	if (status == moves.StatusPoison || status == moves.StatusToxic) && pastelVeilProtects(state, target) {
		immune = true
		return
	}

	for _, pokemonType := range pokemonTypes(pokemon) {
		switch status {
		case moves.StatusBurn:
			immune = immune || pokemonType == types.Fire
		case moves.StatusFreeze:
			immune = immune || pokemonType == types.Ice
		case moves.StatusParalysis:
			immune = immune || pokemonType == types.Electric || (moveType == types.Electric && pokemonType == types.Ground)
		case moves.StatusPoison, moves.StatusToxic:
			immune = immune || !corrosion && (pokemonType == types.Poison || pokemonType == types.Steel)
		}
	}

	return
}

// pastelVeilProtects checks active allies for an unsuppressed Pastel Veil holder.
func pastelVeilProtects(state *engine.StateSnapshot, target engine.PokemonTarget) (protected bool) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.SideID != target.SideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var ally *engine.Pokemon = &player.Team[teamIndex]
			if ally.Ability == abilities.ByID.Pastelveil && !abilitySuppressed(ally) {
				protected = true
				return
			}
		}
	}

	return
}

// sweetVeilProtects checks active allies for an unsuppressed Sweet Veil holder.
func sweetVeilProtects(state *engine.StateSnapshot, target engine.PokemonTarget) (protected bool) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.SideID != target.SideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var ally *engine.Pokemon = &player.Team[teamIndex]
			if ally.Ability == abilities.ByID.Sweetveil && !abilitySuppressed(ally) {
				protected = true
				return
			}
		}
	}

	return
}

// flowerVeilProtects checks whether Flower Veil guards a Grass-type active ally.
func flowerVeilProtects(state *engine.StateSnapshot, target engine.PokemonTarget) (protected bool) {
	var targetPokemon *engine.Pokemon
	if targetPokemon, _ = activePokemon(state, target); targetPokemon == nil || !speciesHasType(targetPokemon, types.Grass) {
		return
	}

	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.SideID != target.SideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var ally *engine.Pokemon = &player.Team[teamIndex]
			if ally.Ability == abilities.ByID.Flowerveil && !abilitySuppressed(ally) {
				protected = true
				return
			}
		}
	}

	return
}

// applyStatStages clamps all seven battle stage values to the supported range.
func applyStatStages(pokemon *engine.Pokemon, change moves.StatStages) (applied moves.StatStages) {
	if !abilitySuppressed(pokemon) {
		switch pokemon.Ability {
		case abilities.ByID.Simple:
			change.Attack *= 2
			change.Defense *= 2
			change.SpecialAttack *= 2
			change.SpecialDefense *= 2
			change.Speed *= 2
			change.Accuracy *= 2
			change.Evasion *= 2
		case abilities.ByID.Contrary:
			change.Attack *= -1
			change.Defense *= -1
			change.SpecialAttack *= -1
			change.SpecialDefense *= -1
			change.Speed *= -1
			change.Accuracy *= -1
			change.Evasion *= -1
		}
	}

	if pokemon.Volatile.Foresight && change.Evasion > 0 {
		change.Evasion = 0
	}

	var previous moves.StatStages = pokemon.Stages
	pokemon.Stages.Attack = clampStage(previous.Attack + change.Attack)
	pokemon.Stages.Defense = clampStage(previous.Defense + change.Defense)
	pokemon.Stages.SpecialAttack = clampStage(previous.SpecialAttack + change.SpecialAttack)
	pokemon.Stages.SpecialDefense = clampStage(previous.SpecialDefense + change.SpecialDefense)
	pokemon.Stages.Speed = clampStage(previous.Speed + change.Speed)
	pokemon.Stages.Accuracy = clampStage(previous.Accuracy + change.Accuracy)
	pokemon.Stages.Evasion = clampStage(previous.Evasion + change.Evasion)
	applied = moves.StatStages{
		Attack: pokemon.Stages.Attack - previous.Attack, Defense: pokemon.Stages.Defense - previous.Defense,
		SpecialAttack: pokemon.Stages.SpecialAttack - previous.SpecialAttack, SpecialDefense: pokemon.Stages.SpecialDefense - previous.SpecialDefense,
		Speed: pokemon.Stages.Speed - previous.Speed, Accuracy: pokemon.Stages.Accuracy - previous.Accuracy,
		Evasion: pokemon.Stages.Evasion - previous.Evasion,
	}

	return
}

// clampStage keeps a stat stage within the battle limit.
func clampStage(stage int) (clamped int) {
	clamped = max(-6, min(6, stage))
	return
}

// modifiedStat applies one of the seven conventional battle stages to a stat.
func modifiedStat(value, stage int) (modified int) {
	if stage >= 0 {
		modified = value * (2 + stage) / 2
	} else {
		modified = value * 2 / (2 - stage)
	}

	return
}
