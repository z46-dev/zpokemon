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

// TestResolveAttractUsesConfiguredGenderAndCanStopTheTargetAction checks infatuation's gender rule and action block.
func TestResolveAttractUsesConfiguredGenderAndCanStopTheTargetAction(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Clefairy, moves.ByID.Attract, 100, 100, engine.StatSpread{Speed: 60})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50})
		state    engine.StateSnapshot
		result   engine.Resolution
		err      error
	)

	attacker.Gender = engine.GenderMale
	defender.Gender = engine.GenderFemale
	state = mechanicState(attacker, defender)
	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Attract}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
	}); !assert.NoError(t, err) {
		return
	}

	assert.True(t, result.State.Players[1].Team[0].Volatile.Attracted)
	assert.Equal(t, 100, result.State.Players[1].Team[0].HP)
}

// TestResolveGhostCursePaysHalfMaxHPAndDamagesItsTargetAtResidual checks both sides of the ghost Curse mechanic.
func TestResolveGhostCursePaysHalfMaxHPAndDamagesItsTargetAtResidual(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Gastly, moves.ByID.Curse, 600, 1000, engine.StatSpread{Speed: 60})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Speed: 50})
		result   engine.Resolution
		err      error
	)

	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(mechanicState(attacker, defender), []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Curse},
	}}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, 100, result.State.Players[0].Team[0].HP)
	assert.Equal(t, 750, result.State.Players[1].Team[0].HP)
}

// TestResolveBideStoresDamageAndReturnsItTwice checks both charge turns and the eventual release.
func TestResolveBideStoresDamageAndReturnsItTwice(t *testing.T) {
	var (
		attacker       engine.Pokemon       = mechanicPokemon(species.ByID.Snorlax, moves.ByID.Bide, 1000, 1000, engine.StatSpread{Defense: 100, Speed: 60})
		defender       engine.Pokemon       = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Attack: 100, Speed: 50})
		state          engine.StateSnapshot = mechanicState(attacker, defender)
		battleResolver *resolver.Resolver   = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		bideActor      engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		foeActor       engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		result         engine.Resolution
		err            error
	)

	for turn := 0; turn < 2; turn++ {
		if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
			{PlayerID: "p1", Actor: bideActor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bide}},
			{PlayerID: "p2", Actor: foeActor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &bideActor}},
		}); !assert.NoError(t, err) {
			return
		}

		state = result.State
	}

	var hpBeforeRelease int = state.Players[1].Team[0].HP
	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: bideActor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bide},
	}}); !assert.NoError(t, err) {
		return
	}

	assert.Less(t, result.State.Players[1].Team[0].HP, hpBeforeRelease)
	assert.Equal(t, moves.ByID.Bide, result.Events[0].Move)
	assert.Greater(t, result.Events[0].Amount, 0)
}

// TestResolveUproarPreventsSleepAcrossActiveCombatants verifies field-wide sleep immunity.
func TestResolveUproarPreventsSleepAcrossActiveCombatants(t *testing.T) {
	var (
		attacker engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Sleeppowder, 100, 100, engine.StatSpread{Speed: 60})
		defender engine.Pokemon       = mechanicPokemon(species.ByID.Snorlax, moves.ByID.Uproar, 100, 100, engine.StatSpread{SpecialAttack: 100, Speed: 50})
		state    engine.StateSnapshot = mechanicState(attacker, defender)
		result   engine.Resolution
		err      error
	)

	state.Players[1].Team[0].Volatile.UproarTurns = 2
	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Sleeppowder, Target: &engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}},
	}}); !assert.NoError(t, err) {
		return
	}

	assert.Empty(t, result.State.Players[1].Team[0].Status)
}

// TestResolveUproarLockExpiresAfterThreeTurns ensures repeating its forced move does not refresh the timer.
func TestResolveUproarLockExpiresAfterThreeTurns(t *testing.T) {
	var (
		actor          engine.Pokemon       = mechanicPokemon(species.ByID.Snorlax, moves.ByID.Uproar, 1000, 1000, engine.StatSpread{Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 60})
		defender       engine.Pokemon       = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Attack: 100, Defense: 100, SpecialDefense: 100, Speed: 40})
		state          engine.StateSnapshot = mechanicState(actor, defender)
		battleResolver *resolver.Resolver   = resolver.NewWithRandomSource(regulation.Champions(), &sequenceRandom{})
		actorRef       engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		defenderRef    engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		result         engine.Resolution
		err            error
	)

	for turn := 0; turn < 3; turn++ {
		if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
			{PlayerID: "p1", Actor: actorRef, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Uproar}},
			{PlayerID: "p2", Actor: defenderRef, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &actorRef}},
		}); !assert.NoError(t, err) {
			return
		}

		state = result.State
	}

	assert.Zero(t, result.State.Players[0].Team[0].Volatile.UproarTurns)
	assert.Nil(t, result.State.Players[0].Team[0].Volatile.LockedMove)
}

// TestResolveGastroAcidStoresAbilitySuppressionUntilSwitch verifies the volatile state is retained.
func TestResolveGastroAcidStoresAbilitySuppressionUntilSwitch(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Gastroacid, 100, 100, engine.StatSpread{Speed: 60})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Snorlax, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Thickfat
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Gastroacid, Target: &engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}}, &sequenceRandom{values: []int{0}})
	assert.True(t, result.State.Players[1].Team[0].Volatile.GastroAcid)
}

// TestResolvePowderRespectsOvercoatImmunity verifies a powder volatile cannot affect an Overcoat target.
func TestResolvePowderRespectsOvercoatImmunity(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Powder, 100, 100, engine.StatSpread{Speed: 60})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Snorlax, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50})
	)

	defender.Ability = abilities.ByID.Overcoat
	var result engine.Resolution = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Powder, Target: &engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}}, &sequenceRandom{values: []int{0}})
	assert.False(t, result.State.Players[1].Team[0].Volatile.Powdered)

	defender.Volatile.GastroAcid = true
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Powder, Target: &engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}}, &sequenceRandom{values: []int{0}})
	assert.True(t, result.State.Players[1].Team[0].Volatile.Powdered)
	defender = result.State.Players[1].Team[0]
	defender.Volatile.GastroAcid = false

	attacker = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Spore, 100, 100, engine.StatSpread{Speed: 60})
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Spore, Target: &engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}}, &sequenceRandom{values: []int{0}})
	assert.Empty(t, result.State.Players[1].Team[0].Status)
}

// TestResolveSparklingAriaCuresBurnedTargetsButNotItsUser verifies the move's target-scoped volatile effect.
func TestResolveSparklingAriaCuresBurnedTargetsButNotItsUser(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Primarina, moves.ByID.Sparklingaria, 500, 500, engine.StatSpread{SpecialAttack: 100, Speed: 60})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Snorlax, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
	)

	attacker.Status = moves.StatusBurn
	defender.Status = moves.StatusBurn
	var result engine.Resolution = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Sparklingaria}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, moves.StatusBurn, result.State.Players[0].Team[0].Status)
	assert.Empty(t, result.State.Players[1].Team[0].Status)
}

// TestResolveRageLocksEndsInConfusion checks the lock's natural expiry behavior.
func TestResolveRageLocksEndsInConfusion(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Gyarados, moves.ByID.Outrage, 500, 500, engine.StatSpread{Attack: 120, Speed: 60})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Snorlax, moves.ByID.Tackle, 2000, 2000, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution
	)

	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Outrage}, &sequenceRandom{values: []int{0, 0, 0}})
	assert.Equal(t, uint8(1), result.State.Players[0].Team[0].Volatile.LockedTurns)
	result = resolveOneMove(t, result.State.Players[0].Team[0], result.State.Players[1].Team[0], engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Outrage}, &sequenceRandom{values: []int{0, 0}})
	assert.Greater(t, result.State.Players[0].Team[0].ConfusionTurns, uint8(0))
}

// TestResolveSpotlightRedirectsToItsSelectedAlly verifies redirect targeting in multi-active formats.
func TestResolveSpotlightRedirectsToItsSelectedAlly(t *testing.T) {
	var (
		spotlightUser engine.Pokemon       = mechanicPokemon(species.ByID.Clefable, moves.ByID.Spotlight, 500, 500, engine.StatSpread{Speed: 100})
		spotlightAlly engine.Pokemon       = mechanicPokemon(species.ByID.Snorlax, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, Speed: 50})
		attacker      engine.Pokemon       = mechanicPokemon(species.ByID.Gyarados, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, Speed: 40})
		state         engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1", "p3"}, ActiveSlots: 2}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{spotlightUser}},
				{ID: "p3", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{spotlightAlly}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
			},
		}
		allyTarget     engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p3", TeamIndex: 0}
		userTarget     engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		foeTarget      engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		battleResolver *resolver.Resolver   = resolver.NewWithRandomSource(regulation.Champions(), &sequenceRandom{values: []int{0, 0}})
		result         engine.Resolution
		err            error
	)

	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: userTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Spotlight, Target: &allyTarget}},
		{PlayerID: "p3", Actor: allyTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &foeTarget}},
		{PlayerID: "p2", Actor: foeTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &userTarget}},
	}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, 500, result.State.Players[0].Team[0].HP)
	assert.Less(t, result.State.Players[1].Team[0].HP, 500)
}

// TestResolveRoostTemporarilyRemovesFlyingAndMinimizeBoostsFlaggedDamage checks two connected damage modifiers.
func TestResolveRoostTemporarilyRemovesFlyingAndMinimizeBoostsFlaggedDamage(t *testing.T) {
	var (
		roostUser engine.Pokemon       = mechanicPokemon(species.ByID.Charizard, moves.ByID.Roost, 500, 1000, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 100})
		attacker  engine.Pokemon       = mechanicPokemon(species.ByID.Rhydon, moves.ByID.Earthquake, 1000, 1000, engine.StatSpread{Attack: 100, Speed: 50})
		state     engine.StateSnapshot = mechanicState(roostUser, attacker)
		result    engine.Resolution
		err       error
	)

	if result, err = resolver.NewWithRandomSource(regulation.Champions(), &sequenceRandom{}).Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Roost}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Earthquake}},
	}); !assert.NoError(t, err) {
		return
	}

	assert.Less(t, result.State.Players[0].Team[0].HP, 1000)

	var (
		baseTarget engine.Pokemon    = mechanicPokemon(species.ByID.Snorlax, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Defense: 100, Speed: 40})
		baseResult engine.Resolution = resolveOneMove(t, mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Stomp, 1000, 1000, engine.StatSpread{Attack: 100, Speed: 60}), baseTarget, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Stomp}, &sequenceRandom{values: []int{0, 0}})
	)

	baseTarget.Volatile.Minimized = true
	var minimizedResult engine.Resolution = resolveOneMove(t, mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Stomp, 1000, 1000, engine.StatSpread{Attack: 100, Speed: 60}), baseTarget, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Stomp}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, baseResult.Events[0].Amount*2, minimizedResult.Events[0].Amount)
}

// mechanicState builds a one-on-one state for focused effect tests.
func mechanicState(attacker, defender engine.Pokemon) (state engine.StateSnapshot) {
	state = engine.StateSnapshot{
		Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
		Players: []engine.Player{
			{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
			{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
		},
	}

	return
}
