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

// TestDamageAbilityFamiliesChecksSharedBoostAndImmunityHandlers covers power and absorption families.
func TestDamageAbilityFamiliesChecksSharedBoostAndImmunityHandlers(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 50})
		base     engine.Resolution
		boosted  engine.Resolution
		immune   engine.Resolution
	)

	base = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	attacker.Ability = abilities.ByID.Technician
	boosted = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Greater(t, boosted.Events[0].Amount, base.Events[0].Amount)
	attacker.Volatile.GastroAcid = true
	boosted = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Equal(t, base.Events[0].Amount, boosted.Events[0].Amount)

	attacker = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Thunderbolt, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Lightningrod
	immune = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Thunderbolt}, fixedRandom{})
	assert.Equal(t, 500, immune.State.Players[1].Team[0].HP)
	assert.Equal(t, 1, immune.State.Players[1].Team[0].Stages.SpecialAttack)
}

// TestTypeBoostGemAndResistBerryFamilies checks held type modifiers and one-use items.
func TestTypeBoostGemAndResistBerryFamilies(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Flamethrower, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
		base     engine.Resolution
		boosted  engine.Resolution
		gemmed   engine.Resolution
		resisted engine.Resolution
	)

	base = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}, fixedRandom{})
	attacker.Item = items.ByID.Charcoal
	boosted = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}, fixedRandom{})
	assert.Greater(t, boosted.Events[0].Amount, base.Events[0].Amount)
	attacker.Volatile.EmbargoTurns = 2
	boosted = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}, fixedRandom{})
	assert.Equal(t, base.Events[0].Amount, boosted.Events[0].Amount)
	attacker.Volatile.EmbargoTurns = 0

	attacker.Item = items.ByID.Firegem
	gemmed = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}, fixedRandom{})
	assert.Nil(t, gemmed.State.Players[0].Team[0].Item)
	assert.Equal(t, engine.EventItemConsumed, gemmed.Events[0].Kind)

	attacker = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Icebeam, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 100})
	defender = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
	base = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Icebeam}, fixedRandom{})
	defender.Item = items.ByID.Yacheberry
	resisted = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Icebeam}, fixedRandom{})
	assert.Less(t, resisted.Events[len(resisted.Events)-1].Amount, base.Events[0].Amount)
	assert.Nil(t, resisted.State.Players[1].Team[0].Item)

	attacker = mechanicPokemon(species.ByID.Charizard, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
	defender = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	base = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	attacker.Item = items.ByID.Pinkbow
	boosted = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Greater(t, boosted.Events[0].Amount, base.Events[0].Amount)
}

// TestThresholdBerryAndWeatherSpeedFamilies checks end-of-hit berry triggers and field-dependent Speed.
func TestThresholdBerryAndWeatherSpeedFamilies(t *testing.T) {
	var (
		actor engine.Pokemon       = mechanicPokemon(species.ByID.Pelipper, moves.ByID.Tackle, 30, 100, engine.StatSpread{Attack: 50, Defense: 50, Speed: 40})
		foe   engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 50, Defense: 50, Speed: 70})
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", ActiveSlots: 1}, {ID: "blue", ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
			Field: engine.FieldState{Weather: engine.WeatherState{Kind: moves.WeatherRain}, Initialized: true},
		}
		result engine.Resolution
		err    error
	)

	state.Players[0].Team[0].Ability = abilities.ByID.Swiftswim
	state.Players[0].Team[0].Item = items.ByID.Sitrusberry
	result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
	})

	assert.NoError(t, err)
	assert.Greater(t, result.State.Players[0].Team[0].HP, 30)
	assert.Nil(t, result.State.Players[0].Team[0].Item)
	assert.Equal(t, "p1", result.Events[0].Actor.PlayerID)

	actor.Item = items.ByID.Berry
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Equal(t, 40, result.State.Players[0].Team[0].HP)
	actor.Item = items.ByID.Goldberry
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Equal(t, 60, result.State.Players[0].Team[0].HP)
}

// TestSturdyAndFocusSashPreventOneHitKnockouts covers ability and item survival effects.
func TestSturdyAndFocusSashPreventOneHitKnockouts(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 500, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Defense: 50, Speed: 50})
		sturdy   engine.Resolution
		sashed   engine.Resolution
	)

	defender.Ability = abilities.ByID.Sturdy
	sturdy = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Equal(t, 1, sturdy.State.Players[1].Team[0].HP)

	defender.Ability = nil
	defender.Item = items.ByID.Focussash
	sashed = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Equal(t, 1, sashed.State.Players[1].Team[0].HP)
	assert.Nil(t, sashed.State.Players[1].Team[0].Item)
}

// TestChoiceItemLocksTheFirstSelectedMove checks a lock persists until switching.
func TestChoiceItemLocksTheFirstSelectedMove(t *testing.T) {
	var (
		actor engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 50, Defense: 50, Speed: 100})
		foe   engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 50, Defense: 50, Speed: 50})
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red"}, {ID: "blue"}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
		}
		first  engine.Resolution
		second engine.Resolution
		err    error
	)

	state.Players[0].Team[0].Moves = []*moves.Move{moves.ByID.Tackle, moves.ByID.Growl}
	state.Players[0].Team[0].Item = items.ByID.Choiceband
	first, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle},
	}})

	assert.NoError(t, err)
	assert.Same(t, moves.ByID.Tackle, first.State.Players[0].Team[0].ChoiceLockedMove)

	second, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(first.State, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Growl},
	}})

	assert.NoError(t, err)
	assert.Equal(t, engine.EventMoveFailed, second.Events[0].Kind)
}

// TestPriorityAndSoundDefenseFamilies checks Prankster, Custap Berry, and Soundproof.
func TestPriorityAndSoundDefenseFamilies(t *testing.T) {
	var (
		actor engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Growl, 20, 100, engine.StatSpread{Attack: 50, Defense: 50, Speed: 10})
		foe   engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 50, Defense: 50, Speed: 100})
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", ActiveSlots: 1}, {ID: "blue", ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
		}
		result engine.Resolution
		err    error
	)

	state.Players[0].Team[0].Ability = abilities.ByID.Prankster
	state.Players[0].Team[0].Item = items.ByID.Custapberry
	result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Growl}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
	})

	assert.NoError(t, err)
	assert.Equal(t, engine.EventItemConsumed, result.Events[0].Kind)
	assert.Equal(t, "p1", result.Events[0].Actor.PlayerID)
	assert.Equal(t, -1, result.State.Players[1].Team[0].Stages.Attack)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Sing, 100, 100, engine.StatSpread{SpecialAttack: 50, Speed: 100})
	foe = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Defense: 50, Speed: 50})
	foe.Ability = abilities.ByID.Soundproof
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Sing}, fixedRandom{})
	assert.Empty(t, result.State.Players[1].Team[0].Status)
	assert.Equal(t, engine.EventMoveBlocked, result.Events[0].Kind)
}
