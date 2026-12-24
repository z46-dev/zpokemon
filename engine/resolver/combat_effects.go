package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// applyDamageAbility sets reusable damage modifiers for the active ability.
func applyDamageAbility(context *effectContext) {
	context.attackMultiplier = 1
	context.defenseMultiplier = 1
	context.basePowerMultiplier = 1

	switch context.pokemon.Ability {
	case abilities.ByID.Aerilate, abilities.ByID.Pixilate, abilities.ByID.Refrigerate, abilities.ByID.Galvanize, abilities.ByID.Normalize:
		if context.move.AbilityTypeBoost {
			context.basePowerMultiplier = 1.2
		}
	case abilities.ByID.Hugepower, abilities.ByID.Purepower:
		context.attackMultiplier = 2
	case abilities.ByID.Gorillatactics:
		if context.move.Category == moves.CategoryPhysical {
			context.attackMultiplier = 1.5
		}
	case abilities.ByID.Slowstart:
		if context.attacking && context.move.Category == moves.CategoryPhysical && context.pokemon.SlowStartTurns > 0 {
			context.attackMultiplier = 0.5
		}
	case abilities.ByID.Guts:
		if context.pokemon.Status != "" {
			context.attackMultiplier = 3.0 / 2.0
		}
	case abilities.ByID.Flareboost:
		if context.pokemon.Status == moves.StatusBurn && context.move.Category == moves.CategorySpecial {
			context.attackMultiplier = 3.0 / 2.0
		}
	case abilities.ByID.Toxicboost:
		if (context.pokemon.Status == moves.StatusPoison || context.pokemon.Status == moves.StatusToxic) && context.move.Category == moves.CategoryPhysical {
			context.attackMultiplier = 3.0 / 2.0
		}
	case abilities.ByID.Hustle:
		if context.move.Category == moves.CategoryPhysical {
			context.attackMultiplier = 3.0 / 2.0
		}
	case abilities.ByID.Defeatist:
		if context.pokemon.HP*2 <= context.pokemon.MaxHP {
			context.attackMultiplier = 0.5
		}
	case abilities.ByID.Blaze, abilities.ByID.Overgrow, abilities.ByID.Torrent, abilities.ByID.Swarm:
		if context.pokemon.HP*3 <= context.pokemon.MaxHP && abilityBoostsMoveType(context.pokemon.Ability, context.move.Type) {
			context.basePowerMultiplier = 1.5
		}
	case abilities.ByID.Ironfist:
		if context.move.Flags.Has(moves.FlagPunch) {
			context.basePowerMultiplier = 1.2
		}
	case abilities.ByID.Strongjaw:
		if context.move.Flags.Has(moves.FlagBite) {
			context.basePowerMultiplier = 1.5
		}
	case abilities.ByID.Megalauncher:
		if context.move.Flags.Has(moves.FlagPulse) {
			context.basePowerMultiplier = 1.5
		}
	case abilities.ByID.Technician:
		if context.move.BasePower > 0 && context.move.BasePower <= 60 {
			context.basePowerMultiplier = 1.5
		}
	case abilities.ByID.Sheerforce:
		if len(context.move.Effects.Secondaries) > 0 {
			context.basePowerMultiplier = 1.3
		}
	case abilities.ByID.Reckless:
		if context.move.Effects.Recoil.Numerator > 0 || context.move.Effects.StruggleRecoil {
			context.basePowerMultiplier = 1.2
		}
	case abilities.ByID.Toughclaws:
		if contextMoveMakesContact(context) {
			context.basePowerMultiplier = 1.3
		}
	case abilities.ByID.Punkrock:
		if context.move.Flags.Has(moves.FlagSound) {
			context.basePowerMultiplier = 1.3
		}
	case abilities.ByID.Transistor:
		if context.move.Type == types.Electric {
			context.basePowerMultiplier = 1.3
		}
	case abilities.ByID.Dragonsmaw:
		if context.move.Type == types.Dragon {
			context.basePowerMultiplier = 1.5
		}
	case abilities.ByID.Waterbubble:
		if context.move.Type == types.Water && context.attacking {
			context.basePowerMultiplier = 2
		} else if context.move.Type == types.Fire && !context.attacking {
			context.defenseMultiplier = 2
		}
	case abilities.ByID.Dryskin:
		if context.move.Type == types.Fire && !context.attacking {
			context.defenseMultiplier = 0.8
		}
	case abilities.ByID.Steelworker, abilities.ByID.Steelyspirit:
		if context.move.Type == types.Steel {
			context.basePowerMultiplier = 1.5
		}
	case abilities.ByID.Thickfat:
		if context.move.Type == types.Fire || context.move.Type == types.Ice {
			context.defenseMultiplier = 2
		}
	case abilities.ByID.Heatproof:
		if context.move.Type == types.Fire {
			context.defenseMultiplier = 2
		}
	case abilities.ByID.Furcoat:
		if context.move.Category == moves.CategoryPhysical {
			context.defenseMultiplier = 2
		}
	case abilities.ByID.Icescales:
		if context.move.Category == moves.CategorySpecial {
			context.defenseMultiplier = 2
		}
	case abilities.ByID.Fluffy:
		if context.move.Type == types.Fire {
			context.defenseMultiplier *= 2
		}

		if contextMoveMakesContact(context) {
			context.defenseMultiplier *= 2
		}
	case abilities.ByID.Solarpower:
		if effectiveWeather(context.state) == moves.WeatherSun || effectiveWeather(context.state) == moves.WeatherHarshSun {
			if context.move.Category == moves.CategorySpecial {
				context.basePowerMultiplier = 1.5
			}
		}
	case abilities.ByID.Flashfire:
		if context.pokemon.FlashFireBoosted && context.move.Type == types.Fire {
			context.basePowerMultiplier = 1.5
		}
	case abilities.ByID.Marvelscale:
		if !context.attacking && context.pokemon.Status != "" {
			context.defenseMultiplier = 1.5
		}
	case abilities.ByID.Sandforce:
		if effectiveWeather(context.state) == moves.WeatherSandstorm && (context.move.Type == types.Ground || context.move.Type == types.Rock || context.move.Type == types.Steel) {
			context.basePowerMultiplier = 1.3
		}
	case abilities.ByID.Grasspelt:
		if !context.attacking && context.state.Field.Terrain.Kind == moves.TerrainGrassy {
			context.defenseMultiplier = 1.5
		}
	case abilities.ByID.Rockypayload:
		if context.move.Type == types.Rock {
			context.basePowerMultiplier = 1.5
		}
	case abilities.ByID.Sharpness:
		if context.move.Flags.Has(moves.FlagSlicing) {
			context.basePowerMultiplier = 1.5
		}
	case abilities.ByID.Plus:
		if context.attacking && sideHasAbility(context.state, context.target.SideID, abilities.ByID.Minus) {
			context.attackMultiplier = 1.5
		}
	case abilities.ByID.Minus:
		if context.attacking && sideHasAbility(context.state, context.target.SideID, abilities.ByID.Plus) {
			context.attackMultiplier = 1.5
		}
	case abilities.ByID.Supremeoverlord:
		if context.attacking {
			context.basePowerMultiplier = supremeOverlordMultiplier(context.state, context.target)
		}
	}
}

// supremeOverlordMultiplier scales damage by the number of fainted teammates.
func supremeOverlordMultiplier(state *engine.StateSnapshot, target engine.PokemonTarget) (multiplier float64) {
	multiplier = 1
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		if player.ID != target.PlayerID {
			continue
		}

		var fainted int
		for teamIndex, pokemon := range player.Team {
			if teamIndex != target.TeamIndex && pokemon.HP <= 0 {
				fainted++
			}
		}

		multiplier += float64(min(fainted, 5)) / 10
		return
	}

	return
}

// applyFinalDamageAbility applies type-dependent defensive abilities after effectiveness is known.
func applyFinalDamageAbility(context *effectContext) {
	if context.attacking {
		switch context.pokemon.Ability {
		case abilities.ByID.Tintedlens:
			if context.effectiveness > 0 && context.effectiveness < 1 {
				context.effectiveness *= 2
			}
		case abilities.ByID.Neuroforce:
			if context.effectiveness > 1 {
				context.effectiveness *= 1.25
			}
		}

		return
	}

	switch context.pokemon.Ability {
	case abilities.ByID.Filter, abilities.ByID.Prismarmor, abilities.ByID.Solidrock:
		if context.effectiveness > 1 {
			context.effectiveness *= 0.75
		}
	case abilities.ByID.Multiscale, abilities.ByID.Shadowshield:
		if context.pokemon.HP == context.pokemon.MaxHP {
			context.effectiveness *= 0.5
		}
	}
}

// abilityBoostsMoveType reports whether a starter ability matches the move type.
func abilityBoostsMoveType(ability *abilities.Ability, moveType types.Type) (boosts bool) {
	switch ability {
	case abilities.ByID.Blaze:
		boosts = moveType == types.Fire
	case abilities.ByID.Overgrow:
		boosts = moveType == types.Grass
	case abilities.ByID.Torrent:
		boosts = moveType == types.Water
	case abilities.ByID.Swarm:
		boosts = moveType == types.Bug
	}

	return
}

// applyTypeAbsorption prevents a matching attack from damaging the holder.
func applyTypeAbsorption(context *effectContext) {
	switch context.pokemon.Ability {
	case abilities.ByID.Waterabsorb, abilities.ByID.Stormdrain, abilities.ByID.Dryskin:
		context.immune = context.move.Type == types.Water
	case abilities.ByID.Voltabsorb, abilities.ByID.Lightningrod, abilities.ByID.Motordrive:
		context.immune = context.move.Type == types.Electric
	case abilities.ByID.Flashfire:
		context.immune = context.move.Type == types.Fire
	case abilities.ByID.Sapsipper:
		context.immune = context.move.Type == types.Grass
	case abilities.ByID.Eartheater:
		context.immune = context.move.Type == types.Ground
	case abilities.ByID.Wellbakedbody:
		context.immune = context.move.Type == types.Fire
	case abilities.ByID.Windrider:
		context.immune = context.move.Flags.Has(moves.FlagWind)
	case abilities.ByID.Soundproof:
		context.immune = context.move.Flags.Has(moves.FlagSound)
	case abilities.ByID.Bulletproof:
		context.immune = context.move.Flags.Has(moves.FlagBullet)
	}

	if !context.immune {
		return
	}

	var stages moves.StatStages
	switch context.pokemon.Ability {
	case abilities.ByID.Waterabsorb, abilities.ByID.Voltabsorb, abilities.ByID.Eartheater, abilities.ByID.Dryskin:
		if healPokemon(context.pokemon, moves.EffectRatio{Numerator: 1, Denominator: 4}) > 0 {
			*context.events = append(*context.events, engine.Event{Kind: engine.EventHealed, Actor: context.target, Target: &context.target})
		}
	case abilities.ByID.Stormdrain, abilities.ByID.Lightningrod:
		stages.SpecialAttack = 1
	case abilities.ByID.Motordrive:
		stages.Speed = 1
	case abilities.ByID.Sapsipper:
		stages.Attack = 1
	case abilities.ByID.Wellbakedbody:
		stages.Defense = 2
	case abilities.ByID.Windrider:
		stages.Attack = 1
	case abilities.ByID.Flashfire:
		context.pokemon.FlashFireBoosted = true
	}

	if applied := applyStatStages(context.pokemon, stages); applied != (moves.StatStages{}) {
		*context.events = append(*context.events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: context.target, Target: &context.target, Stages: applied})
	}
}
