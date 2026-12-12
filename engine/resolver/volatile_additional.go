package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// applyAdditionalVolatile applies the stateful volatile effects outside the original resolver slice.
func (resolver *Resolver) applyAdditionalVolatile(target *engine.Pokemon, targetRef engine.PokemonTarget, status moves.VolatileStatus, action engine.PlayerAction, events *[]engine.Event) (applied bool, err error) {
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
		state.ElectrifyTurns = 2
	case moves.VolatileEmbargo:
		if state.EmbargoTurns > 0 {
			return
		}

		state.EmbargoTurns = 5
	case moves.VolatileFocusenergy:
		state.FocusEnergy = true
	case moves.VolatileFollowme:
		state.FollowMe = true
	case moves.VolatileForesight:
		state.Foresight = true
	case moves.VolatileGastroacid:
		state.GastroAcid = true
	case moves.VolatileGlaiverush:
		state.GlaiveRush = true
	case moves.VolatileGrudge:
		state.Grudge = true
	case moves.VolatileHealblock:
		if state.HealBlockTurns > 0 {
			return
		}

		state.HealBlockTurns = 5
	case moves.VolatileHelpinghand:
		state.HelpingHand = true
	case moves.VolatileImprison:
		state.Imprison = true
	case moves.VolatileLaserfocus:
		state.LaserFocus = true
	case moves.VolatileLockedmove:
		if state.LockedMove != nil {
			return
		}

		var duration int
		if duration, err = resolver.randomIntn(2); err != nil {
			return
		}

		state.LockedMove = action.Action.Move
		if state.LockedTurns, err = durationForRoll(duration, 2, 3); err != nil {
			return
		}
	case moves.VolatileMagiccoat:
		state.MagicCoat = true
	case moves.VolatileMiracleeye:
		state.MiracleEye = true
	case moves.VolatileMustrecharge:
		state.MustRecharge = true
	case moves.VolatileNoretreat:
		state.NoRetreat = true
	case moves.VolatileOctolock:
		state.OctolockSource = action.Actor
	case moves.VolatilePowder:
		state.Powdered = true
		state.PowderTurns = 2
	case moves.VolatilePowershift:
		state.PowerShift = true
	case moves.VolatilePowertrick:
		state.PowerTrick = !state.PowerTrick
	case moves.VolatileRage:
		state.Rage = true
	case moves.VolatileRagepowder:
		state.RagePowder = true
	case moves.VolatileRoost:
		state.Roosting = true
	case moves.VolatileSnatch:
		state.Snatching = true
	case moves.VolatileSparklingaria:
		if target.Status == moves.StatusBurn {
			target.Status = ""
			*events = append(*events, engine.Event{Kind: engine.EventStatusChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef})
		}
	case moves.VolatileSpotlight:
		state.Spotlight = true
	case moves.VolatileStockpile:
		if state.Stockpile >= 3 {
			return
		}

		state.Stockpile++
	case moves.VolatileSyrupbomb:
		state.SyrupBombTurns = 4
	case moves.VolatileUproar:
		state.UproarTurns = 3
		state.UproarMove = action.Action.Move
		state.LockedMove = action.Action.Move
		state.LockedTurns = 3
	default:
		err = fmt.Errorf("unsupported volatile status %q", status)
		return
	}

	applied = true
	*events = append(*events, engine.Event{Kind: engine.EventVolatileChanged, Actor: action.Actor, Move: action.Action.Move, Target: &targetRef, Volatile: status, VolatileActive: true})
	return
}
