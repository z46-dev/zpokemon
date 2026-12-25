package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/engine"
)

// applyHealer cures active allies with an independent 30 percent chance per ally.
func (resolver *Resolver) applyHealer(state *engine.StateSnapshot, events *[]engine.Event) (err error) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		for _, teamIndex := range player.ActiveIndices {
			var (
				healer *engine.Pokemon      = &player.Team[teamIndex]
				source engine.PokemonTarget = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
			)

			if healer.HP <= 0 || healer.Ability != abilities.ByID.Healer || abilitySuppressed(healer) {
				continue
			}

			for allyPlayerIndex := range state.Players {
				var allyPlayer *engine.Player = &state.Players[allyPlayerIndex]
				if allyPlayer.SideID != player.SideID {
					continue
				}

				for _, allyIndex := range allyPlayer.ActiveIndices {
					if allyPlayer.ID == player.ID && allyIndex == teamIndex {
						continue
					}

					var ally *engine.Pokemon = &allyPlayer.Team[allyIndex]
					if ally.HP <= 0 || ally.Status == "" {
						continue
					}

					var roll int
					if roll, err = resolver.randomIntn(100); err != nil {
						return
					}
					if roll >= 30 {
						continue
					}

					ally.Status = ""
					ally.SleepTurns = 0
					ally.ToxicTurns = 0

					var target engine.PokemonTarget = engine.PokemonTarget{SideID: allyPlayer.SideID, PlayerID: allyPlayer.ID, TeamIndex: allyIndex}
					*events = append(*events, engine.Event{Kind: engine.EventStatusChanged, Actor: source, Target: &target})
				}
			}
		}
	}

	return
}
