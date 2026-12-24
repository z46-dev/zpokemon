package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// moveBypassesSubstitute checks move flags and Infiltrator before substitute handling.
func moveBypassesSubstitute(attacker *engine.Pokemon, move *moves.Move) (bypasses bool) {
	bypasses = move != nil && (move.Flags.Has(moves.FlagBypassSub) || attacker != nil && attacker.Ability == abilities.ByID.Infiltrator && !abilitySuppressed(attacker))
	return
}
