package resolver

import (
	"fmt"
	"math"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// damage calculates standard base damage, random variation, STAB, and type effectiveness.
func (resolver *Resolver) damage(state *engine.StateSnapshot, attacker, defender *engine.Pokemon, move *moves.Move, attackerTarget, defenderTarget engine.PokemonTarget, events *[]engine.Event) (amount int, effectiveness float64, critical bool, err error) {
	if attacker.Item == items.ByID.Lansatberry && attacker.HP*4 <= attacker.MaxHP && !itemSuppressed(attacker) {
		attacker.LansatBerryBoosted = true

		var consumed *items.Item = removeHeldItem(attacker)
		*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: attackerTarget, Target: &attackerTarget, Item: consumed})
	}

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

	if critical, err = resolver.isCritical(*attacker, *defender, move); err != nil {
		return
	}

	var (
		attackStage  int = moveAttackStage(*attacker, move)
		defenseStage int = moveDefenseStage(*defender, move)
	)

	if move.IgnoreDefensive {
		defenseStage = 0
	}

	if critical {
		attackStage = max(0, attackStage)
		defenseStage = min(0, defenseStage)
	}

	if defender.Ability == abilities.ByID.Unaware && !abilitySuppressed(defender) {
		attackStage = 0
	}

	if attacker.Ability == abilities.ByID.Unaware && !abilitySuppressed(attacker) {
		defenseStage = 0
	}

	attack = modifiedStat(attack, attackStage)
	defense = modifiedStat(defense, defenseStage)

	var (
		attackerContext effectContext = effectContext{state: state, pokemon: attacker, target: attackerTarget, move: move, events: events, attackMultiplier: 1, defenseMultiplier: 1, basePowerMultiplier: 1, damageMultiplier: 1, attacking: true}
		defenderContext effectContext = effectContext{state: state, pokemon: defender, target: defenderTarget, source: attackerTarget, move: move, events: events, attackMultiplier: 1, defenseMultiplier: 1, basePowerMultiplier: 1, damageMultiplier: 1}
	)

	if attacker.Ability == abilities.ByID.Analytic && defender.ActedThisTurn && !abilitySuppressed(attacker) {
		attackerContext.basePowerMultiplier *= 1.3
	}

	dispatchEffects(effectDamageModifier, &attackerContext)
	dispatchEffects(effectDamageModifier, &defenderContext)
	if attacker.Ability == abilities.ByID.Rivalry && !abilitySuppressed(attacker) && attacker.Gender != engine.GenderUnknown && defender.Gender != engine.GenderUnknown {
		if attacker.Gender == defender.Gender {
			attackerContext.attackMultiplier *= 1.25
		} else {
			attackerContext.attackMultiplier *= 0.75
		}
	}

	attackerContext.basePowerMultiplier *= auraPowerMultiplier(state, move.Type)
	attack = int(float64(attack) * attackerContext.attackMultiplier)
	defense = int(float64(defense) * defenderContext.defenseMultiplier)
	if effectiveWeather(state) == moves.WeatherSnow && move.Category == moves.CategoryPhysical && speciesHasType(defender, types.Ice) {
		defense = defense * 3 / 2
	}

	if attacker.Status == moves.StatusBurn && move.Category == moves.CategoryPhysical && (attacker.Ability != abilities.ByID.Guts || abilitySuppressed(attacker)) {
		attack /= 2
	}

	var basePower int = move.BasePower
	if move.Effects.BasePowerMode != moves.BasePowerModeNone {
		if basePower, err = variableBasePower(move, attacker, defender); err != nil {
			return
		}
	}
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

	if move == moves.ByID.Knockoff && heldItemCanBeRemoved(defender, attacker) {
		basePower = basePower * 3 / 2
	}

	if effectiveWeather(state) == moves.WeatherSun || effectiveWeather(state) == moves.WeatherHarshSun {
		if move.Type == types.Fire {
			basePower = basePower * 3 / 2
		} else if move.Type == types.Water {
			basePower /= 2
		}
	}

	if effectiveWeather(state) == moves.WeatherRain || effectiveWeather(state) == moves.WeatherHeavyRain {
		if move.Type == types.Water {
			basePower = basePower * 3 / 2
		} else if move.Type == types.Fire {
			basePower /= 2
		}
	}

	if state.Field.Terrain.Kind == moves.TerrainElectric && isGrounded(attacker) && move.Type == types.Electric {
		basePower = basePower * 13 / 10
	}

	if state.Field.Terrain.Kind == moves.TerrainGrassy && isGrounded(attacker) && move.Type == types.Grass {
		basePower = basePower * 13 / 10
	}

	if state.Field.Terrain.Kind == moves.TerrainPsychic && isGrounded(attacker) && move.Type == types.Psychic {
		basePower = basePower * 13 / 10
	}

	if state.Field.Terrain.Kind == moves.TerrainGrassy && isGrounded(defender) && (move == moves.ByID.Earthquake || move == moves.ByID.Bulldoze || move == moves.ByID.Magnitude) {
		basePower /= 2
	}

	basePower = int(float64(basePower) * attackerContext.basePowerMultiplier)

	var (
		typelessStruggle bool = move == moves.ByID.Struggle
		base             int  = (((2*int(attacker.Level)/5 + 2) * basePower * attack / defense) / 50) + 2
		variation        int
	)

	if variation, err = resolver.randomIntn(16); err != nil {
		return
	}

	if base = base * (85 + variation) / 100; critical {
		base = base * 3 / 2
		if attacker.Ability == abilities.ByID.Sniper && !abilitySuppressed(attacker) {
			base = base * 3 / 2
		}
	}

	var sameType bool
	if !typelessStruggle {
		for _, element := range pokemonTypes(attacker) {
			if element == move.Type {
				sameType = true
				break
			}
		}
	}

	if sameType {
		var sameTypeBonus float64 = resolver.rules.SameTypeAttackBonus()
		if attacker.Ability == abilities.ByID.Adaptability && !abilitySuppressed(attacker) {
			sameTypeBonus = 2
		}

		base = int(math.Floor(float64(base) * sameTypeBonus))
	}

	var effectContext effectContext = defenderContext
	dispatchEffects(effectTypeImmunity, &effectContext)
	if typelessStruggle {
		effectiveness = 1
	} else if effectContext.immune || (move.Type == types.Ground && (defender.MagnetRiseTurns > 0 || defender.TelekinesisTurns > 0)) {
		effectiveness = 0
	} else {
		var defendingTypes []types.Type = pokemonTypes(defender)
		if defender.Volatile.Roosting && defender.Volatile.RoostedFlying {
			defendingTypes = withoutType(defendingTypes, types.Flying)
			if len(defendingTypes) == 0 {
				defendingTypes = append(defendingTypes, types.Normal)
			}
		}

		if defender.Volatile.Foresight && (move.Type == types.Normal || move.Type == types.Fighting) {
			defendingTypes = withoutType(defendingTypes, types.Ghost)
		}

		if attacker.Ability == abilities.ByID.Scrappy && !abilitySuppressed(attacker) && (move.Type == types.Normal || move.Type == types.Fighting) {
			defendingTypes = withoutType(defendingTypes, types.Ghost)
		}

		if defender.Volatile.MiracleEye && move.Type == types.Psychic {
			defendingTypes = withoutType(defendingTypes, types.Dark)
		}

		if defender.Grounded {
			defendingTypes = make([]types.Type, 0, len(pokemonTypes(defender)))
			for _, defendingType := range pokemonTypes(defender) {
				if defendingType != types.Flying {
					defendingTypes = append(defendingTypes, defendingType)
				}
			}
		}

		if len(defendingTypes) == 0 {
			effectiveness = 1
		} else if effectiveness, err = types.EffectivenessIgnoringImmunity(move.Type, move.IgnoresImmunityOf(move.Type), defendingTypes...); err != nil {
			return
		}

		if effectiveWeather(state) == moves.WeatherStrongWinds && speciesHasType(defender, types.Flying) && effectiveness > 1 {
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

	if state.Field.Terrain.Kind == moves.TerrainMisty && isGrounded(defender) && move.Type == types.Dragon {
		effectiveness *= 0.5
	}

	if move.Type == types.Fire && defender.Tarred {
		effectiveness *= 2
	}

	if (effectiveWeather(state) == moves.WeatherHarshSun && move.Type == types.Water) || (effectiveWeather(state) == moves.WeatherHeavyRain && move.Type == types.Fire) {
		effectiveness = 0
	}

	if defender.Ability == abilities.ByID.Wonderguard && !abilitySuppressed(defender) && effectiveness <= 1 {
		effectiveness = 0
	}

	if effectiveness == 0 {
		return
	}

	var preItemEffectiveness float64 = effectiveness
	attackerContext.effectiveness = effectiveness
	defenderContext.effectiveness = effectiveness
	dispatchEffects(effectDamageFinal, &attackerContext)
	dispatchEffects(effectDamageFinal, &defenderContext)
	effectiveness = attackerContext.effectiveness * defenderContext.effectiveness / preItemEffectiveness

	if move.Flags.Has(moves.FlagMinimize) && defender.Volatile.Minimized {
		effectiveness *= 2
	}

	if defender.Volatile.GlaiveRush {
		effectiveness *= 2
	}

	base = max(int(math.Floor(float64(base)*effectiveness)), 1)
	base = max(int(math.Floor(float64(base)*defenderContext.damageMultiplier)), 1)
	amount = base
	return
}
