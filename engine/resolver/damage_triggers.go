package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// applyKnockoutAbility grants the attacker boosts from abilities that activate after a knockout.
func applyKnockoutAbility(pokemon *engine.Pokemon, target engine.PokemonTarget, move *moves.Move, events *[]engine.Event) {
	if pokemon.HP <= 0 || abilitySuppressed(pokemon) {
		return
	}

	var stages moves.StatStages
	switch pokemon.Ability {
	case abilities.ByID.Moxie, abilities.ByID.Chillingneigh, abilities.ByID.Asoneglastrier:
		stages.Attack = 1
	case abilities.ByID.Grimneigh, abilities.ByID.Asonespectrier:
		stages.SpecialAttack = 1
	case abilities.ByID.Beastboost:
		stages = highestNonHPStage(pokemon.Stats)
	}

	if applied := applyStatStages(pokemon, stages); applied != (moves.StatStages{}) {
		*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: target, Move: move, Target: &target, Stages: applied})
	}
}

// highestNonHPStage selects the greatest non-HP stat for Beast Boost.
func highestNonHPStage(stats engine.StatSpread) (stages moves.StatStages) {
	var highest int = max(stats.Attack, stats.Defense, stats.SpecialAttack, stats.SpecialDefense, stats.Speed)
	switch highest {
	case stats.Attack:
		stages.Attack = 1
	case stats.Defense:
		stages.Defense = 1
	case stats.SpecialAttack:
		stages.SpecialAttack = 1
	case stats.SpecialDefense:
		stages.SpecialDefense = 1
	case stats.Speed:
		stages.Speed = 1
	}

	return
}

// applyDamageTriggeredAbility resolves stage changes caused by crossing HP thresholds or taking a hit.
func applyDamageTriggeredAbility(defender, attacker *engine.Pokemon, move *moves.Move, initialHP int, attackerTarget, defenderTarget engine.PokemonTarget, events *[]engine.Event) {
	if abilitySuppressed(defender) {
		return
	}

	var stages moves.StatStages
	switch defender.Ability {
	case abilities.ByID.Angershell:
		if initialHP*2 > defender.MaxHP && defender.HP*2 <= defender.MaxHP {
			stages = moves.StatStages{Attack: 1, Defense: -1, SpecialAttack: 1, SpecialDefense: -1, Speed: 1}
		}
	case abilities.ByID.Berserk:
		if initialHP*2 > defender.MaxHP && defender.HP*2 <= defender.MaxHP {
			stages.SpecialAttack = 1
		}
	case abilities.ByID.Weakarmor:
		if move.Category == moves.CategoryPhysical {
			stages = moves.StatStages{Defense: -1, Speed: 2}
		}
	case abilities.ByID.Rattled:
		if move.Type == types.Bug || move.Type == types.Dark || move.Type == types.Ghost {
			stages.Speed = 1
		}
	case abilities.ByID.Watercompaction:
		if move.Type == types.Water {
			stages.Defense = 2
		}
	case abilities.ByID.Steamengine:
		if move.Type == types.Fire || move.Type == types.Water {
			stages.Speed = 6
		}
	case abilities.ByID.Stamina:
		stages.Defense = 1
	case abilities.ByID.Justified:
		if move.Type == types.Dark {
			stages.Attack = 1
		}
	case abilities.ByID.Electromorphosis:
		defender.Charged = true
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: attackerTarget, Move: move, Target: &defenderTarget, Volatile: moves.VolatileCharge, VolatileActive: true})
	case abilities.ByID.Windpower:
		if move.Flags.Has(moves.FlagWind) {
			defender.Charged = true
			*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: attackerTarget, Move: move, Target: &defenderTarget, Volatile: moves.VolatileCharge, VolatileActive: true})
		}
	}

	if applied := applyStatStages(defender, stages); applied != (moves.StatStages{}) {
		*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: attackerTarget, Move: move, Target: &defenderTarget, Stages: applied})
		applyStatDropReaction(defender, attacker, defenderTarget, attackerTarget, move, applied, events)
	}
}
