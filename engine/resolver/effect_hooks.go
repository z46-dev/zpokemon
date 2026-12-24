package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

type effectPhase uint8

const (
	effectSwitchIn effectPhase = iota
	effectTypeImmunity
	effectResidual
	effectPPCost
	effectPPRecovery
	effectStatusImmunity
	effectVolatileImmunity
	effectStatusApplied
	effectVolatileApplied
	effectWeatherSet
	effectTerrainSet
	effectDamageModifier
	effectDamageFinal
)

type effectContext struct {
	state               *engine.StateSnapshot
	pokemon             *engine.Pokemon
	target              engine.PokemonTarget
	source              engine.PokemonTarget
	events              *[]engine.Event
	move                *moves.Move
	status              moves.Status
	volatile            moves.VolatileStatus
	immune              bool
	ppCost              int
	restored            int
	itemUsed            *items.Item
	attackMultiplier    float64
	defenseMultiplier   float64
	basePowerMultiplier float64
	damageMultiplier    float64
	attacking           bool
	effectiveness       float64
}

type effectHandler func(*effectContext)

type registeredEffect struct {
	phase   effectPhase
	ability *abilities.Ability
	item    *items.Item
	handler effectHandler
}

// dispatchEffects runs registered effects for a phase while respecting suppression state.
func dispatchEffects(phase effectPhase, context *effectContext) {
	for _, effect := range effectRegistry {
		if effect.phase != phase {
			continue
		}

		if effect.ability != nil && context.pokemon.Ability == effect.ability && !abilitySuppressed(context.pokemon) {
			effect.handler(context)
		}

		if effect.item != nil && context.pokemon.Item == effect.item && !itemSuppressed(context.pokemon) {
			effect.handler(context)
		}
	}

	if phase == effectDamageFinal && context.pokemon.Ability != nil && !abilitySuppressed(context.pokemon) {
		applyFinalDamageAbility(context)
	}

	if phase == effectDamageFinal && !context.attacking && sideHasAllyAbility(context.state, context.target, abilities.ByID.Friendguard) {
		context.damageMultiplier *= 0.75
	}

	if phase == effectDamageModifier && (effectiveWeather(context.state) == moves.WeatherSun || effectiveWeather(context.state) == moves.WeatherHarshSun) && sideHasAbility(context.state, context.target.SideID, abilities.ByID.Flowergift) {
		if context.attacking && context.move != nil && context.move.Category == moves.CategoryPhysical {
			context.attackMultiplier *= 1.5
		} else if !context.attacking && context.move != nil && context.move.Category == moves.CategorySpecial {
			context.defenseMultiplier *= 1.5
		}
	}

	if phase == effectDamageModifier && context.attacking && context.move != nil {
		var allyBoosted bool
		for _, player := range context.state.Players {
			if player.SideID != context.target.SideID {
				continue
			}

			for _, teamIndex := range player.ActiveIndices {
				if player.ID == context.target.PlayerID && teamIndex == context.target.TeamIndex {
					continue
				}

				var ally *engine.Pokemon = &player.Team[teamIndex]
				if abilitySuppressed(ally) {
					continue
				}

				switch ally.Ability {
				case abilities.ByID.Steelyspirit:
					if context.move.Type == types.Steel {
						context.basePowerMultiplier *= 1.5
						allyBoosted = true
					}
				case abilities.ByID.Battery:
					if context.move.Category == moves.CategorySpecial {
						context.basePowerMultiplier *= 1.3
						allyBoosted = true
					}
				case abilities.ByID.Powerspot:
					context.basePowerMultiplier *= 1.3
					allyBoosted = true
				}

				if allyBoosted {
					break
				}
			}

			if allyBoosted {
				break
			}
		}
	}

	if context.pokemon.Item != nil && !itemSuppressed(context.pokemon) {
		switch phase {
		case effectDamageModifier:
			applyDamageItem(context)
		case effectDamageFinal:
			applyFinalDamageItem(context)
		case effectTypeImmunity:
			applyTypeItemImmunity(context)
		case effectResidual:
			applyResidualItem(context)
		}
	}
}

// abilitySuppressed reports whether a volatile effect disables the PokÃ©mon's ability.
func abilitySuppressed(pokemon *engine.Pokemon) (suppressed bool) {
	suppressed = pokemon == nil || pokemon.Volatile.GastroAcid
	return
}

// itemSuppressed reports whether Embargo prevents the held item's effect.
func itemSuppressed(pokemon *engine.Pokemon) (suppressed bool) {
	suppressed = pokemon == nil || pokemon.Volatile.EmbargoTurns > 0 || (pokemon.Ability == abilities.ByID.Klutz && !abilitySuppressed(pokemon))
	return
}

// applyIntimidate lowers the Attack of each opposing active PokÃ©mon on entry.
func applyIntimidate(context *effectContext) {
	for playerIndex := range context.state.Players {
		var player *engine.Player = &context.state.Players[playerIndex]
		if player.SideID == context.target.SideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var (
				target  engine.PokemonTarget = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
				applied moves.StatStages     = applyStatStages(&player.Team[teamIndex], moves.StatStages{Attack: -1})
			)

			if applied.Attack != 0 {
				*context.events = append(*context.events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: context.target, Target: &target, Stages: applied})
			}

			applyStatDropReaction(&player.Team[teamIndex], context.pokemon, target, context.target, nil, applied, context.events)
		}
	}
}

// applyDownload boosts the offense that targets' combined defenses leave weaker.
func applyDownload(context *effectContext) {
	var defense, specialDefense int64
	for playerIndex := range context.state.Players {
		var player *engine.Player = &context.state.Players[playerIndex]
		if player.SideID == context.target.SideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var target *engine.Pokemon = &player.Team[teamIndex]
			if target.HP <= 0 {
				continue
			}

			defense += int64(modifiedStat(target.Stats.Defense, target.Stages.Defense))
			specialDefense += int64(modifiedStat(target.Stats.SpecialDefense, target.Stages.SpecialDefense))
		}
	}

	var boost moves.StatStages
	if defense < specialDefense {
		boost.Attack = 1
	} else {
		boost.SpecialAttack = 1
	}

	applyEntryBoost(context, boost)
}

// applyIntrepidSword raises Attack when the Pokémon enters battle.
func applyIntrepidSword(context *effectContext) {
	applyEntryBoost(context, moves.StatStages{Attack: 1})
}

// applyDauntlessShield raises Defense when the Pokémon enters battle.
func applyDauntlessShield(context *effectContext) {
	applyEntryBoost(context, moves.StatStages{Defense: 1})
}

// applyEntryBoost applies an entry stat change and records the resolved stage delta.
func applyEntryBoost(context *effectContext, boost moves.StatStages) {
	if applied := applyStatStages(context.pokemon, boost); applied != (moves.StatStages{}) {
		*context.events = append(*context.events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: context.target, Target: &context.target, Stages: applied})
	}
}

// applyLevitate grants immunity to Ground-type damaging moves.
func applyLevitate(context *effectContext) {
	if context.move.Type == types.Ground {
		context.immune = true
	}
}

// applyLeftovers restores one sixteenth of maximum HP at the end of the turn.
func applyLeftovers(context *effectContext) {
	if healPokemon(context.pokemon, moves.EffectRatio{Numerator: 1, Denominator: 16}) > 0 {
		*context.events = append(*context.events, engine.Event{Kind: engine.EventHealed, Actor: context.target, Target: &context.target})
	}
}

// applyPressure adds one PP cost when an opponent targets its holder.
func applyPressure(context *effectContext) {
	if context.target.SideID != context.source.SideID {
		context.ppCost++
	}
}

// applyLeppaBerry restores up to ten PP after one of the holder's moves is depleted.
func applyLeppaBerry(context *effectContext) {
	context.restored = context.pokemon.RestorePP(context.move, 10)
	if context.restored > 0 {
		context.itemUsed = eatHeldBerry(context.pokemon)
	}
}

// applyMysteryBerry restores up to five PP for its historical generation-two effect.
func applyMysteryBerry(context *effectContext) {
	context.restored = context.pokemon.RestorePP(context.move, 5)
	if context.restored > 0 {
		context.itemUsed = eatHeldBerry(context.pokemon)
	}
}
