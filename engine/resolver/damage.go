package resolver

import (
	"fmt"
	"math"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// damage calculates standard base damage, random variation, STAB, and type effectiveness.
func (resolver *Resolver) damage(state *engine.StateSnapshot, attacker, defender engine.Pokemon, move *moves.Move) (amount int, effectiveness float64, critical bool, err error) {
	var attack, defense int
	switch move.Category {
	case moves.CategoryPhysical:
		attack = attacker.Stats.Attack
		defense = defender.Stats.Defense
	case moves.CategorySpecial:
		attack = attacker.Stats.SpecialAttack
		defense = defender.Stats.SpecialDefense
	default:
		err = fmt.Errorf("move %q has unsupported category %q", move.Name, move.Category)
		return
	}

	if (attacker.Volatile.PowerTrick || attacker.Volatile.PowerShift) && move.Category == moves.CategoryPhysical {
		attack = attacker.Stats.Defense
	}

	if attack <= 0 || defense <= 0 || attacker.Level == 0 {
		err = fmt.Errorf("damage requires positive combat stats and level")
		return
	}

	if critical, err = resolver.isCritical(attacker, move); err != nil {
		return
	}

	var (
		attackStage  int = moveAttackStage(attacker, move)
		defenseStage int = moveDefenseStage(defender, move)
	)

	if critical {
		attackStage = max(0, attackStage)
		defenseStage = min(0, defenseStage)
	}

	attack = modifiedStat(attack, attackStage)
	defense = modifiedStat(defense, defenseStage)
	if state.Field.Weather.Kind == moves.WeatherSnow && move.Category == moves.CategoryPhysical && speciesHasType(&defender, types.Ice) {
		defense = defense * 3 / 2
	}

	if attacker.Status == moves.StatusBurn && move.Category == moves.CategoryPhysical {
		attack /= 2
	}

	var basePower int = move.BasePower
	if len(move.Effects.PPBasePower) > 0 {
		var (
			remainingPP int
			movePP      engine.MovePP
			found       bool
		)

		if movePP, found = attacker.MovePPFor(move); found {
			remainingPP = movePP.Current
		}

		basePower = move.Effects.PPBasePower[min(remainingPP, len(move.Effects.PPBasePower)-1)]
	}

	if move == moves.ByID.Spitup {
		basePower *= int(attacker.Volatile.Stockpile)
	}

	if attacker.Charged && move.Type == types.Electric {
		basePower *= 2
	}

	if attacker.Volatile.DefenseCurled && (move == moves.ByID.Rollout || move == moves.ByID.Iceball) {
		basePower *= 2
	}

	if (move == moves.ByID.Rollout || move == moves.ByID.Iceball) && attacker.Volatile.LockedMoveUses > 1 {
		basePower *= 1 << min(int(attacker.Volatile.LockedMoveUses-1), 4)
	}

	if attacker.Volatile.HelpingHand {
		basePower = basePower * 3 / 2
		attacker.Volatile.HelpingHand = false
	}

	if state.Field.Weather.Kind == moves.WeatherSun || state.Field.Weather.Kind == moves.WeatherHarshSun {
		if move.Type == types.Fire {
			basePower = basePower * 3 / 2
		} else if move.Type == types.Water {
			basePower /= 2
		}
	}

	if state.Field.Weather.Kind == moves.WeatherRain || state.Field.Weather.Kind == moves.WeatherHeavyRain {
		if move.Type == types.Water {
			basePower = basePower * 3 / 2
		} else if move.Type == types.Fire {
			basePower /= 2
		}
	}

	if state.Field.Terrain.Kind == moves.TerrainElectric && isGrounded(&attacker) && move.Type == types.Electric {
		basePower = basePower * 13 / 10
	}

	if state.Field.Terrain.Kind == moves.TerrainGrassy && isGrounded(&attacker) && move.Type == types.Grass {
		basePower = basePower * 13 / 10
	}

	if state.Field.Terrain.Kind == moves.TerrainPsychic && isGrounded(&attacker) && move.Type == types.Psychic {
		basePower = basePower * 13 / 10
	}

	if state.Field.Terrain.Kind == moves.TerrainGrassy && isGrounded(&defender) && (move == moves.ByID.Earthquake || move == moves.ByID.Bulldoze || move == moves.ByID.Magnitude) {
		basePower /= 2
	}

	var (
		typelessStruggle bool = move == moves.ByID.Struggle
		base             int  = (((2*int(attacker.Level)/5 + 2) * basePower * attack / defense) / 50) + 2
		variation        int
	)

	if variation, err = resolver.randomIntn(16); err != nil {
		return
	}

	base = base * (85 + variation) / 100
	if critical {
		base = base * 3 / 2
	}

	var sameType bool
	if !typelessStruggle {
		for _, element := range attacker.Species.Types {
			if element == move.Type {
				sameType = true
				break
			}
		}
	}

	if sameType {
		base = int(math.Floor(float64(base) * resolver.rules.SameTypeAttackBonus()))
	}

	var effectContext effectContext = effectContext{pokemon: &defender, move: move}
	dispatchEffects(effectTypeImmunity, &effectContext)
	if typelessStruggle {
		effectiveness = 1
	} else if move.Type == types.Ground && (defender.MagnetRiseTurns > 0 || defender.TelekinesisTurns > 0 || effectContext.immune) {
		effectiveness = 0
	} else {
		var defendingTypes []types.Type = defender.Species.Types
		if defender.Volatile.Roosting && defender.Volatile.RoostedFlying {
			defendingTypes = withoutType(defendingTypes, types.Flying)
			if len(defendingTypes) == 0 {
				defendingTypes = append(defendingTypes, types.Normal)
			}
		}

		if defender.Volatile.Foresight && (move.Type == types.Normal || move.Type == types.Fighting) {
			defendingTypes = withoutType(defendingTypes, types.Ghost)
		}

		if defender.Volatile.MiracleEye && move.Type == types.Psychic {
			defendingTypes = withoutType(defendingTypes, types.Dark)
		}

		if defender.Grounded {
			defendingTypes = make([]types.Type, 0, len(defender.Species.Types))
			for _, defendingType := range defender.Species.Types {
				if defendingType != types.Flying {
					defendingTypes = append(defendingTypes, defendingType)
				}
			}
		}

		if len(defendingTypes) == 0 {
			effectiveness = 1
		} else if effectiveness, err = types.Effectiveness(move.Type, defendingTypes...); err != nil {
			return
		}

		if state.Field.Weather.Kind == moves.WeatherStrongWinds && speciesHasType(&defender, types.Flying) && effectiveness > 1 {
			var withoutFlying []types.Type = withoutType(defendingTypes, types.Flying)
			if len(withoutFlying) == 0 {
				withoutFlying = []types.Type{types.Normal}
			}

			var flyingNeutralized float64
			if flyingNeutralized, err = types.Effectiveness(move.Type, withoutFlying...); err != nil {
				return
			}

			if flyingNeutralized < effectiveness {
				effectiveness = flyingNeutralized
			}
		}
	}

	if state.Field.Terrain.Kind == moves.TerrainMisty && isGrounded(&defender) && move.Type == types.Dragon {
		effectiveness *= 0.5
	}

	if move.Type == types.Fire && defender.Tarred {
		effectiveness *= 2
	}

	if (state.Field.Weather.Kind == moves.WeatherHarshSun && move.Type == types.Water) || (state.Field.Weather.Kind == moves.WeatherHeavyRain && move.Type == types.Fire) {
		effectiveness = 0
	}

	if effectiveness == 0 {
		return
	}

	if move.Flags.Has(moves.FlagMinimize) && defender.Volatile.Minimized {
		effectiveness *= 2
	}

	if defender.Volatile.GlaiveRush {
		effectiveness *= 2
	}

	base = max(int(math.Floor(float64(base)*effectiveness)), 1)
	amount = base
	return
}

// isCritical rolls critical-hit odds from the move and active critical-stage effects.
func (resolver *Resolver) isCritical(attacker engine.Pokemon, move *moves.Move) (critical bool, err error) {
	var stage int = max(0, move.CritRatio-1)
	if attacker.Volatile.FocusEnergy {
		stage += 2
	}

	if attacker.Volatile.DragonCheer {
		stage++
		if speciesHasType(&attacker, types.Dragon) {
			stage++
		}
	}

	if attacker.Volatile.LaserFocus || stage >= 3 {
		critical = true
		return
	}

	var denominator int
	switch stage {
	case 0:
		denominator = 24
	case 1:
		denominator = 8
	case 2:
		denominator = 2
	}

	var roll int
	if roll, err = resolver.randomIntn(denominator); err != nil {
		return
	}

	critical = roll == 0
	return
}

// withoutType returns a compact copy of a type list without one temporary immunity type.
func withoutType(elements []types.Type, removed types.Type) (remaining []types.Type) {
	remaining = make([]types.Type, 0, len(elements))
	for _, element := range elements {
		if element != removed {
			remaining = append(remaining, element)
		}
	}

	return
}

// moveAttackStage selects the stage matching a move's damage category.
func moveAttackStage(attacker engine.Pokemon, move *moves.Move) (stage int) {
	if move.Category == moves.CategoryPhysical {
		stage = attacker.Stages.Attack
	} else {
		stage = attacker.Stages.SpecialAttack
	}

	return
}

// moveDefenseStage selects the stage matching a move's damage category.
func moveDefenseStage(defender engine.Pokemon, move *moves.Move) (stage int) {
	if move.Category == moves.CategoryPhysical {
		stage = defender.Stages.Defense
	} else {
		stage = defender.Stages.SpecialDefense
	}

	return
}
