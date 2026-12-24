package resolver

import (
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// applyDamageItem handles shared type, choice, and resistance-item families.
func applyDamageItem(context *effectContext) {
	if context.move == nil {
		return
	}

	if context.attacking {
		if boostType, found := heldTypeBoost(context.pokemon.Item); found && boostType == context.move.Type {
			context.basePowerMultiplier *= 1.2
		}

		switch context.pokemon.Item {
		case items.ByID.Choiceband:
			if context.move.Category == moves.CategoryPhysical {
				context.attackMultiplier *= 1.5
			}
		case items.ByID.Choicespecs:
			if context.move.Category == moves.CategorySpecial {
				context.attackMultiplier *= 1.5
			}
		case items.ByID.Muscleband:
			if context.move.Category == moves.CategoryPhysical {
				context.basePowerMultiplier *= 1.1
			}
		case items.ByID.Wiseglasses:
			if context.move.Category == moves.CategorySpecial {
				context.basePowerMultiplier *= 1.1
			}
		case items.ByID.Expertbelt:
			if context.effectiveness > 1 {
				context.basePowerMultiplier *= 1.2
			}
		case items.ByID.Lifeorb:
			context.basePowerMultiplier *= 1.3
		}

		if isGem(context.pokemon.Item) && gemBoostsType(context.pokemon.Item, context.move.Type) {
			context.basePowerMultiplier *= 1.3
			var consumed *items.Item = context.pokemon.Item
			context.pokemon.Item = nil
			*context.events = append(*context.events, engine.Event{Kind: engine.EventItemConsumed, Actor: context.target, Target: &context.target, Item: consumed})
		}

		return
	}

	if context.pokemon.Item == items.ByID.Assaultvest && context.move.Category == moves.CategorySpecial {
		context.defenseMultiplier *= 1.5
	}

	if context.pokemon.Item == items.ByID.Eviolite && context.pokemon.Species != nil && len(context.pokemon.Species.Evos) > 0 {
		context.defenseMultiplier *= 1.5
	}
}

// applyTypeItemImmunity handles Air Balloon before Ground-type damage is calculated.
func applyTypeItemImmunity(context *effectContext) {
	if context.move.Type == types.Ground && context.pokemon.Item == items.ByID.Airballoon && !itemSuppressed(context.pokemon) {
		context.immune = true
		var consumed *items.Item = context.pokemon.Item
		context.pokemon.Item = nil
		*context.events = append(*context.events, engine.Event{Kind: engine.EventItemConsumed, Actor: context.target, Target: &context.target, Item: consumed})
	}
}

// applyFinalDamageItem resolves effects that depend on final type effectiveness.
func applyFinalDamageItem(context *effectContext) {
	if context.move == nil {
		return
	}

	if context.attacking {
		if context.pokemon.Item == items.ByID.Expertbelt && context.effectiveness > 1 {
			context.effectiveness *= 1.2
		}

		return
	}

	if context.effectiveness > 1 && resistanceBerryMatches(context.pokemon.Item, context.move.Type) {
		context.effectiveness *= 0.5
		var consumed *items.Item = context.pokemon.Item
		context.pokemon.Item = nil
		*context.events = append(*context.events, engine.Event{Kind: engine.EventItemConsumed, Actor: context.target, Target: &context.target, Item: consumed})
	}
}

// applyPostHitItem resolves threshold berries and damage-triggered held items.
func applyPostHitItem(pokemon *engine.Pokemon, target engine.PokemonTarget, move *moves.Move, hpDamage int, superEffective bool, events *[]engine.Event) {
	if pokemon.Item == nil || hpDamage == 0 || itemSuppressed(pokemon) {
		return
	}

	var stages moves.StatStages
	switch pokemon.Item {
	case items.ByID.Enigmaberry:
		if !superEffective {
			return
		}

		if healPokemon(pokemon, moves.EffectRatio{Numerator: 1, Denominator: 4}) > 0 {
			*events = append(*events, engine.Event{Kind: engine.EventHealed, Actor: target, Target: &target})
		}
	case items.ByID.Keeberry:
		if move.Category == moves.CategoryPhysical {
			stages.Defense = 1
		}
	case items.ByID.Marangaberry:
		if move.Category == moves.CategorySpecial {
			stages.SpecialDefense = 1
		}
	case items.ByID.Weaknesspolicy:
		if !superEffective {
			return
		}

		stages.Attack = 2
		stages.SpecialAttack = 2
	default:
		return
	}

	var consumed *items.Item = pokemon.Item
	pokemon.Item = nil
	if stages != (moves.StatStages{}) {
		if applied := applyStatStages(pokemon, stages); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: target, Target: &target, Stages: applied})
		}
	}

	*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: target, Target: &target, Item: consumed})
}

// applyResidualItem resolves threshold healing and stat berries after residual effects.
func applyResidualItem(context *effectContext) {
	if context.pokemon.HP <= 0 || context.pokemon.Item == nil {
		return
	}

	if context.pokemon.Item == items.ByID.Blacksludge {
		if speciesHasType(context.pokemon, types.Poison) {
			if healPokemon(context.pokemon, moves.EffectRatio{Numerator: 1, Denominator: 16}) > 0 {
				*context.events = append(*context.events, engine.Event{Kind: engine.EventHealed, Actor: context.target, Target: &context.target})
			}
		} else {
			applyResidualHit(context.pokemon, context.target, max(1, context.pokemon.MaxHP/8), "", "", context.events)
		}

		return
	}

	if context.pokemon.Status == "" && (context.pokemon.Item == items.ByID.Flameorb || context.pokemon.Item == items.ByID.Toxicorb) {
		var status moves.Status = moves.StatusBurn
		if context.pokemon.Item == items.ByID.Toxicorb {
			status = moves.StatusToxic
		}

		if !statusImmune(context.state, context.pokemon, context.target, status, "") && !terrainPreventsStatus(context.state, context.target, status) {
			context.pokemon.Status = status
			*context.events = append(*context.events, engine.Event{Kind: engine.EventStatusChanged, Actor: context.target, Target: &context.target, Status: status})
		}

		return
	}

	applyThresholdBerry(context)
}

// applyThresholdBerry activates HP and stat berries once their holder is low enough.
func applyThresholdBerry(context *effectContext) {
	if context.pokemon.HP <= 0 || context.pokemon.Item == nil || itemSuppressed(context.pokemon) {
		return
	}

	var (
		threshold int
		amount    int
		stages    moves.StatStages
	)

	switch context.pokemon.Item {
	case items.ByID.Oranberry:
		threshold, amount = context.pokemon.MaxHP/2, 10
	case items.ByID.Sitrusberry:
		threshold, amount = context.pokemon.MaxHP/2, max(1, context.pokemon.MaxHP/4)
	case items.ByID.Berryjuice:
		threshold, amount = context.pokemon.MaxHP/2, 20
	case items.ByID.Figyberry, items.ByID.Wikiberry, items.ByID.Magoberry, items.ByID.Aguavberry, items.ByID.Iapapaberry:
		threshold, amount = context.pokemon.MaxHP/2, max(1, context.pokemon.MaxHP/3)
	case items.ByID.Liechiberry:
		threshold, stages.Attack = context.pokemon.MaxHP/4, 1
	case items.ByID.Ganlonberry:
		threshold, stages.Defense = context.pokemon.MaxHP/4, 1
	case items.ByID.Salacberry:
		threshold, stages.Speed = context.pokemon.MaxHP/4, 1
	case items.ByID.Petayaberry:
		threshold, stages.SpecialAttack = context.pokemon.MaxHP/4, 1
	case items.ByID.Apicotberry:
		threshold, stages.SpecialDefense = context.pokemon.MaxHP/4, 1
	default:
		return
	}

	if context.pokemon.HP > threshold {
		return
	}

	var consumed *items.Item = context.pokemon.Item
	context.pokemon.Item = nil
	if amount > 0 {
		if healPokemonAmount(context.pokemon, amount) > 0 {
			*context.events = append(*context.events, engine.Event{Kind: engine.EventHealed, Actor: context.target, Target: &context.target})
		}
	}

	if stages != (moves.StatStages{}) {
		if applied := applyStatStages(context.pokemon, stages); applied != (moves.StatStages{}) {
			*context.events = append(*context.events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: context.target, Target: &context.target, Stages: applied})
		}
	}

	*context.events = append(*context.events, engine.Event{Kind: engine.EventItemConsumed, Actor: context.target, Target: &context.target, Item: consumed})
}
