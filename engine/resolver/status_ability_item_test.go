package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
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
		{name: "burnt cures burn", item: items.ByID.Burntberry, move: moves.ByID.Willowisp},
		{name: "ice cures freeze", item: items.ByID.Iceberry, move: moves.ByID.Powdersnow},
		{name: "mint cures sleep", item: items.ByID.Mintberry, move: moves.ByID.Spore},
		{name: "miracle cures major status", item: items.ByID.Miracleberry, move: moves.ByID.Toxic},
		{name: "prz cure cures paralysis", item: items.ByID.Przcureberry, move: moves.ByID.Thunderwave},
		{name: "psn cure cures poison", item: items.ByID.Psncureberry, move: moves.ByID.Toxic},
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

	foe.Item = items.ByID.Bitterberry
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Confuseray}, &sequenceRandom{values: []int{0}})
	assert.Zero(t, result.State.Players[1].Team[0].ConfusionTurns)
	assert.Nil(t, result.State.Players[1].Team[0].Item)
	foe.Item = items.ByID.Miracleberry
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Confuseray}, &sequenceRandom{values: []int{0}})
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

// TestCheekPouchUsesGeneratedBerryMetadata checks the generated item category and shared heal hook.
func TestCheekPouchUsesGeneratedBerryMetadata(t *testing.T) {
	var (
		actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Thunderwave, 500, 500, engine.StatSpread{Speed: 100})
		foe   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 200, 500, engine.StatSpread{Speed: 50})
	)

	assert.True(t, items.ByID.Cheriberry.IsBerry)
	assert.False(t, items.ByID.Choiceband.IsBerry)
	foe.Ability = abilities.ByID.Cheekpouch
	foe.Item = items.ByID.Cheriberry

	var result engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Thunderwave}, fixedRandom{value: 0})
	assert.Empty(t, result.State.Players[1].Team[0].Status)
	assert.Greater(t, result.State.Players[1].Team[0].HP, 200)
	assert.Nil(t, result.State.Players[1].Team[0].Item)
}

// TestRipenDoublesThresholdBerryHealingAndStages checks numeric berry effects through generated metadata.
func TestRipenDoublesThresholdBerryHealingAndStages(t *testing.T) {
	var (
		actor    engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 100, 500, engine.StatSpread{Defense: 200, Speed: 50})
	)

	defender.Ability = abilities.ByID.Ripen
	defender.Item = items.ByID.Liechiberry

	var stages engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.Equal(t, 2, stages.State.Players[1].Team[0].Stages.Attack)
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 250, 500, engine.StatSpread{Defense: 200, Speed: 50})
	defender.Ability = abilities.ByID.Ripen
	defender.Item = items.ByID.Sitrusberry

	var healed engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.Greater(t, healed.State.Players[1].Team[0].HP, 375)
}

// TestGluttonyMovesPinchBerryActivationToHalfHealth checks its threshold override.
func TestGluttonyMovesPinchBerryActivationToHalfHealth(t *testing.T) {
	var (
		actor    engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 200, 500, engine.StatSpread{Defense: 200, Speed: 50})
	)

	defender.Ability = abilities.ByID.Gluttony
	defender.Item = items.ByID.Liechiberry

	var result engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 0})
	assert.Equal(t, 1, result.State.Players[1].Team[0].Stages.Attack)
	assert.Nil(t, result.State.Players[1].Team[0].Item)
}

// TestUnnervePreventsOpposingStatusBerryConsumption checks the shared berry suppression path.
func TestUnnervePreventsOpposingStatusBerryConsumption(t *testing.T) {
	var (
		actor    engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Thunderwave, 500, 500, engine.StatSpread{Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Speed: 50})
	)

	actor.Ability = abilities.ByID.Unnerve
	defender.Item = items.ByID.Cheriberry

	var result engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Thunderwave}, fixedRandom{value: 0})
	assert.Equal(t, moves.StatusParalysis, result.State.Players[1].Team[0].Status)
	assert.Equal(t, items.ByID.Cheriberry, result.State.Players[1].Team[0].Item)
}

// TestAromaVeilAndColorChangeCoverStatusAndTypeAbilities verifies reusable volatile and type hooks.
func TestAromaVeilAndColorChangeCoverStatusAndTypeAbilities(t *testing.T) {
	var (
		actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Taunt, 500, 500, engine.StatSpread{Speed: 100})
		foe   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	)

	foe.Ability = abilities.ByID.Aromaveil

	var result engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Taunt}, fixedRandom{})
	assert.Zero(t, result.State.Players[1].Team[0].Volatile.TauntTurns)
	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
	foe = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	foe.Ability = abilities.ByID.Colorchange
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Equal(t, []types.Type{types.Normal}, result.State.Players[1].Team[0].Types)
}

// TestPastelVeilProtectsActiveAlliesFromPoison checks its side-wide status protection.
func TestPastelVeilProtectsActiveAlliesFromPoison(t *testing.T) {
	var (
		actorTarget engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		foeTarget   engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		actor       engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Toxic, 500, 500, engine.StatSpread{Speed: 100})
		foe         engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Speed: 50})
		ally        engine.Pokemon       = mechanicPokemon(species.ByID.Sylveon, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Speed: 40})
		state       engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 2}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0, 1}, Team: []engine.Pokemon{foe, ally}},
			},
		}
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: 0})
		result         engine.Resolution
		err            error
	)

	state.Players[1].Team[1].Ability = abilities.ByID.Pastelveil
	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: actorTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Toxic, Target: &foeTarget}}}); !assert.NoError(t, err) {
		return
	}

	assert.Empty(t, result.State.Players[1].Team[0].Status)
}
