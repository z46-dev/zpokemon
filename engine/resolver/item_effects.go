package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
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
			var consumed *items.Item = removeHeldItem(context.pokemon)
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

		var consumed *items.Item = removeHeldItem(context.pokemon)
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

	if context.effectiveness > 1 && !unnervePreventsBerry(context.state, context.target.SideID) && resistanceBerryMatches(context.pokemon.Item, context.move.Type) {
		context.effectiveness *= 0.5
		if context.pokemon.Ability == abilities.ByID.Ripen && !abilitySuppressed(context.pokemon) {
			context.effectiveness *= 0.5
		}

		var consumed *items.Item = eatHeldBerry(context.pokemon)
		applyCheekPouch(context.pokemon, context.target, context.events, consumed)
		*context.events = append(*context.events, engine.Event{Kind: engine.EventItemConsumed, Actor: context.target, Target: &context.target, Item: consumed})
	}
}

// applyPostHitItem resolves threshold berries and damage-triggered held items.
func applyPostHitItem(state *engine.StateSnapshot, pokemon *engine.Pokemon, target engine.PokemonTarget, move *moves.Move, hpDamage int, superEffective bool, events *[]engine.Event) {
	if pokemon.Item == nil || hpDamage == 0 || itemSuppressed(pokemon) {
		return
	}

	if pokemon.Item.IsBerry && unnervePreventsBerry(state, target.SideID) {
		return
	}

	var stages moves.StatStages
	switch pokemon.Item {
	case items.ByID.Enigmaberry:
		if !superEffective {
			return
		}

		var ratio moves.EffectRatio = moves.EffectRatio{Numerator: 1, Denominator: 4}
		if pokemon.Ability == abilities.ByID.Ripen && !abilitySuppressed(pokemon) {
			ratio.Numerator = 1
			ratio.Denominator = 2
		}

		if healPokemon(pokemon, ratio) > 0 {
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

	if pokemon.Item.IsBerry && pokemon.Ability == abilities.ByID.Ripen && !abilitySuppressed(pokemon) {
		stages.Attack *= 2
		stages.Defense *= 2
		stages.SpecialAttack *= 2
		stages.SpecialDefense *= 2
		stages.Speed *= 2
	}

	var consumed *items.Item = eatHeldBerry(pokemon)
	if stages != (moves.StatStages{}) {
		if applied := applyStatStages(pokemon, stages); applied != (moves.StatStages{}) {
			*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: target, Target: &target, Stages: applied})
		}
	}

	applyCheekPouch(pokemon, target, events, consumed)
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

		if !statusImmune(context.state, context.pokemon, context.target, status, "", false) && !terrainPreventsStatus(context.state, context.target, status) {
			context.pokemon.Status = status
			*context.events = append(*context.events, engine.Event{Kind: engine.EventStatusChanged, Actor: context.target, Target: &context.target, Status: status})
		}

		return
	}

}

// applyThresholdBerry activates HP and stat berries once their holder is low enough.
func (resolver *Resolver) applyThresholdBerry(context *effectContext) (err error) {
	if context.pokemon.HP <= 0 || context.pokemon.Item == nil || itemSuppressed(context.pokemon) || context.pokemon.Item.IsBerry && unnervePreventsBerry(context.state, context.target.SideID) {
		return
	}

	var (
		threshold int
		amount    int
		stages    moves.StatStages
	)

	switch context.pokemon.Item {
	case items.ByID.Berry:
		threshold, amount = context.pokemon.MaxHP/2, 10
	case items.ByID.Goldberry:
		threshold, amount = context.pokemon.MaxHP/2, 30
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
	case items.ByID.Starfberry:
		threshold = context.pokemon.MaxHP / 4
		var available []moves.StatStages
		if context.pokemon.Stages.Attack < 6 {
			available = append(available, moves.StatStages{Attack: 2})
		}

		if context.pokemon.Stages.Defense < 6 {
			available = append(available, moves.StatStages{Defense: 2})
		}

		if context.pokemon.Stages.SpecialAttack < 6 {
			available = append(available, moves.StatStages{SpecialAttack: 2})
		}

		if context.pokemon.Stages.SpecialDefense < 6 {
			available = append(available, moves.StatStages{SpecialDefense: 2})
		}

		if context.pokemon.Stages.Speed < 6 {
			available = append(available, moves.StatStages{Speed: 2})
		}

		if len(available) == 0 {
			return
		}

		var selected int
		if selected, err = resolver.randomIntn(len(available)); err != nil {
			return
		}

		stages = available[selected]
	default:
		return
	}

	if context.pokemon.Ability == abilities.ByID.Gluttony && !abilitySuppressed(context.pokemon) && threshold > 0 && threshold <= context.pokemon.MaxHP/4 {
		threshold = context.pokemon.MaxHP / 2
	}

	if context.pokemon.Item.IsBerry && context.pokemon.Ability == abilities.ByID.Ripen && !abilitySuppressed(context.pokemon) {
		amount *= 2
		stages.Attack *= 2
		stages.Defense *= 2
		stages.SpecialAttack *= 2
		stages.SpecialDefense *= 2
		stages.Speed *= 2
	}

	if context.pokemon.HP > threshold {
		return
	}

	var consumed *items.Item = eatHeldBerry(context.pokemon)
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
	applyCheekPouch(context.pokemon, context.target, context.events, consumed)
	return
}
