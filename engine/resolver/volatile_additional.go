package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// applyAdditionalVolatile applies the stateful volatile effects outside the original resolver slice.
func (resolver *Resolver) applyAdditionalVolatile(battleState *engine.StateSnapshot, target *engine.Pokemon, targetRef engine.PokemonTarget, status moves.VolatileStatus, action engine.PlayerAction, events *[]engine.Event) (applied bool, err error) {
	var state *engine.VolatileState = &target.Volatile
	switch status {
	case moves.VolatileAttract:
		if state.Attracted || target.Gender == engine.GenderUnknown || target.Gender == action.ActorGender || action.ActorGender == engine.GenderUnknown {
			return
		}

		state.Attracted = true
	case moves.VolatileBide:
		if state.BideTurns > 0 {
			return
		}

		state.BideTurns = 2
		state.BideDamage = 0
	case moves.VolatileCurse:
		state.Cursed = true
		state.CurseSource = action.Actor
	case moves.VolatileDefensecurl:
		state.DefenseCurled = true
	case moves.VolatileDestinybond:
		state.DestinyBond = true
	case moves.VolatileDragoncheer:
		state.DragonCheer = true
	case moves.VolatileElectrify:
		state.Electrified = true
		state.ElectrifyTurns = 1
	case moves.VolatileEmbargo:
		if state.EmbargoTurns > 0 {
			return
		}

		state.EmbargoTurns = 5
		applied = true
	case moves.VolatileFocusenergy:
		state.FocusEnergy = true
	case moves.VolatileFollowme:
		if !sideHasMultipleActiveSlots(battleState, action.Actor.SideID) {
			return
		}

		state.FollowMe = true
	case moves.VolatileForesight:
		if state.Foresight || state.MiracleEye {
			return
		}

		state.Foresight = true
	case moves.VolatileGastroacid:
		var hasAbilityShield bool = target.Item == items.ByID.Abilityshield && state.EmbargoTurns == 0
		if state.GastroAcid || target.Ability == nil || target.Ability.Flags.Has(abilities.FlagCantSuppress) || hasAbilityShield {
			return
		}

		state.GastroAcid = true
		applied = true
	case moves.VolatileGrudge:
		state.Grudge = true
	case moves.VolatileHealblock:
		if state.HealBlockTurns > 0 {
			return
		}

		state.HealBlockTurns = 5
		applied = true
	case moves.VolatileHelpinghand:
		state.HelpingHand = true
	case moves.VolatileImprison:
		state.Imprison = true
	case moves.VolatileLaserfocus:
		state.LaserFocus = true
		state.LaserFocusTurns = 2
	case moves.VolatileLockedmove:
		if state.LockedMove != nil {
			return
		}

		var duration int
		if duration, err = resolver.randomIntn(3); err != nil {
			return
		}

		state.LockedMove = action.Action.Move
		if state.LockedTurns, err = durationForRoll(duration, 2, 3, 4); err != nil {
			return
		}
	case moves.VolatileMagiccoat:
		state.MagicCoat = true
	case moves.VolatileMiracleeye:
		if state.MiracleEye || state.Foresight {
			return
		}

		state.MiracleEye = true
	case moves.VolatileMustrecharge:
		state.MustRecharge = true
	case moves.VolatileNoretreat:
		if state.NoRetreat {
			return
		}

		state.NoRetreat = true
	case moves.VolatileOctolock:
		state.OctolockSource = action.Actor
	case moves.VolatilePowder:
		if powderImmune(target) {
			return
		}

		state.Powdered = true
		state.PowderTurns = 2
		applied = true
	case moves.VolatileMinimize:
		state.Minimized = true
		applied = true
	case moves.VolatilePowershift:
		state.PowerShift = !state.PowerShift
	case moves.VolatilePowertrick:
		state.PowerTrick = !state.PowerTrick
	case moves.VolatileRage:
		state.Rage = true
	case moves.VolatileRagepowder:
		if !sideHasMultipleActiveSlots(battleState, action.Actor.SideID) {
			return
		}

		state.RagePowder = true
	case moves.VolatileRoost:
		state.Roosting = true
		state.RoostTurns = 1
		state.RoostedFlying = speciesHasType(target, types.Flying)
		applied = true
	case moves.VolatileSnatch:
		state.Snatching = true
	case moves.VolatileSparklingaria:
		if target.Status != moves.StatusBurn {
			return
		}

		target.Status = ""
		*events = append(*events, engine.Event{Kind: engine.EventStatusChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef})
		applied = true
	case moves.VolatileSpotlight:
		if !sideHasMultipleActiveSlots(battleState, action.Actor.SideID) {
			return
		}

		state.Spotlight = true
	case moves.VolatileStockpile:
		if state.Stockpile >= 3 {
			return
		}

		state.Stockpile++
	case moves.VolatileSyrupbomb:
		state.SyrupBombTurns = 4
		applied = true
	case moves.VolatileUproar:
		if state.UproarTurns > 0 {
			return
		}

		state.UproarTurns = 3
		state.UproarMove = action.Action.Move
		state.LockedMove = action.Action.Move
		state.LockedTurns = 3
		applied = true
		cureSleepAcrossBattle(battleState, action, events)
	case moves.VolatileTaunt:
		if state.TauntTurns > 0 {
			return
		}

		state.TauntTurns = 3
	case moves.VolatileDisable:
		if target.LastMove == nil || state.DisableTurns > 0 {
			return
		}

		state.DisabledMove = target.LastMove
		state.DisableTurns = 5
	case moves.VolatileEncore:
		if target.LastMove == nil || state.EncoreTurns > 0 {
			return
		}

		state.EncoreMove = target.LastMove
		state.EncoreTurns = 3
	case moves.VolatileTorment:
		if state.Tormented {
			return
		}

		state.Tormented = true
	default:
		err = fmt.Errorf("unsupported volatile status %q", status)
		return
	}

	applied = true
	if status != moves.VolatileSparklingaria {
		*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	}

	return
}

// powderImmune reports whether Grass typing, Overcoat, or Safety Goggles prevent powder effects.
func powderImmune(pokemon *engine.Pokemon) (immune bool) {
	var abilityImmune bool = pokemon.Ability == abilities.ByID.Overcoat && !pokemon.Volatile.GastroAcid
	var itemImmune bool = pokemon.Item == items.ByID.Safetygoggles && pokemon.Volatile.EmbargoTurns == 0
	immune = speciesHasType(pokemon, types.Grass) || abilityImmune || itemImmune
	return
}

// sideHasMultipleActiveSlots reports whether redirection moves are usable in the current format.
func sideHasMultipleActiveSlots(state *engine.StateSnapshot, sideID string) (multiple bool) {
	for _, side := range state.Sides {
		if side.ID == sideID {
			multiple = side.ActiveSlots > 1
			return
		}
	}

	return
}

// cureSleepAcrossBattle removes sleep from active combatants when Uproar begins.
func cureSleepAcrossBattle(state *engine.StateSnapshot, action engine.PlayerAction, events *[]engine.Event) {
	for playerIndex := range state.Players {
		var player *engine.Player = &state.Players[playerIndex]
		for _, teamIndex := range player.ActiveIndices {
			var pokemon *engine.Pokemon = &player.Team[teamIndex]
			if pokemon.Status != moves.StatusSleep {
				continue
			}

			pokemon.Status = ""
			pokemon.SleepTurns = 0

			var target engine.PokemonTarget = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
			*events = append(*events, engine.Event{Kind: engine.EventStatusChanged, Actor: action.Actor, Move: action.Action.Move, Target: &target})
			if pokemon.Nightmared {
				pokemon.Nightmared = false
				*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &target, Volatile: moves.VolatileNightmare})
			}
		}
	}
}
