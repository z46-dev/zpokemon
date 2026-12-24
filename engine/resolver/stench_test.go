package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestStenchCanFlinchAnOpponentBeforeItsAction verifies Stench shares the flinch chance path.
func TestStenchCanFlinchAnOpponentBeforeItsAction(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Grimer, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Ability = abilities.ByID.Stench
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.Contains(t, result.Events, engine.Event{Kind: engine.EventVolatileChanged, Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Move: moves.ByID.Tackle, Target: &engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Volatile: moves.VolatileFlinch, VolatileActive: true})
}
