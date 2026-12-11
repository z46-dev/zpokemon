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

	var (
		base      int = (((2*int(attacker.Level)/5 + 2) * move.BasePower * attack / defense) / 50) + 2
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

	if effectiveness, err = types.Effectiveness(move.Type, defender.Species.Types...); err != nil {
		return
	}

	if effectiveness == 0 {
		return
	}

	base = max(int(math.Floor(float64(base)*effectiveness)), 1)
	amount = base
	return
}
