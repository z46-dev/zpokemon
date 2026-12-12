package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// selectTargets resolves self, explicit, single-foe, and all-adjacent-foe target modes.
func (resolver *Resolver) selectTargets(state engine.StateSnapshot, action engine.PlayerAction, move *moves.Move) (targets []engine.PokemonTarget, err error) {
	if move.Target == moves.TargetSelf {
		targets = append(targets, action.Actor)
		return
	}

	if move.Target == moves.TargetAllAdjacentFoes {
		for _, player := range state.Players {
			if player.SideID == action.Actor.SideID || sideIsForfeited(state.Sides, player.SideID) {
				continue
			}

			for _, teamIndex := range player.ActiveIndices {
				if player.Team[teamIndex].HP > 0 {
					targets = append(targets, engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex})
				}
			}
		}

		if len(targets) == 0 {
			err = fmt.Errorf("move has no active opposing targets")
		}

		return
	}

	if action.Action.Target != nil {
		var target engine.PokemonTarget = *action.Action.Target
		if target.SideID == action.Actor.SideID {
			err = fmt.Errorf("moves cannot target an ally with this target mode")
			return
		}

		if _, err = activePokemon(&state, target); err != nil {
			return
		}

		targets = append(targets, target)
		return
	}

	for _, player := range state.Players {
		if player.SideID == action.Actor.SideID || sideIsForfeited(state.Sides, player.SideID) {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			if player.Team[teamIndex].HP > 0 {
				targets = append(targets, engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex})
			}
		}
	}

	if move.Target != moves.TargetNormal {
		err = fmt.Errorf("resolver does not support target mode %q", move.Target)
		return
	}

	if len(targets) == 0 {
		return
	}

	if len(targets) != 1 {
		err = fmt.Errorf("move needs an explicit target when %d opposing Pokémon are active", len(targets))
	}

	return
}

// sideIsForfeited reports whether a side has left the battle.
func sideIsForfeited(sides []engine.Side, sideID string) (forfeited bool) {
	for _, side := range sides {
		if side.ID == sideID {
			forfeited = side.Forfeited
			return
		}
	}

	return
}
