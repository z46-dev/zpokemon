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

// TestMegaEvolutionUsesStoneLinkedFormAndIsLimitedToOnePerSide checks the generic Mega Stone path.
func TestMegaEvolutionUsesStoneLinkedFormAndIsLimitedToOnePerSide(t *testing.T) {
	var (
		actor  engine.Pokemon       = mechanicPokemon(species.ByID.Charizard, moves.ByID.Flamethrower, 200, 200, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		foe    engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		target engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		state  engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
		}
		rules          *regulation.Regulation = regulation.MegaEnabled()
		battleResolver *resolver.Resolver     = resolver.NewSeeded(rules, 1)
		result         engine.Resolution
		err            error
	)

	state.Players[0].Team[0].Item = items.ByID.Charizarditey
	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: target, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower, MegaEvolve: true}}}); err != nil {
		t.Fatalf("resolve Mega Evolution: %v", err)
	}

	assert.Equal(t, species.ByID.Charizardmegay, result.State.Players[0].Team[0].Species)
	assert.Equal(t, species.ByID.Charizardmegay.Abilities.Primary, result.State.Players[0].Team[0].Ability)
	assert.True(t, result.State.Sides[0].MegaEvolutionUsed)
	assert.Contains(t, result.Events, engine.Event{Kind: engine.EventMegaEvolved, Actor: target, Target: &target})

	if _, err = battleResolver.Resolve(result.State, []engine.PlayerAction{{PlayerID: "p1", Actor: target, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower, MegaEvolve: true}}}); err == nil {
		t.Fatal("expected a second Mega Evolution to fail")
	}
}

// TestMegaEvolutionHappensBeforeMovesRegardlessOfMovePriority checks the turn's pre-move phase.
func TestMegaEvolutionHappensBeforeMovesRegardlessOfMovePriority(t *testing.T) {
	var (
		metagross engine.Pokemon       = mechanicPokemon(species.ByID.Metagross, moves.ByID.Meteormash, 500, 500, engine.StatSpread{Attack: 200, Defense: 150, SpecialAttack: 100, SpecialDefense: 150, Speed: 50})
		dragonite engine.Pokemon       = mechanicPokemon(species.ByID.Dragonite, moves.ByID.Extremespeed, 500, 500, engine.StatSpread{Attack: 200, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 200})
		megaRef   engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		dragonRef engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		state     engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{metagross}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{dragonite}},
			},
		}
		result engine.Resolution
		err    error
	)

	state.Players[0].Team[0].Item = items.ByID.Metagrossite
	if result, err = resolver.NewWithRandomSource(regulation.MegaEnabled(), fixedRandom{value: 1}).Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: megaRef, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Meteormash, MegaEvolve: true}},
		{PlayerID: "p2", Actor: dragonRef, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Extremespeed}},
	}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, engine.EventMegaEvolved, result.Events[0].Kind)
	var moveActors []string
	for _, event := range result.Events {
		if event.Kind == engine.EventMoveUsed {
			moveActors = append(moveActors, event.PlayerID)
		}
	}

	assert.Equal(t, []string{"p2", "p1"}, moveActors)
}
