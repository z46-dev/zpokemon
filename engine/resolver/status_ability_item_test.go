package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestStatusProtectionAbilitiesBlockTheirMatchingConditions covers shared immunity hooks.
func TestStatusProtectionAbilitiesBlockTheirMatchingConditions(t *testing.T) {
	type statusAbilityCase struct {
		name    string
		ability *abilities.Ability
		move    *moves.Move
	}

	var cases []statusAbilityCase = []statusAbilityCase{
		{name: "limber blocks paralysis", ability: abilities.ByID.Limber, move: moves.ByID.Thunderwave},
		{name: "insomnia blocks sleep", ability: abilities.ByID.Insomnia, move: moves.ByID.Spore},
		{name: "vital spirit blocks sleep", ability: abilities.ByID.Vitalspirit, move: moves.ByID.Spore},
		{name: "immunity blocks poison", ability: abilities.ByID.Immunity, move: moves.ByID.Toxic},
		{name: "water veil blocks burn", ability: abilities.ByID.Waterveil, move: moves.ByID.Willowisp},
		{name: "magma armor blocks freeze", ability: abilities.ByID.Magmaarmor, move: moves.ByID.Powdersnow},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var (
				actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, testCase.move, 100, 100, engine.StatSpread{Attack: 100, SpecialAttack: 100, Defense: 100, SpecialDefense: 100, Speed: 100})
				foe   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, SpecialDefense: 100, Speed: 50})
			)

			foe.Ability = testCase.ability

			var result engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: testCase.move}, fixedRandom{value: 0})
			assert.Empty(t, result.State.Players[1].Team[0].Status)
		})
	}
}

// TestStatusAndConfusionBerriesCureAndConsume checks targeted cures, Lum, Persim, and suppression.
func TestStatusAndConfusionBerriesCureAndConsume(t *testing.T) {
	type statusBerryCase struct {
		name string
		item *items.Item
		move *moves.Move
	}

	var statusCases []statusBerryCase = []statusBerryCase{
		{name: "cheri cures paralysis", item: items.ByID.Cheriberry, move: moves.ByID.Thunderwave},
		{name: "chesto cures sleep", item: items.ByID.Chestoberry, move: moves.ByID.Spore},
		{name: "pecha cures poison", item: items.ByID.Pechaberry, move: moves.ByID.Toxic},
		{name: "rawst cures burn", item: items.ByID.Rawstberry, move: moves.ByID.Willowisp},
		{name: "aspear cures freeze", item: items.ByID.Aspearberry, move: moves.ByID.Powdersnow},
		{name: "lum cures major status", item: items.ByID.Lumberry, move: moves.ByID.Toxic},
	}

	for _, testCase := range statusCases {
		t.Run(testCase.name, func(t *testing.T) {
			var (
				actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, testCase.move, 100, 100, engine.StatSpread{Attack: 100, SpecialAttack: 100, Defense: 100, SpecialDefense: 100, Speed: 100})
				foe   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, SpecialDefense: 100, Speed: 50})
			)

			foe.Item = testCase.item

			var result engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: testCase.move}, fixedRandom{value: 0})
			assert.Empty(t, result.State.Players[1].Team[0].Status)
			assert.Nil(t, result.State.Players[1].Team[0].Item)
			assert.Contains(t, result.Events, engine.Event{Kind: engine.EventItemConsumed, Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Target: &engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Item: testCase.item})
		})
	}

	var (
		actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Confuseray, 100, 100, engine.StatSpread{Speed: 100})
		foe   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50})
	)

	foe.Item = items.ByID.Persimberry

	var result engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Confuseray}, &sequenceRandom{values: []int{0}})
	assert.Zero(t, result.State.Players[1].Team[0].ConfusionTurns)
	assert.Nil(t, result.State.Players[1].Team[0].Item)

	foe.Item = items.ByID.Cheriberry
	foe.Volatile.EmbargoTurns = 1
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Thunderwave}, &sequenceRandom{values: []int{0}})
	assert.Equal(t, moves.StatusParalysis, result.State.Players[1].Team[0].Status)
	assert.NotNil(t, result.State.Players[1].Team[0].Item)

	var immune engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50})
	immune.Ability = abilities.ByID.Limber
	result = resolveOneMove(t, actor, immune, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Thunderwave}, &sequenceRandom{values: []int{0}})
	assert.Empty(t, result.State.Players[1].Team[0].Status)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Confuseray, 100, 100, engine.StatSpread{Speed: 100})
	immune.Ability = abilities.ByID.Owntempo
	result = resolveOneMove(t, actor, immune, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Confuseray}, &sequenceRandom{values: []int{0}})
	assert.Zero(t, result.State.Players[1].Team[0].ConfusionTurns)
}
