package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// isCritical rolls critical-hit odds from the move and active critical-stage effects.
func (resolver *Resolver) isCritical(attacker, defender engine.Pokemon, move *moves.Move) (critical bool, err error) {
	if (defender.Ability == abilities.ByID.Battlearmor || defender.Ability == abilities.ByID.Shellarmor) && !abilitySuppressed(&defender) {
		return
	}

	if attacker.Ability == abilities.ByID.Merciless && defender.Status == moves.StatusPoison && !abilitySuppressed(&attacker) {
		critical = true
		return
	}

	var stage int = max(0, move.CritRatio-1)
	if attacker.Ability == abilities.ByID.Superluck && !abilitySuppressed(&attacker) {
		stage++
	}

	if !itemSuppressed(&attacker) && (attacker.Item == items.ByID.Scopelens || attacker.Item == items.ByID.Razorclaw) {
		stage++
	}

	if attacker.LansatBerryBoosted {
		stage += 2
	}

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
