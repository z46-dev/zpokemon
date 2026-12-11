package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/engine"
)

// selectTarget resolves explicit targets and requires an explicit choice when multiple foes are active.
func (resolver *Resolver) selectTarget(state engine.StateSnapshot, action engine.PlayerAction) (target engine.PokemonTarget, err error) {
	if action.Action.Target != nil {
		target = *action.Action.Target
		if target.SideID == action.Actor.SideID {
			err = fmt.Errorf("damaging moves must target an opposing side")
			return
		}

		var defender *engine.Pokemon
		if defender, err = activePokemon(&state, target); err != nil {
			return
		}

		if defender.HP <= 0 {
			err = fmt.Errorf("target Pokémon has fainted")
			return
		}

		return
	}

	var targetCount int
	for _, player := range state.Players {
		if player.SideID == action.Actor.SideID || sideIsForfeited(state.Sides, player.SideID) {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			if player.Team[teamIndex].HP <= 0 {
				continue
			}

			target = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
			targetCount++
		}
	}

	if targetCount != 1 {
		err = fmt.Errorf("move needs an explicit target when %d opposing Pokémon are active", targetCount)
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
