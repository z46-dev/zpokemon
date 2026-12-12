package resolver

import (
	"fmt"
	"math"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// damage calculates standard base damage, random variation, STAB, and type effectiveness.
func (resolver *Resolver) damage(attacker, defender engine.Pokemon, move *moves.Move) (amount int, effectiveness float64, err error) {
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

	if attack <= 0 || defense <= 0 || attacker.Level == 0 {
		err = fmt.Errorf("damage requires positive combat stats and level")
		return
	}

	attack = modifiedStat(attack, moveAttackStage(attacker, move))
	defense = modifiedStat(defense, moveDefenseStage(defender, move))
	if attacker.Status == moves.StatusBurn && move.Category == moves.CategoryPhysical {
		attack /= 2
	}

	var basePower int = move.BasePower
	if attacker.Charged && move.Type == types.Electric {
		basePower *= 2
	}

	var (
		base      int = (((2*int(attacker.Level)/5 + 2) * basePower * attack / defense) / 50) + 2
		variation int
	)

	if variation, err = resolver.randomIntn(16); err != nil {
		return
	}

	base = base * (85 + variation) / 100

	var sameType bool
	for _, element := range attacker.Species.Types {
		if element == move.Type {
			sameType = true
			break
		}
	}

	if sameType {
		base = int(math.Floor(float64(base) * resolver.rules.SameTypeAttackBonus()))
	}

	if move.Type == types.Ground && (defender.MagnetRiseTurns > 0 || defender.TelekinesisTurns > 0) {
		effectiveness = 0
	} else {
		var defendingTypes []types.Type = defender.Species.Types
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
	}

	if move.Type == types.Fire && defender.Tarred {
		effectiveness *= 2
	}

	if effectiveness == 0 {
		return
	}

	base = max(int(math.Floor(float64(base)*effectiveness)), 1)
	amount = base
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
