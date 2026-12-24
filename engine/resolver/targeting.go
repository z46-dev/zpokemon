package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// selectTargets resolves self, explicit, single-foe, and all-adjacent-foe target modes.
func (resolver *Resolver) selectTargets(state engine.StateSnapshot, action engine.PlayerAction, move *moves.Move) (targets []engine.PokemonTarget, err error) {
	if move.Effects.Weather != moves.WeatherNone || move.Effects.Terrain != moves.TerrainNone {
		targets = append(targets, action.Actor)
		return
	}

	if move.Target == moves.TargetSelf {
		targets = append(targets, action.Actor)
		return
	}

	if move.Target == moves.TargetAdjacentAlly {
		if action.Action.Target == nil || action.Action.Target.SideID != action.Actor.SideID {
			err = fmt.Errorf("move needs an explicit ally target")
			return
		}

		if _, err = activePokemon(&state, *action.Action.Target); err == nil {
			targets = append(targets, *action.Action.Target)
		}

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

	if move.Target == moves.TargetAllAdjacent {
		for _, player := range state.Players {
			if sideIsForfeited(state.Sides, player.SideID) {
				continue
			}

			for _, teamIndex := range player.ActiveIndices {
				var candidate engine.PokemonTarget = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
				if candidate != action.Actor && player.Team[teamIndex].HP > 0 {
					targets = append(targets, candidate)
				}
			}
		}

		if len(targets) == 0 {
			err = fmt.Errorf("move has no active adjacent targets")
		}

		return
	}

	if move.Target == moves.TargetRandomNormal {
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
			return
		}

		var targetIndex int
		if targetIndex, err = resolver.randomIntn(len(targets)); err != nil {
			return
		}

		targets = []engine.PokemonTarget{targets[targetIndex]}
		return
	}

	if move == moves.ByID.Spotlight {
		if action.Action.Target == nil {
			err = fmt.Errorf("Spotlight needs a target")
			return
		}

		if _, err = activePokemon(&state, *action.Action.Target); err == nil {
			targets = append(targets, *action.Action.Target)
		}

		return
	}

	if action.Action.Target != nil {
		var target engine.PokemonTarget = *action.Action.Target
		if _, err = activePokemon(&state, target); err != nil {
			return
		}

		if target.SideID == action.Actor.SideID && move.Target != moves.TargetAny {
			err = fmt.Errorf("moves cannot target an ally with this target mode")
			return
		}

		var attacker *engine.Pokemon
		if attacker, err = activePokemon(&state, action.Actor); err != nil {
			return
		}

		if target.SideID != action.Actor.SideID {
			target = redirectSingleTarget(state, action.Actor.SideID, attacker, target)
		}

		targets = append(targets, target)
		return
	}

	for _, player := range state.Players {
		if (move.Target != moves.TargetAny && player.SideID == action.Actor.SideID) || sideIsForfeited(state.Sides, player.SideID) {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			if player.Team[teamIndex].HP > 0 && (player.ID != action.Actor.PlayerID || teamIndex != action.Actor.TeamIndex) {
				targets = append(targets, engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex})
			}
		}
	}

	if move.Target != moves.TargetNormal && move.Target != moves.TargetAny {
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

// redirectSingleTarget routes a single-target move to an active opposing redirection effect.
func redirectSingleTarget(state engine.StateSnapshot, attackingSide string, attacker *engine.Pokemon, original engine.PokemonTarget) (target engine.PokemonTarget) {
	target = original
	for _, player := range state.Players {
		if player.SideID != original.SideID || player.SideID == attackingSide {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var pokemon engine.Pokemon = player.Team[teamIndex]
			if pokemon.HP > 0 && (pokemon.Volatile.FollowMe || pokemon.Volatile.Spotlight || (pokemon.Volatile.RagePowder && !powderImmune(attacker))) {
				target = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
				return
			}
		}
	}

	return
}

// findSnatcher locates an active opponent waiting to steal a snatchable status move.
func findSnatcher(state engine.StateSnapshot, attackingSide string) (target engine.PokemonTarget, found bool) {
	for _, player := range state.Players {
		if player.SideID == attackingSide || sideIsForfeited(state.Sides, player.SideID) {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			if player.Team[teamIndex].HP > 0 && player.Team[teamIndex].Volatile.Snatching {
				target = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
				found = true
				return
			}
		}
	}

	return
}

// blockedByImprison reports whether an active opponent has Imprisoned the selected move.
func blockedByImprison(state engine.StateSnapshot, attackingSide string, move *moves.Move) (blocked bool) {
	for _, player := range state.Players {
		if player.SideID == attackingSide || sideIsForfeited(state.Sides, player.SideID) {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var imprisoned engine.Pokemon = player.Team[teamIndex]
			if imprisoned.HP <= 0 || !imprisoned.Volatile.Imprison {
				continue
			}

			for _, knownMove := range imprisoned.Moves {
				if knownMove == move {
					blocked = true
					return
				}
			}
		}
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
