package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// healPokemon restores a ratio of maximum HP without exceeding full health.
func healPokemon(pokemon *engine.Pokemon, ratio moves.EffectRatio) (healed int) {
	if ratio.Numerator <= 0 || ratio.Denominator <= 0 || pokemon.HP >= pokemon.MaxHP {
		return
	}

	var amount int = max(1, pokemon.MaxHP*ratio.Numerator/ratio.Denominator)
	healed = healPokemonAmount(pokemon, amount)
	return
}

// healPokemonAmount restores an exact amount without exceeding maximum HP.
func healPokemonAmount(pokemon *engine.Pokemon, amount int) (healed int) {
	if amount <= 0 || pokemon.HP >= pokemon.MaxHP || pokemon.Volatile.HealBlockTurns > 0 {
		return
	}

	healed = min(amount, pokemon.MaxHP-pokemon.HP)
	pokemon.HP += healed
	return
}

// createSubstitute pays one quarter of maximum HP and creates a decoy with that HP.
func createSubstitute(pokemon *engine.Pokemon, action engine.PlayerAction, events *[]engine.Event) (created bool) {
	if pokemon.SubstituteHP > 0 {
		return
	}

	var cost int = max(1, pokemon.MaxHP/4)
	if pokemon.HP <= cost {
		return
	}

	pokemon.HP -= cost
	pokemon.SubstituteHP = cost
	created = true
	*events = append(*events, engine.Event{Kind: engine.EventSubstituteCreated, Actor: action.Actor, Move: action.Action.Move, Target: &action.Actor})
	return
}

// tryProtect applies Protect's consecutive-use chance and one-turn protection.
func (resolver *Resolver) tryProtect(pokemon *engine.Pokemon, protection moves.VolatileStatus, action engine.PlayerAction, events *[]engine.Event) (protected bool, err error) {
	if pokemon.ProtectStreak > 0 {
		var denominator int = 3
		for index := uint8(1); index < pokemon.ProtectStreak && denominator < 1<<20; index++ {
			denominator *= 3
		}

		var roll int
		if roll, err = resolver.randomIntn(denominator); err != nil {
			return
		}

		if roll != 0 {
			pokemon.ProtectStreak = 0
			return
		}
	}

	pokemon.Protecting = true
	pokemon.Protection = protection
	if pokemon.ProtectStreak < 20 {
		pokemon.ProtectStreak++
	}

	protected = true
	*events = append(*events, engine.Event{Kind: engine.EventProtected, Actor: action.Actor, Move: action.Action.Move, Target: &action.Actor, Volatile: protection, VolatileActive: true})
	return
}

// applyProtectionContact resolves contact penalties for protective shield moves.
func (resolver *Resolver) applyProtectionContact(state *engine.StateSnapshot, attacker, defender *engine.Pokemon, action engine.PlayerAction, events *[]engine.Event) (err error) {
	if !moveMakesContact(attacker, action.Action.Move) {
		return
	}

	var target engine.PokemonTarget = action.Actor
	switch defender.Protection {
	case moves.VolatileKingsshield:
		if applied := applyStatStages(attacker, moves.StatStages{Attack: -1}); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: action.Action.Move, Target: &target, Stages: applied})
		}
	case moves.VolatileObstruct:
		if applied := applyStatStages(attacker, moves.StatStages{Defense: -2}); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: action.Action.Move, Target: &target, Stages: applied})
		}
	case moves.VolatileSilktrap:
		if applied := applyStatStages(attacker, moves.StatStages{Speed: -1}); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: action.Actor, Move: action.Action.Move, Target: &target, Stages: applied})
		}
	case moves.VolatileBanefulbunker:
		if _, err = resolver.applyMajorStatus(state, attacker, target, moves.StatusPoison, types.Poison, action, events); err != nil {
			return
		}
	case moves.VolatileBurningbulwark:
		if _, err = resolver.applyMajorStatus(state, attacker, target, moves.StatusBurn, types.Fire, action, events); err != nil {
			return
		}
	case moves.VolatileSpikyshield:
		var damage int = min(max(1, attacker.MaxHP/8), attacker.HP)
		attacker.HP -= damage
		*events = append(*events, engine.Event{Kind: engine.EventProtectionDamage, Actor: action.Actor, Move: action.Action.Move, Target: &target, Amount: damage, Volatile: defender.Protection})
		if attacker.HP == 0 {
			*events = append(*events, engine.Event{Kind: engine.EventPokemonFainted, Actor: action.Actor, Target: &target})
		}
	}

	return
}

// validateMoveEffects rejects generated mechanics outside this implementation slice.
func validateMoveEffects(move *moves.Move) (err error) {
	if err = validateStatusMove(move); err != nil {
		return
	}
	switch move.Effects.BasePowerMode {
	case moves.BasePowerModeNone, moves.BasePowerModeTargetWeight, moves.BasePowerModeWeightRatio:
	default:
		err = fmt.Errorf("move %q has unsupported variable base-power mode %q", move.Name, move.Effects.BasePowerMode)
		return
	}

	if move.Category == moves.CategoryStatus {
		if len(move.Effects.Secondaries) > 0 {
			err = fmt.Errorf("status move %q has unsupported secondary effects", move.Name)
			return
		}

		if move.Effects.Boosts == (moves.StatStages{}) && move.Effects.SelfBoosts == (moves.StatStages{}) && move.Effects.Status == "" && move.Effects.SelfStatus == "" && move.Effects.Heal == (moves.EffectRatio{}) && move.Effects.VolatileStatus == "" && move.Effects.SelfVolatile == "" && move.Effects.PPDrain == 0 && move.Effects.Weather == moves.WeatherNone && move.Effects.Terrain == moves.TerrainNone && !move.Effects.SelfFaint {
			err = fmt.Errorf("status move %q has no supported effects", move.Name)
			return
		}
	}

	if move.Effects.PPDrain < 0 || (move.Effects.RestoreAllPP && !move.Effects.SelfFaint) || (len(move.Effects.PPBasePower) > 0 && len(move.Effects.PPBasePower) != 5) {
		err = fmt.Errorf("move %q has invalid PP effect data", move.Name)
		return
	}

	for _, power := range move.Effects.PPBasePower {
		if power <= 0 {
			err = fmt.Errorf("move %q has invalid PP-based power %d", move.Name, power)
			return
		}
	}

	if move.Effects.Heal != (moves.EffectRatio{}) && (move.Effects.Heal.Numerator <= 0 || move.Effects.Heal.Denominator <= 0) {
		err = fmt.Errorf("move %q has invalid healing ratio", move.Name)
		return
	}

	if move.Effects.Drain != (moves.EffectRatio{}) && (move.Effects.Drain.Numerator <= 0 || move.Effects.Drain.Denominator <= 0) {
		err = fmt.Errorf("move %q has invalid drain ratio", move.Name)
		return
	}

	if move.Effects.Recoil != (moves.EffectRatio{}) && (move.Effects.Recoil.Numerator <= 0 || move.Effects.Recoil.Denominator <= 0) {
		err = fmt.Errorf("move %q has invalid recoil ratio", move.Name)
		return
	}

	if move.Effects.MultiHit.Minimum < 0 || move.Effects.MultiHit.Maximum < move.Effects.MultiHit.Minimum || (move.Effects.MultiHit.Minimum == 0) != (move.Effects.MultiHit.Maximum == 0) {
		err = fmt.Errorf("move %q has invalid multihit range", move.Name)
		return
	}

	if move.Effects.MultiHit.Maximum > 0 && move.Effects.MultiHit.Minimum == 1 {
		err = fmt.Errorf("move %q has unsupported one-hit multihit range", move.Name)
		return
	}

	for _, secondary := range move.Effects.Secondaries {
		if secondary.Chance < 1 || secondary.Chance > 100 {
			err = fmt.Errorf("move %q has invalid secondary effect chance %d", move.Name, secondary.Chance)
			return
		}

		if secondary.Status != "" && !supportedStatus(secondary.Status) {
			err = fmt.Errorf("move %q has unsupported secondary status %q", move.Name, secondary.Status)
			return
		}

		if secondary.VolatileStatus != "" && !supportedVolatile(secondary.VolatileStatus) {
			err = fmt.Errorf("move %q has unsupported secondary volatile effect %q", move.Name, secondary.VolatileStatus)
			return
		}
	}

	return
}
