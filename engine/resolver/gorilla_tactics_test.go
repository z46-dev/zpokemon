package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestGorillaTacticsBoostsPhysicalDamageAndLocksTheChosenMove verifies both linked effects.
func TestGorillaTacticsBoostsPhysicalDamageAndLocksTheChosenMove(t *testing.T) {
	var (
		attacker       engine.Pokemon = mechanicPokemon(species.ByID.Darumaka, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender       engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Defense: 100, Speed: 50})
		baseline       engine.Resolution
		boosted        engine.Resolution
		blocked        engine.Resolution
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		err            error
	)

	attacker.Moves = []*moves.Move{moves.ByID.Tackle, moves.ByID.Bodyslam}
	attacker.Ability = abilities.ByID.Gorillatactics

	baseline = resolveOneMove(t, mechanicPokemon(species.ByID.Darumaka, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100}), defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	boosted = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Greater(t, moveDamage(boosted), moveDamage(baseline))
	assert.Equal(t, moves.ByID.Tackle, boosted.State.Players[0].Team[0].ChoiceLockedMove)

	if blocked, err = battleResolver.Resolve(boosted.State, []engine.PlayerAction{{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bodyslam}}}); err != nil {
		t.Fatalf("resolve locked move: %v", err)
	}

	assert.Equal(t, engine.EventMoveFailed, blocked.Events[0].Kind)
}
