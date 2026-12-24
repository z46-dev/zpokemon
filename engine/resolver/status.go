package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// applyMajorStatus applies an effect when the target has no status and the type permits it.
func (resolver *Resolver) applyMajorStatus(state *engine.StateSnapshot, target *engine.Pokemon, targetRef engine.PokemonTarget, status moves.Status, moveType types.Type, action engine.PlayerAction, events *[]engine.Event) (applied bool, err error) {
	if action.Action.Move != nil && action.Action.Move.Flags.Has(moves.FlagPowder) && powderImmune(target) {
		return
	}

	if status == "" || target.Status != "" || terrainPreventsStatus(state, targetRef, status) || statusImmune(state, target, targetRef, status, moveType) {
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

	var context effectContext = effectContext{pokemon: target, target: targetRef, status: status, events: events}
	dispatchEffects(effectStatusApplied, &context)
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
func statusImmune(state *engine.StateSnapshot, pokemon *engine.Pokemon, target engine.PokemonTarget, status moves.Status, moveType types.Type) (immune bool) {
	var context effectContext = effectContext{state: state, pokemon: pokemon, target: target, status: status}
	dispatchEffects(effectStatusImmunity, &context)

	if context.immune {
		immune = true
		return
	}

	if status == moves.StatusSleep && sweetVeilProtects(state, target) {
		immune = true
		return
	}

	for _, pokemonType := range pokemon.Species.Types {
		switch status {
		case moves.StatusBurn:
			immune = immune || pokemonType == types.Fire
		case moves.StatusFreeze:
			immune = immune || pokemonType == types.Ice
		case moves.StatusParalysis:
			immune = immune || pokemonType == types.Electric || (moveType == types.Electric && pokemonType == types.Ground)
		case moves.StatusPoison, moves.StatusToxic:
			immune = immune || pokemonType == types.Poison || pokemonType == types.Steel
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

// applyStatStages clamps all seven battle stage values to the supported range.
func applyStatStages(pokemon *engine.Pokemon, change moves.StatStages) (applied moves.StatStages) {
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

// effectiveSpeed applies stat stages and the paralysis speed reduction.
func effectiveSpeed(pokemon engine.Pokemon) (speed int) {
	speed = modifiedStat(pokemon.Stats.Speed, pokemon.Stages.Speed)
	if pokemon.Status == moves.StatusParalysis {
		speed /= 2
	}

	return
}

// effectiveSpeedInField applies field, status, and item speed multipliers.
func effectiveSpeedInField(pokemon engine.Pokemon, field engine.FieldState) (speed int) {
	speed = effectiveSpeed(pokemon)
	if pokemon.Ability == abilities.ByID.Quickfeet && pokemon.Status != "" && !abilitySuppressed(&pokemon) {
		speed = modifiedStat(pokemon.Stats.Speed, pokemon.Stages.Speed) * 3 / 2
	}

	if pokemon.Item == items.ByID.Choicescarf && !itemSuppressed(&pokemon) {
		speed = speed * 3 / 2
	}

	if abilitySuppressed(&pokemon) {
		return
	}

	switch pokemon.Ability {
	case abilities.ByID.Swiftswim:
		if field.Weather.Kind == moves.WeatherRain || field.Weather.Kind == moves.WeatherHeavyRain {
			speed *= 2
		}
	case abilities.ByID.Chlorophyll:
		if field.Weather.Kind == moves.WeatherSun || field.Weather.Kind == moves.WeatherHarshSun {
			speed *= 2
		}
	case abilities.ByID.Sandrush:
		if field.Weather.Kind == moves.WeatherSandstorm {
			speed *= 2
		}
	case abilities.ByID.Slushrush:
		if field.Weather.Kind == moves.WeatherSnow || field.Weather.Kind == moves.WeatherHail {
			speed *= 2
		}
	case abilities.ByID.Surgesurfer:
		if field.Terrain.Kind == moves.TerrainElectric && isGrounded(&pokemon) {
			speed *= 2
		}
	}

	return
}

// modifiedAccuracy applies the attacker's accuracy and target's evasion stages.
func modifiedAccuracy(accuracy int, attacker, defender engine.Pokemon) (modified int) {
	var stage int = attacker.Stages.Accuracy - defender.Stages.Evasion
	stage = clampStage(stage)
	if stage >= 0 {
		modified = accuracy * (3 + stage) / 3
	} else {
		modified = accuracy * 3 / (3 - stage)
	}

	modified = max(1, min(100, modified))
	if attacker.Ability == abilities.ByID.Compoundeyes && !abilitySuppressed(&attacker) {
		modified = min(100, modified*13/10)
	}

	if attacker.Ability == abilities.ByID.Hustle && !abilitySuppressed(&attacker) {
		modified = max(1, modified*4/5)
	}

	if attacker.Item == items.ByID.Widelens && !itemSuppressed(&attacker) {
		modified = min(100, modified*11/10)
	}

	if (defender.Item == items.ByID.Brightpowder || defender.Item == items.ByID.Laxincense) && !itemSuppressed(&defender) {
		modified = max(1, modified*9/10)
	}

	return
}

// validateStatusMove ensures a status move only requests supported primary effects.
func validateStatusMove(move *moves.Move) (err error) {
	if move.Effects.Status != "" && !supportedStatus(move.Effects.Status) {
		err = fmt.Errorf("move %q has unsupported status %q", move.Name, move.Effects.Status)
		return
	}

	if move.Effects.SelfStatus != "" && !supportedStatus(move.Effects.SelfStatus) {
		err = fmt.Errorf("move %q has unsupported self status %q", move.Name, move.Effects.SelfStatus)
		return
	}

	if move.Effects.VolatileStatus != "" && !supportedVolatile(move.Effects.VolatileStatus) {
		err = fmt.Errorf("move %q has unsupported volatile effect %q", move.Name, move.Effects.VolatileStatus)
		return
	}

	if move.Effects.SelfVolatile != "" && !supportedVolatile(move.Effects.SelfVolatile) {
		err = fmt.Errorf("move %q has unsupported self volatile effect %q", move.Name, move.Effects.SelfVolatile)
		return
	}

	for _, secondary := range move.Effects.Secondaries {
		if secondary.Status != "" && !supportedStatus(secondary.Status) {
			err = fmt.Errorf("move %q has unsupported secondary status %q", move.Name, secondary.Status)
			return
		}

		if secondary.VolatileStatus != "" && !supportedVolatile(secondary.VolatileStatus) {
			err = fmt.Errorf("move %q has unsupported secondary volatile effect %q", move.Name, secondary.VolatileStatus)
			return
		}

		if secondary.SelfStatus != "" && !supportedStatus(secondary.SelfStatus) {
			err = fmt.Errorf("move %q has unsupported self secondary status %q", move.Name, secondary.SelfStatus)
			return
		}

		if secondary.SelfVolatile != "" && !supportedVolatile(secondary.SelfVolatile) {
			err = fmt.Errorf("move %q has unsupported self secondary volatile effect %q", move.Name, secondary.SelfVolatile)
			return
		}
	}

	return
}

// supportedStatus reports whether a major status has resolver behavior.
func supportedStatus(status moves.Status) (supported bool) {
	switch status {
	case moves.StatusBurn, moves.StatusFreeze, moves.StatusParalysis, moves.StatusPoison, moves.StatusToxic, moves.StatusSleep:
		supported = true
	}

	return
}
