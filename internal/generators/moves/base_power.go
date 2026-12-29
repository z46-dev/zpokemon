package main

import "github.com/z46-dev/zpokemon/dex/moves"

// basePowerMode describes callback formulas for which Showdown exposes no static power metadata.
func basePowerMode(id string, callback bool) (mode moves.BasePowerMode) {
	if !callback {
		return
	}

	var sourceMove *moves.Move
	if sourceMove, _ = moves.MoveDex.ByID(id); sourceMove == nil {
		return
	}

	switch sourceMove {
	case moves.ByID.Grassknot, moves.ByID.Lowkick:
		mode = moves.BasePowerModeTargetWeight
	case moves.ByID.Heatcrash, moves.ByID.Heavyslam:
		mode = moves.BasePowerModeWeightRatio
	}
	return
}
