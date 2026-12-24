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

// TestAnalyticBoostsMovesAfterTheTargetActs verifies the shared turn-action state is used.
func TestAnalyticBoostsMovesAfterTheTargetActs(t *testing.T) {
	var (
		actorTarget    engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		defenderTarget engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		baseActor      engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 150, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		analyticActor  engine.Pokemon       = baseActor
		defender       engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 150, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		baseState      engine.StateSnapshot = engine.StateSnapshot{
			Sides:   []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{baseActor}}, {ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}}},
		}
		analyticState engine.StateSnapshot = engine.StateSnapshot{
			Sides:   []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{analyticActor}}, {ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}}},
		}
		actions []engine.PlayerAction = []engine.PlayerAction{
			{PlayerID: "p1", Actor: actorTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
			{PlayerID: "p2", Actor: defenderTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
		}
		baseResult     engine.Resolution
		analyticResult engine.Resolution
		err            error
	)

	analyticActor.Ability = abilities.ByID.Analytic
	analyticState.Players[0].Team[0] = analyticActor
	if baseResult, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: 1}).Resolve(baseState, actions); err != nil {
		t.Fatalf("resolve baseline: %v", err)
	}

	if analyticResult, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: 1}).Resolve(analyticState, actions); err != nil {
		t.Fatalf("resolve Analytic: %v", err)
	}

	assert.Greater(t, damageByPlayer(analyticResult.Events, "p1"), damageByPlayer(baseResult.Events, "p1"))
}

// damageByPlayer returns the direct damage event from the selected player's move.
func damageByPlayer(events []engine.Event, playerID string) (damage int) {
	for _, event := range events {
		if event.Kind == engine.EventMoveUsed && event.PlayerID == playerID {
			damage = event.Amount
			return
		}
	}

	return
}

// TestAirLockAndCloudNineSuppressWeatherCalculations checks both ability aliases through one path.
func TestAirLockAndCloudNineSuppressWeatherCalculations(t *testing.T) {
	var (
		clearSky int = resolveWeatherDamage(t, moves.WeatherNone, nil)
		sunny    int = resolveWeatherDamage(t, moves.WeatherSun, nil)
		airLock  int = resolveWeatherDamage(t, moves.WeatherSun, abilities.ByID.Airlock)
		cloud    int = resolveWeatherDamage(t, moves.WeatherSun, abilities.ByID.Cloudnine)
	)

	assert.Greater(t, sunny, clearSky)
	assert.Equal(t, clearSky, airLock)
	assert.Equal(t, clearSky, cloud)
}

// resolveWeatherDamage returns deterministic Flamethrower damage under the provided weather and ability.
func resolveWeatherDamage(t *testing.T, weather moves.Weather, ability *abilities.Ability) (damage int) {
	var (
		actor engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Charizard, moves.ByID.Flamethrower, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 150, SpecialDefense: 100, Speed: 100})}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})}},
			},
			Field: engine.FieldState{Weather: engine.WeatherState{Kind: weather}},
		}
		result engine.Resolution
		err    error
	)

	state.Players[1].Team[0].Ability = ability
	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: 1}).Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}}}); err != nil {
		t.Fatalf("resolve weather damage: %v", err)
	}

	damage = damageByPlayer(result.Events, "p1")
	return
}

// TestAuraAndEffectivenessAbilitiesApplyTheirDamageModifiers checks common final damage families.
func TestAuraAndEffectivenessAbilitiesApplyTheirDamageModifiers(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Bite, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 50})
		base     engine.Resolution
		aura     engine.Resolution
		reversed engine.Resolution
	)

	base = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bite}, fixedRandom{value: 1})
	defender.Ability = abilities.ByID.Darkaura
	aura = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bite}, fixedRandom{value: 1})
	attacker.Ability = abilities.ByID.Darkaura
	defender.Ability = abilities.ByID.Aurabreak
	reversed = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bite}, fixedRandom{value: 1})
	assert.Greater(t, aura.Events[0].Amount, base.Events[0].Amount)
	assert.Less(t, reversed.Events[0].Amount, base.Events[0].Amount)

	attacker = mechanicPokemon(species.ByID.Charmander, moves.ByID.Flamethrower, 500, 500, engine.StatSpread{SpecialAttack: 150, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
	base = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}, fixedRandom{value: 1})
	attacker.Ability = abilities.ByID.Tintedlens
	aura = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}, fixedRandom{value: 1})
	assert.Greater(t, aura.Events[0].Amount, base.Events[0].Amount)

	attacker = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Vinewhip, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	base = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Vinewhip}, fixedRandom{value: 1})
	attacker.Ability = abilities.ByID.Neuroforce
	aura = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Vinewhip}, fixedRandom{value: 1})
	assert.Greater(t, aura.Events[0].Amount, base.Events[0].Amount)
}

// TestSniperAndAllySupportAbilitiesBoostDamage checks critical and team support modifiers.
func TestSniperAndAllySupportAbilitiesBoostDamage(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Slash, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		base     engine.Resolution
		sniper   engine.Resolution
	)

	attacker.Volatile.FocusEnergy = true
	base = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Slash}, fixedRandom{value: 1})
	attacker.Ability = abilities.ByID.Sniper
	sniper = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Slash}, fixedRandom{value: 1})
	assert.True(t, sniper.Events[0].Critical)
	assert.Greater(t, sniper.Events[0].Amount, base.Events[0].Amount)

	assert.Greater(t, resolveAllySupportDamage(t, abilities.ByID.Battery), resolveAllySupportDamage(t, nil))
	assert.Greater(t, resolveAllySupportDamage(t, abilities.ByID.Powerspot), resolveAllySupportDamage(t, nil))
}

// TestSereneGraceAndSheerForceModifySecondaryMoveEffects checks chance and power together.
func TestSereneGraceAndSheerForceModifySecondaryMoveEffects(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Icebeam, 500, 500, engine.StatSpread{SpecialAttack: 150, Defense: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		base     engine.Resolution
		grace    engine.Resolution
		force    engine.Resolution
	)

	base = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Icebeam}, fixedRandom{value: 15})
	attacker.Ability = abilities.ByID.Serenegrace
	grace = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Icebeam}, fixedRandom{value: 15})
	assert.Empty(t, base.State.Players[1].Team[0].Status)
	assert.Equal(t, moves.StatusFreeze, grace.State.Players[1].Team[0].Status)

	attacker.Ability = abilities.ByID.Sheerforce
	force = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Icebeam}, fixedRandom{value: 15})
	assert.Empty(t, force.State.Players[1].Team[0].Status)
	assert.Greater(t, force.Events[0].Amount, base.Events[0].Amount)
}

// resolveAllySupportDamage returns deterministic damage with an optional active ally ability.
func resolveAllySupportDamage(t *testing.T, ability *abilities.Ability) (damage int) {
	var (
		actor    engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		ally     engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p3", TeamIndex: 0}
		defender engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		state    engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1", "p3"}, ActiveSlots: 2}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Charmander, moves.ByID.Flamethrower, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 150, SpecialDefense: 100, Speed: 100})}},
				{ID: "p3", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 90})}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})}},
			},
		}
		result engine.Resolution
		err    error
	)

	state.Players[1].Team[0].Ability = ability
	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: 1}).Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower, Target: &defender}},
		{PlayerID: "p3", Actor: ally, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &defender}},
		{PlayerID: "p2", Actor: defender, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &actor}},
	}); err != nil {
		t.Fatalf("resolve ally support: %v", err)
	}

	damage = damageByPlayer(result.Events, "p1")
	return
}
