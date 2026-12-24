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

// TestFlowerGiftAndFriendGuardModifyDamage checks sunlight boosts and the doubles ally reduction.
func TestFlowerGiftAndFriendGuardModifyDamage(t *testing.T) {
	var (
		actor              engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		target             engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		attacker           engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 150, SpecialAttack: 150, Speed: 100})
		defender           engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 50})
		basePhysical       int
		flowerGiftPhysical int
		baseSpecial        int
		flowerGiftDefense  int
		baseDoubles        int
		friendGuardDoubles int
	)

	basePhysical = resolveConfiguredDamage(t, []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
	}, engine.FieldState{}, actor, target, moves.ByID.Tackle)
	attacker.Ability = abilities.ByID.Flowergift
	flowerGiftPhysical = resolveConfiguredDamage(t, []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
	}, engine.FieldState{Weather: engine.WeatherState{Kind: moves.WeatherSun}}, actor, target, moves.ByID.Tackle)
	assert.Greater(t, flowerGiftPhysical, basePhysical)

	attacker.Ability = nil
	defender.Ability = nil

	var (
		specialAttacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Psychic, 500, 500, engine.StatSpread{SpecialAttack: 500, Speed: 100})
		specialDefender engine.Pokemon = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
	)

	baseSpecial = resolveConfiguredDamage(t, []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{specialAttacker}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{specialDefender}},
	}, engine.FieldState{}, actor, target, moves.ByID.Psychic)
	specialDefender.Ability = abilities.ByID.Flowergift
	flowerGiftDefense = resolveConfiguredDamage(t, []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{specialAttacker}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{specialDefender}},
	}, engine.FieldState{Weather: engine.WeatherState{Kind: moves.WeatherSun}}, actor, target, moves.ByID.Psychic)
	assert.Less(t, flowerGiftDefense, baseSpecial)
	baseDoubles = resolveConfiguredDamage(t, []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
		{ID: "p3", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Speed: 50})}},
	}, engine.FieldState{}, actor, target, moves.ByID.Tackle)

	var friendGuard engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Speed: 50})
	friendGuard.Ability = abilities.ByID.Friendguard
	friendGuardDoubles = resolveConfiguredDamage(t, []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
		{ID: "p3", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{friendGuard}},
	}, engine.FieldState{}, actor, target, moves.ByID.Tackle)
	assert.Less(t, friendGuardDoubles, baseDoubles)
}

// resolveConfiguredDamage returns one move's damage from configured active teams.
func resolveConfiguredDamage(t *testing.T, players []engine.Player, field engine.FieldState, actor, target engine.PokemonTarget, move *moves.Move) (damage int) {
	t.Helper()

	var (
		state  engine.StateSnapshot = engine.StateSnapshot{Sides: []engine.Side{{ID: "red"}, {ID: "blue"}}, Players: players, Field: field}
		result engine.Resolution
		err    error
	)

	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: 1}).Resolve(state, []engine.PlayerAction{{
		PlayerID: actor.PlayerID, Actor: actor, Action: engine.Action{Kind: engine.ActionUseMove, Move: move, Target: &target},
	}}); !assert.NoError(t, err) {
		return
	}

	for _, event := range result.Events {
		if event.Kind == engine.EventMoveUsed && event.Actor == actor {
			damage = event.Amount
			return
		}
	}

	assert.Fail(t, "move used event not found")
	return
}
