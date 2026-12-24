package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/moves"
)

// validateStatusMove ensures a status move only requests supported primary effects.
func validateStatusMove(move *moves.Move) (err error) {
	if move.Effects.Status != "" && !supportedStatus(move.Effects.Status) {
		err = fmt.Errorf("move %q has unsupported status %q", move.Name, move.Effects.Status)
		return
	}

	if move.Effects.SelfStatus != "" && !supportedStatus(move.Effects.SelfStatus) {
		err = fmt.Errorf("move %q has unsupported self status %q", move.Name, move.Effects.SelfStatus)
		return
	}

	if move.Effects.VolatileStatus != "" && !supportedVolatile(move.Effects.VolatileStatus) {
		err = fmt.Errorf("move %q has unsupported volatile effect %q", move.Name, move.Effects.VolatileStatus)
		return
	}

	if move.Effects.SelfVolatile != "" && !supportedVolatile(move.Effects.SelfVolatile) {
		err = fmt.Errorf("move %q has unsupported self volatile effect %q", move.Name, move.Effects.SelfVolatile)
		return
	}

	for _, secondary := range move.Effects.Secondaries {
		if secondary.Status != "" && !supportedStatus(secondary.Status) {
			err = fmt.Errorf("move %q has unsupported secondary status %q", move.Name, secondary.Status)
			return
		}

		if secondary.VolatileStatus != "" && !supportedVolatile(secondary.VolatileStatus) {
			err = fmt.Errorf("move %q has unsupported secondary volatile effect %q", move.Name, secondary.VolatileStatus)
			return
		}

		if secondary.SelfStatus != "" && !supportedStatus(secondary.SelfStatus) {
			err = fmt.Errorf("move %q has unsupported self status %q", move.Name, secondary.SelfStatus)
			return
		}

		if secondary.SelfVolatile != "" && !supportedVolatile(secondary.SelfVolatile) {
			err = fmt.Errorf("move %q has unsupported self secondary volatile effect %q", move.Name, secondary.SelfVolatile)
			return
		}
	}

	return
}

// supportedStatus reports whether a major status has resolver behavior.
func supportedStatus(status moves.Status) (supported bool) {
	switch status {
	case moves.StatusBurn, moves.StatusFreeze, moves.StatusParalysis, moves.StatusPoison, moves.StatusToxic, moves.StatusSleep:
		supported = true
	}

	return
}
