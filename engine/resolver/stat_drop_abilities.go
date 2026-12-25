package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// applyTargetStatStages applies move stages unless the target's ability protects them.
func applyTargetStatStages(state *engine.StateSnapshot, targetRef engine.PokemonTarget, target, source *engine.Pokemon, stages moves.StatStages) (applied moves.StatStages, blocked bool) {
	if target == nil {
		return
	}

	if target == source {
		applied = applyStatStages(target, stages)
		return
	}

	if hasNegativeStatStage(stages) && flowerVeilProtects(state, targetRef) {
		blocked = true
		return
	}

	if target.Item == items.ByID.Clearamulet && !itemSuppressed(target) && hasNegativeStatStage(stages) {
		blocked = true
		return
	}

	if abilitySuppressed(target) {
		applied = applyStatStages(target, stages)
		return
	}

	switch target.Ability {
	case abilities.ByID.Clearbody, abilities.ByID.Whitesmoke, abilities.ByID.Fullmetalbody:
		blocked = hasNegativeStatStage(stages)
	case abilities.ByID.Hypercutter:
		blocked = stages.Attack < 0
	case abilities.ByID.Bigpecks:
		blocked = stages.Defense < 0
	case abilities.ByID.Keeneye:
		blocked = stages.Accuracy < 0
	case abilities.ByID.Illuminate:
		blocked = stages.Accuracy < 0
	}

	if !blocked {
		applied = applyStatStages(target, stages)
	}

	return
}

// hasNegativeStatStage reports whether an effect attempts to lower any battle stage.
func hasNegativeStatStage(stages moves.StatStages) (negative bool) {
	negative = stages.Attack < 0 || stages.Defense < 0 || stages.SpecialAttack < 0 || stages.SpecialDefense < 0 || stages.Speed < 0 || stages.Accuracy < 0 || stages.Evasion < 0
	return
}

// applyStatDropReaction resolves Defiant and Competitive after an opponent lowers a stage.
func applyStatDropReaction(target, source *engine.Pokemon, targetRef, sourceRef engine.PokemonTarget, move *moves.Move, stages moves.StatStages, events *[]engine.Event) {
	if target == nil || !hasNegativeStatStage(stages) {
		return
	}

	if target.Item == items.ByID.Whiteherb && !itemSuppressed(target) {
		var restored moves.StatStages
		if target.Stages.Attack < 0 {
			restored.Attack = -target.Stages.Attack
		}

		if target.Stages.Defense < 0 {
			restored.Defense = -target.Stages.Defense
		}

		if target.Stages.SpecialAttack < 0 {
			restored.SpecialAttack = -target.Stages.SpecialAttack
		}

		if target.Stages.SpecialDefense < 0 {
			restored.SpecialDefense = -target.Stages.SpecialDefense
		}

		if target.Stages.Speed < 0 {
			restored.Speed = -target.Stages.Speed
		}

		if target.Stages.Accuracy < 0 {
			restored.Accuracy = -target.Stages.Accuracy
		}

		if target.Stages.Evasion < 0 {
			restored.Evasion = -target.Stages.Evasion
		}

		target.Stages.Attack += restored.Attack
		target.Stages.Defense += restored.Defense
		target.Stages.SpecialAttack += restored.SpecialAttack
		target.Stages.SpecialDefense += restored.SpecialDefense
		target.Stages.Speed += restored.Speed
		target.Stages.Accuracy += restored.Accuracy
		target.Stages.Evasion += restored.Evasion
		var consumed *items.Item = removeHeldItem(target)
		*events = append(*events,
			engine.Event{Kind: engine.EventStatStagesChanged, Actor: sourceRef, Move: move, Target: &targetRef, Stages: restored},
			engine.Event{Kind: engine.EventItemConsumed, Actor: targetRef, Target: &targetRef, Item: consumed},
		)

		return
	}

	if target == source {
		return
	}

	if source != nil && !itemSuppressed(target) && target.Item == items.ByID.Adrenalineorb && source.Ability == abilities.ByID.Intimidate {
		if applied := applyStatStages(target, moves.StatStages{Speed: 1}); applied.Speed != 0 {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: sourceRef, Move: move, Target: &targetRef, Stages: applied})
		}

		var consumed *items.Item = removeHeldItem(target)
		*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: targetRef, Target: &targetRef, Item: consumed})
		return
	}

	if abilitySuppressed(target) {
		return
	}

	var boost moves.StatStages
	switch target.Ability {
	case abilities.ByID.Defiant:
		boost.Attack = 2
	case abilities.ByID.Competitive:
		boost.SpecialAttack = 2
	default:
		return
	}

	if applied := applyStatStages(target, boost); applied != (moves.StatStages{}) {
		*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: sourceRef, Move: move, Target: &targetRef, Stages: applied})
	}
}
