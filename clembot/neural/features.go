package neural

import (
	"fmt"

	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

const BattleFeatureVersion uint16 = 1
const BattleFeatureCount int = 127
const BattleFeatureSchema string = "zpokemon.battle.v1"

// BattleEncoder maps visible state and an action into the name-independent v1 feature schema.
type BattleEncoder struct{}

// Encode extracts types, stat profiles, move properties, PP, and current battle context.
func (BattleEncoder) Encode(decision clembot.Decision, action engine.Action) (features []float64, err error) {
	var actor pokemonViewData
	if actor, err = actionPokemon(decision, action); err != nil {
		return
	}

	var targets []engine.PokemonView
	if targets, err = actionTargets(decision, action); err != nil {
		return
	}

	features = make([]float64, 0, BattleFeatureCount)
	features = appendActionKind(features, action.Kind)
	features = append(features, boolValue(action.MegaEvolve), boolValue(action.UseZMove))
	features = append(features, actor.HealthRatio, averageHealth(targets))
	features = appendStats(features, actor.Stats)
	features = appendStats(features, averageBaseStats(targets))
	features = appendStages(features, actor.Stages)
	features = appendTypeSet(features, actor.Types)
	features = appendTargetTypeSet(features, targets)
	features = appendWeather(features, decision.View.Field.Weather)
	features = appendTerrain(features, decision.View.Field.Terrain)
	features = appendMoveType(features, action.Move)
	features = appendMoveCategory(features, action.Move)
	features = appendMoveValues(features, decision.Request, actor.Types, actor.Moves, targets, action)
	features = appendMovesetTypes(features, actor.Moves)
	features = appendMovesetCategories(features, actor.Moves)
	if len(features) != BattleFeatureCount {
		err = fmt.Errorf("battle feature schema produced %d values, expected %d", len(features), BattleFeatureCount)
		features = nil
	}

	return
}

// PokemonViewData contains only the acting combatant features needed for a candidate.
type pokemonViewData struct {
	Types       []types.Type
	Moves       []*moves.Move
	Stats       engine.StatSpread
	Stages      moves.StatStages
	HealthRatio float64
}

// actionPokemon selects the active or incoming own combatant for this candidate.
func actionPokemon(decision clembot.Decision, action engine.Action) (pokemon pokemonViewData, err error) {
	if action.Kind == engine.ActionUseMove {
		var active engine.Pokemon = decision.Request.Active
		pokemon.Types = append([]types.Type(nil), active.Types...)
		if len(pokemon.Types) == 0 && active.Species != nil {
			pokemon.Types = append(pokemon.Types, active.Species.Types...)
		}

		pokemon.Moves = append([]*moves.Move(nil), active.Moves...)
		pokemon.Stats = active.Stats
		pokemon.Stages = active.Stages
		pokemon.HealthRatio = healthRatio(active.HP, active.MaxHP)
		return
	}

	if action.Kind != engine.ActionSwitch || action.SwitchTo < 0 || action.SwitchTo >= len(decision.View.Player.Team) {
		err = fmt.Errorf("candidate action has no supported acting combatant")
		return
	}

	var incoming engine.PokemonView = decision.View.Player.Team[action.SwitchTo]
	if incoming.Species == nil {
		err = fmt.Errorf("switch candidate %d has no species", action.SwitchTo)
		return
	}

	pokemon.Types = append([]types.Type(nil), incoming.Species.Types...)
	pokemon.Moves = append([]*moves.Move(nil), incoming.Moves...)
	pokemon.Stats = engine.StatSpread{
		HP: incoming.Species.BaseStats.HP, Attack: incoming.Species.BaseStats.Attack,
		Defense: incoming.Species.BaseStats.Defense, SpecialAttack: incoming.Species.BaseStats.SpecialAttack,
		SpecialDefense: incoming.Species.BaseStats.SpecialDefense, Speed: incoming.Species.BaseStats.Speed,
	}

	pokemon.HealthRatio = healthReadingRatio(incoming.Health)
	return
}

// actionTargets returns explicitly selected targets or all active opposing combatants.
func actionTargets(decision clembot.Decision, action engine.Action) (targets []engine.PokemonView, err error) {
	var view engine.PlayerView = decision.View
	if action.Target == nil {
		if action.Move != nil && action.Move.Target == moves.TargetSelf {
			if decision.Request.Actor.TeamIndex >= 0 && decision.Request.Actor.TeamIndex < len(view.Player.Team) {
				targets = append(targets, view.Player.Team[decision.Request.Actor.TeamIndex])
			}
			return
		}

		for _, participant := range view.Opponents {
			for _, pokemon := range participant.Team {
				if pokemon.Active && pokemon.Health.Value > 0 {
					targets = append(targets, pokemon)
				}
			}
		}

		return
	}

	var participants []engine.ParticipantView = append([]engine.ParticipantView{view.Player}, view.Allies...)
	participants = append(participants, view.Opponents...)
	for _, participant := range participants {
		if participant.ID != action.Target.PlayerID || action.Target.TeamIndex < 0 || action.Target.TeamIndex >= len(participant.Team) {
			continue
		}

		targets = append(targets, participant.Team[action.Target.TeamIndex])
		return
	}

	err = fmt.Errorf("candidate target is not visible in the supplied player view")
	return
}
