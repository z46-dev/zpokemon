package heuristic

import (
	"fmt"
	"math"

	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// scoreDamagingMove estimates damage, accuracy, priority, STAB, and knockout value.
func scoreDamagingMove(decision clembot.Decision, action engine.Action) (score float64, reason string) {
	move := action.Move
	actorTypes := activeTypes(decision.Request.Active)
	power := float64(move.BasePower)
	if action.UseZMove {
		if move.Effects.ZMoveBasePower > 0 {
			power = float64(move.Effects.ZMoveBasePower)
		} else if power > 0 {
			power = float64(zMovePower(int(power)))
		}
	}
	if power <= 0 && move.BasePowerCallback {
		power = 80
	}

	accuracy := 1.0
	if !move.AlwaysHits && move.Accuracy > 0 {
		accuracy = float64(move.Accuracy) / 100
	}

	stab := 1.0
	if containsType(actorTypes, move.Type) {
		stab = 1.5
	}

	targets := targetPokemon(decision, action)
	if len(targets) == 0 {
		score = -2
		reason = "no visible active target"
		return
	}

	var (
		totalDamage float64
		bestKO      float64
		averageType float64
		count       int
	)
	for _, target := range targets {
		if target.Species == nil {
			continue
		}

		var effectiveness float64
		if effectiveness, _ = types.EffectivenessIgnoringImmunity(move.Type, move.IgnoresImmunityOf(move.Type), target.Species.Types...); effectiveness <= 0 {
			continue
		}

		var attackStat, defenseStat, hpStat float64
		if move.Category == moves.CategoryPhysical {
			attackStat = float64(decision.Request.Active.Stats.Attack)
			defenseStat = float64(target.Species.BaseStats.Defense)
		} else {
			attackStat = float64(decision.Request.Active.Stats.SpecialAttack)
			defenseStat = float64(target.Species.BaseStats.SpecialDefense)
		}
		hpStat = float64(target.Species.BaseStats.HP)
		if attackStat <= 0 {
			attackStat = 100
		}
		if defenseStat <= 0 {
			defenseStat = 100
		}
		if hpStat <= 0 {
			hpStat = 100
		}

		var damageFraction float64 = 0.22 * power / 100 * attackStat / defenseStat * 100 / hpStat * stab * effectiveness * accuracy
		damageFraction = math.Min(1.5, damageFraction)
		totalDamage += damageFraction
		averageType += effectiveness
		count++
		if target.Health.Maximum > 0 && damageFraction >= target.Health.Value/target.Health.Maximum {
			bestKO = math.Max(bestKO, 1.1+0.2*damageFraction)
		}
	}

	if count == 0 {
		score = -1
		reason = "move has no damaging matchup"
		return
	}

	var priority float64 = float64(move.Priority) * 0.16
	score = totalDamage + priority + bestKO
	if action.MegaEvolve {
		score += 0.05
	}
	if action.UseZMove {
		score -= 0.12
	}
	reason = fmt.Sprintf("expected damage %.2f, effectiveness %.2fx, priority %+d", totalDamage, averageType/float64(count), move.Priority)
	return
}

// scoreStatusMove values recovery and stat boosts from the active combatant's state.
func scoreStatusMove(decision clembot.Decision, action engine.Action) (score float64, reason string) {
	move := action.Move
	score = 0.15
	if move.Effects.Heal.Denominator > 0 {
		var missing float64 = 1 - healthRatio(decision.Request.Active.HP, decision.Request.Active.MaxHP)
		score += missing * float64(move.Effects.Heal.Numerator) / float64(move.Effects.Heal.Denominator) * 2
	}
	score += stageValue(move.Effects.Boosts)
	score += stageValue(move.Effects.SelfBoosts)
	if move.Effects.Status != "" || move.Effects.VolatileStatus != "" {
		score += 0.35
	}
	if move.Effects.Weather != moves.WeatherNone || move.Effects.Terrain != moves.TerrainNone {
		score -= 0.1
	}
	if action.UseZMove {
		score += stageValue(move.Effects.ZMoveBoosts)
	}
	reason = "status, recovery, or setup value"
	return
}

// scoreSwitch values a healthier replacement with useful typing and discourages gratuitous switching.
func scoreSwitch(decision clembot.Decision, action engine.Action) (score float64, reason string, err error) {
	if action.SwitchTo < 0 || action.SwitchTo >= len(decision.View.Player.Team) {
		err = fmt.Errorf("switch candidate %d is outside the visible team", action.SwitchTo)
		return
	}

	var incoming engine.PokemonView = decision.View.Player.Team[action.SwitchTo]
	if incoming.Species == nil {
		err = fmt.Errorf("switch candidate %d has no species", action.SwitchTo)
		return
	}

	score = 0.2 + healthReadingRatio(incoming.Health.Value, incoming.Health.Maximum)*0.3
	var knownMoves int
	for _, opponent := range decision.View.Opponents {
		for _, pokemon := range opponent.Team {
			if !pokemon.Active || pokemon.Species == nil {
				continue
			}
			for _, move := range pokemon.Moves {
				if move == nil {
					continue
				}
				if effectiveness, effectivenessErr := types.Effectiveness(move.Type, incoming.Species.Types...); effectivenessErr == nil {
					score += (1 - effectiveness) * 0.12
					knownMoves++
				}
			}
		}
	}
	if knownMoves > 0 {
		score /= float64(1 + knownMoves/8)
	}

	if decision.Request.Active.MaxHP > 0 && decision.Request.Active.HP > 0 {
		score -= 0.8
		score += (1 - healthRatio(decision.Request.Active.HP, decision.Request.Active.MaxHP)) * 1.2
	}
	reason = "replacement health and known-move matchup"
	return
}

// zMovePower estimates the standard damaging Z-Power tier for moves without explicit metadata.
func zMovePower(basePower int) (power int) {
	switch {
	case basePower <= 55:
		power = 100
	case basePower <= 65:
		power = 120
	case basePower <= 75:
		power = 140
	case basePower <= 85:
		power = 160
	case basePower <= 95:
		power = 175
	case basePower <= 100:
		power = 180
	case basePower <= 110:
		power = 185
	case basePower <= 125:
		power = 190
	case basePower <= 130:
		power = 195
	default:
		power = 200
	}
	return
}
