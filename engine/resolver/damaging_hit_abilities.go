package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// applyDamagingHitAbilities resolves abilities triggered when their holder is hit.
func (resolver *Resolver) applyDamagingHitAbilities(state *engine.StateSnapshot, defender *engine.Pokemon, action engine.PlayerAction, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	if abilitySuppressed(defender) {
		return
	}

	switch defender.Ability {
	case abilities.ByID.Cottondown:
		for playerIndex := range state.Players {
			var player *engine.Player = &state.Players[playerIndex]
			for _, teamIndex := range player.ActiveIndices {
				var otherTarget engine.PokemonTarget = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
				if otherTarget == target || player.Team[teamIndex].HP <= 0 {
					continue
				}

				var (
					applied moves.StatStages
					blocked bool
				)

				if applied, blocked = applyTargetStatStages(state, otherTarget, &player.Team[teamIndex], defender, moves.StatStages{Speed: -1}); blocked {
					*events = append(*events, eventFor(engine.EventMoveBlocked, engine.PlayerAction{PlayerID: target.PlayerID, Actor: target, Action: action.Action}, &otherTarget, 0))
				}

				if applied.Speed != 0 {
					*events = append(*events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: target, Move: action.Action.Move, Target: &otherTarget, Stages: applied})
					applyStatDropReaction(&player.Team[teamIndex], defender, otherTarget, target, action.Action.Move, applied, events)
				}
			}
		}
	case abilities.ByID.Sandspit:
		setWeather(state, moves.WeatherSandstorm, weatherDuration(defender, moves.WeatherSandstorm), fieldPriorityStandard, target, defender.Ability, events)
	}

	return
}
