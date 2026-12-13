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

// TestResolvePressureChargesPerTarget checks Pressure adds PP cost for each targeted opposing holder.
func TestResolvePressureChargesPerTarget(t *testing.T) {
	var (
		actor  engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 100})
		foe    engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 50})
		result engine.Resolution
		err    error
	)

	actor.PP = []engine.MovePP{{Current: 8, Maximum: 8}}
	foe.Ability = abilities.ByID.Pressure
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, 6, result.State.Players[0].Team[0].PP[0].Current)

	actor.PP[0].Current = 8
	foe.Volatile.GastroAcid = true
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, 7, result.State.Players[0].Team[0].PP[0].Current)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Rockslide, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 100})
	actor.PP = []engine.MovePP{{Current: 8, Maximum: 8}}
	foe.Volatile.GastroAcid = false
	var (
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red"}, {ID: "blue"}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0, 1}, Team: []engine.Pokemon{foe, foe}},
			},
		}
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), &sequenceRandom{values: []int{0, 0, 0}})
	)

	result, err = battleResolver.Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Rockslide},
	}})
	assert.NoError(t, err)
	assert.Equal(t, 5, result.State.Players[0].Team[0].PP[0].Current)
}

// TestResolvePPRecoveryAndMoveDrains covers Leppa Berry, Spite, and Eerie Spell PP changes.
func TestResolvePPRecoveryAndMoveDrains(t *testing.T) {
	var (
		actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 100})
		foe   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 50})
	)

	actor.PP = []engine.MovePP{{Current: 1, Maximum: 20}}
	actor.Item = items.ByID.Leppaberry

	var result engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, 10, result.State.Players[0].Team[0].PP[0].Current)
	assert.Nil(t, result.State.Players[0].Team[0].Item)
	assert.Equal(t, engine.EventItemConsumed, result.Events[1].Kind)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Spite, 100, 100, engine.StatSpread{SpecialAttack: 100, Speed: 100})
	foe = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 50})
	actor.PP = []engine.MovePP{{Current: 10, Maximum: 10}}
	foe.PP = []engine.MovePP{{Current: 10, Maximum: 10}}
	foe.LastMove = moves.ByID.Tackle
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Spite}, &sequenceRandom{values: []int{0}})
	assert.Equal(t, 6, result.State.Players[1].Team[0].PP[0].Current)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Eeriespell, 100, 100, engine.StatSpread{SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
	foe.PP[0].Current = 8
	foe.Stats.SpecialDefense = 100
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Eeriespell}, &sequenceRandom{values: []int{0, 0, 0}})
	assert.Equal(t, 5, result.State.Players[1].Team[0].PP[0].Current)
}

// TestResolveGrudgeDepletesTheKnockingOutMove checks Grudge removes all remaining PP.
func TestResolveGrudgeDepletesTheKnockingOutMove(t *testing.T) {
	var (
		actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 100})
		foe   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 50})
	)

	actor.PP = []engine.MovePP{{Current: 10, Maximum: 10}}
	foe.Volatile.Grudge = true

	var result engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, 0, result.State.Players[0].Team[0].PP[0].Current)
}

// TestResolveTrumpCardPowerUsesRemainingPP checks PP-based power updates after the move cost.
func TestResolveTrumpCardPowerUsesRemainingPP(t *testing.T) {
	var (
		actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Trumpcard, 100, 100, engine.StatSpread{SpecialAttack: 100, Speed: 100})
		foe   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{SpecialDefense: 100, Speed: 50})
	)

	actor.PP = []engine.MovePP{{Current: 1, Maximum: 5}}

	var highPower engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Trumpcard}, &sequenceRandom{values: []int{0, 0}})
	actor.PP[0].Current = 5

	var lowPower engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Trumpcard}, &sequenceRandom{values: []int{0, 0}})
	assert.Greater(t, highPower.Events[0].Amount, lowPower.Events[0].Amount)
}

// TestResolveStruggleIsTypelessAndRecoilUsesMaximumHP verifies fallback damage and recoil semantics.
func TestResolveStruggleIsTypelessAndRecoilUsesMaximumHP(t *testing.T) {
	var (
		actor  engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 100})
		foe    engine.Pokemon = mechanicPokemon(species.ByID.Gastly, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Defense: 100, Speed: 50})
		result engine.Resolution
	)

	actor.Species = species.ByID.Gastly
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Struggle}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, 75, result.State.Players[0].Team[0].HP)
	assert.NotZero(t, result.Events[0].Amount)

	foe.Species = species.ByID.Gengar
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Struggle}, &sequenceRandom{values: []int{0, 0}})
	assert.NotZero(t, result.Events[0].Amount)
}

// TestLunarDanceRestoresIncomingPokemonPP checks the replacement receives PP recovery.
func TestLunarDanceRestoresIncomingPokemonPP(t *testing.T) {
	var (
		actor engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Lunardance, 100, 100, engine.StatSpread{Speed: 100})
		ally  engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 50})
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red"}, {ID: "blue"}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor, ally}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50})}},
			},
		}
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), &sequenceRandom{})
		result         engine.Resolution
		err            error
	)

	state.Players[0].Team[0].PP = []engine.MovePP{{Current: 10, Maximum: 10}}
	state.Players[1].Team[0].PP = []engine.MovePP{{Current: 10, Maximum: 10}}
	state.Players[0].Team[1].Status = moves.StatusBurn
	state.Players[0].Team[1].PP = []engine.MovePP{{Current: 1, Maximum: 10}}
	result, err = battleResolver.Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Lunardance},
	}})
	assert.NoError(t, err)
	result, err = battleResolver.ResolveReplacements(result.State, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1},
	}})
	assert.NoError(t, err)
	assert.Equal(t, 100, result.State.Players[0].Team[1].HP)
	assert.Empty(t, result.State.Players[0].Team[1].Status)
	assert.Equal(t, 10, result.State.Players[0].Team[1].PP[0].Current)
}
