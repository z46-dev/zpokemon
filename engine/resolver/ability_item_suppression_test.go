package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestKlutzSuppressesHeldEffectsChecksTheSharedItemGate.
func TestKlutzSuppressesHeldEffectsChecksTheSharedItemGate(t *testing.T) {
	var (
		actor    engine.Pokemon    = mechanicPokemon(species.ByID.Charmander, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon    = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		base     engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 1})
	)

	actor.Item = items.ByID.Choiceband
	actor.Ability = abilities.ByID.Klutz

	var suppressed engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 1})
	assert.Equal(t, damageByPlayer(base.Events, "p1"), damageByPlayer(suppressed.Events, "p1"))
}

// TestRegeneratorRestoresHealthWhenSwitchingOut checks its switch-out timing.
func TestRegeneratorRestoresHealthWhenSwitchingOut(t *testing.T) {
	var (
		outgoing engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 300, engine.StatSpread{Attack: 100, Speed: 100})
		incoming engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 300, 300, engine.StatSpread{Speed: 50})
		foe      engine.Pokemon       = mechanicPokemon(species.ByID.Charmander, moves.ByID.Swordsdance, 300, 300, engine.StatSpread{Speed: 40})
		state    engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{outgoing, incoming}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
		}
		result engine.Resolution
		err    error
	)

	state.Players[0].Team[0].Ability = abilities.ByID.Regenerator

	var battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: 0})
	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Swordsdance}},
	}); err != nil {
		t.Fatalf("resolve switch: %v", err)
	}

	assert.Equal(t, 200, result.State.Players[0].Team[0].HP)
}
