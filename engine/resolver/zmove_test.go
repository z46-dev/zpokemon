package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestZMoveTypeAndSignatureCrystalsCheckPowerAndPerSideUse verifies both typed crystal paths.
func TestZMoveTypeAndSignatureCrystalsCheckPowerAndPerSideUse(t *testing.T) {
	var (
		actor       engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Thunderbolt, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		foe         engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		actorTarget engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		state       engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
		}
		rules          *regulation.Regulation
		battleResolver *resolver.Resolver
		result         engine.Resolution
		err            error
	)

	if rules, err = regulation.NewRegulation().EnableZMoves().Build(); !assert.NoError(t, err) {
		return
	}

	battleResolver = resolver.NewWithRandomSource(rules, fixedRandom{})

	state.Players[0].Team[0].Item = items.ByID.Electriumz
	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: actorTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Thunderbolt, UseZMove: true}}}); !assert.NoError(t, err) {
		return
	}

	assert.True(t, result.State.Sides[0].ZMoveUsed)
	assert.Contains(t, result.Events, engine.Event{Kind: engine.EventZMoveUsed, Actor: actorTarget, Target: &actorTarget})
	assert.Equal(t, moves.ByID.Gigavolthavoc.Name, result.Events[1].Move.Name)
	assert.Equal(t, 175, result.Events[1].Move.BasePower)

	state.Players[0].Team[0].Item = items.ByID.Primariumz
	state.Players[0].Team[0].Species = species.ByID.Primarina
	state.Players[0].Team[0].Moves = []*moves.Move{moves.ByID.Sparklingaria}
	state.Sides[0].ZMoveUsed = false
	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: actorTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Sparklingaria, UseZMove: true}}}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, moves.ByID.Oceanicoperetta.Name, result.Events[1].Move.Name)
	assert.True(t, engine.CanUseZMove(engine.StateSnapshot{Sides: []engine.Side{{ID: "red"}}}, actorTarget, state.Players[0].Team[0], moves.ByID.Sparklingaria))
	state.Sides[0].ZMoveUsed = true

	if _, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: actorTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Sparklingaria, UseZMove: true}}}); err == nil {
		t.Fatal("expected one Z-Move per side")
	}
}

// TestDamagingZMoveAlwaysHitsEvenWhenItsBaseMoveMisses verifies Z-Move accuracy.
func TestDamagingZMoveAlwaysHitsEvenWhenItsBaseMoveMisses(t *testing.T) {
	var (
		attacker engine.Pokemon       = mechanicPokemon(species.ByID.Primarina, moves.ByID.Hydropump, 500, 500, engine.StatSpread{SpecialAttack: 200, Speed: 100})
		defender engine.Pokemon       = mechanicPokemon(species.ByID.Charizard, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 50})
		actor    engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		state    engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
			},
		}
		rules          *regulation.Regulation
		battleResolver *resolver.Resolver
		result         engine.Resolution
		usedZMove      bool
		err            error
	)

	state.Players[0].Team[0].Item = items.ByID.Wateriumz
	if rules, err = regulation.NewRegulation().EnableZMoves().Build(); !assert.NoError(t, err) {
		return
	}

	battleResolver = resolver.NewWithRandomSource(rules, fixedRandom{value: 99})
	result, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Hydropump}}})
	if !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, 1000, result.State.Players[1].Team[0].HP)
	result, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Hydropump, UseZMove: true}}})
	if !assert.NoError(t, err) {
		return
	}

	assert.Less(t, result.State.Players[1].Team[0].HP, 1000)
	for _, event := range result.Events {
		if event.Kind == engine.EventMoveUsed && event.Move.Name == "Hydro Vortex" {
			usedZMove = true
			assert.True(t, event.Move.AlwaysHits)
		}
	}

	assert.True(t, usedZMove)
}

// TestZMoveStatusCrystalUsesTheMove'sZEffect checks the shared status-move augmentation path.
func TestZMoveStatusCrystalUsesTheMovesZEffect(t *testing.T) {
	var (
		actor       engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		foe         engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		actorTarget engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		state       engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
		}
		rules          *regulation.Regulation
		battleResolver *resolver.Resolver
		result         engine.Resolution
		err            error
	)

	if rules, err = regulation.NewRegulation().EnableZMoves().Build(); !assert.NoError(t, err) {
		return
	}

	battleResolver = resolver.NewWithRandomSource(rules, fixedRandom{})
	state.Players[0].Team[0].Item = items.ByID.Wateriumz
	state.Players[0].Team[0].Stages.Attack = -1

	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: actorTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Swordsdance, UseZMove: true}}}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, 2, result.State.Players[0].Team[0].Stages.Attack)
	assert.True(t, result.State.Sides[0].ZMoveUsed)
}

// TestZMoveRedirectEffectRoutesAHitToItsUser checks the two status Z-Moves with a redirection effect.
func TestZMoveRedirectEffectRoutesAHitToItsUser(t *testing.T) {
	var (
		userTarget     engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		allyTarget     engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p3", TeamIndex: 0}
		attackerTarget engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		user           engine.Pokemon       = mechanicPokemon(species.ByID.Gengar, moves.ByID.Destinybond, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 120})
		ally           engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Speed: 50})
		attacker       engine.Pokemon       = mechanicPokemon(species.ByID.Charmander, moves.ByID.Bite, 500, 500, engine.StatSpread{Attack: 100, Speed: 80})
		state          engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1", "p3"}, ActiveSlots: 2}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{user}},
				{ID: "p3", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{ally}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
			},
		}
		rules          *regulation.Regulation
		battleResolver *resolver.Resolver
		result         engine.Resolution
		err            error
	)

	state.Players[0].Team[0].Item = items.ByID.Ghostiumz
	if rules, err = regulation.NewRegulation().EnableZMoves().Build(); !assert.NoError(t, err) {
		return
	}

	battleResolver = resolver.NewWithRandomSource(rules, fixedRandom{value: 1})
	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: userTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Destinybond, UseZMove: true}},
		{PlayerID: "p3", Actor: allyTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Swordsdance}},
		{PlayerID: "p2", Actor: attackerTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bite, Target: &allyTarget}},
	}); !assert.NoError(t, err) {
		return
	}

	for _, event := range result.Events {
		if event.Kind == engine.EventMoveUsed && event.PlayerID == "p2" {
			assert.Equal(t, &userTarget, event.Target)
			return
		}
	}

	t.Fatal("expected the opposing move to be redirected to the Z-Move user")
}
