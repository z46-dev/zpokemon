package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestBigRootBoostsDrainAndBlunderPolicyActivatesOnMiss checks two reusable held-item triggers.
func TestBigRootBoostsDrainAndBlunderPolicyActivatesOnMiss(t *testing.T) {
	var (
		actor    engine.Pokemon    = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Gigadrain, 200, 500, engine.StatSpread{SpecialAttack: 150, Speed: 100})
		defender engine.Pokemon    = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
		base     engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Gigadrain}, fixedRandom{value: 1})
	)

	actor.Item = items.ByID.Bigroot

	var boosted engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Gigadrain}, fixedRandom{value: 1})
	assert.Greater(t, boosted.State.Players[0].Team[0].HP, base.State.Players[0].Team[0].HP)
	actor = mechanicPokemon(species.ByID.Charmander, moves.ByID.Stoneedge, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
	actor.Item = items.ByID.Blunderpolicy
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Speed: 50})

	var missed engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Stoneedge}, fixedRandom{value: 99})
	assert.Equal(t, 2, missed.State.Players[0].Team[0].Stages.Speed)
	assert.Nil(t, missed.State.Players[0].Team[0].Item)
}

// TestBindingBandBoostsPartialTrapResidual confirms the source's held item controls trap damage.
func TestBindingBandBoostsPartialTrapResidual(t *testing.T) {
	var (
		actor    engine.Pokemon    = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Whirlpool, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 100})
		defender engine.Pokemon    = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
		base     engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Whirlpool}, fixedRandom{value: 1})
	)

	actor.Item = items.ByID.Bindingband

	var (
		boosted                           engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Whirlpool}, fixedRandom{value: 1})
		baseTrapDamage, boostedTrapDamage int
	)

	for _, event := range base.Events {
		if event.Kind == engine.EventResidualDamage && event.Volatile == moves.VolatilePartiallytrapped {
			baseTrapDamage = event.Amount
		}
	}

	for _, event := range boosted.Events {
		if event.Kind == engine.EventResidualDamage && event.Volatile == moves.VolatilePartiallytrapped {
			boostedTrapDamage = event.Amount
		}
	}

	assert.Greater(t, boostedTrapDamage, baseTrapDamage)
}
