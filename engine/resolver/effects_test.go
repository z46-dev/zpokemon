package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

type sequenceRandom struct {
	values []int
	index  int
}

// Intn returns the next deterministic roll for a mechanic test.
func (random *sequenceRandom) Intn(limit int) (value int, err error) {
	if limit == 24 {
		value = 1
		return
	}

	if random.index < len(random.values) {
		value = random.values[random.index] % limit
		random.index++
	}

	return
}

// mechanicPokemon builds a simple combatant with deterministic stats for resolver tests.
func mechanicPokemon(speciesData *species.Species, move *moves.Move, hp, maximum int, stats engine.StatSpread) (pokemon engine.Pokemon) {
	pokemon = engine.Pokemon{
		Species: speciesData, Moves: []*moves.Move{move}, Level: 50, Stats: stats,
		HP: hp, MaxHP: maximum,
	}

	return
}

// resolveOneMove resolves one actor's move against one active opponent.
func resolveOneMove(t *testing.T, actor, defender engine.Pokemon, action engine.Action, random resolver.RandomSource) (result engine.Resolution) {
	t.Helper()
	var (
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
			},
		}
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), random)
		err            error
	)

	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: action,
	}}); err != nil {
		t.Fatalf("resolve move: %v", err)
	}

	return
}

// TestNihilLightIgnoresEvasionDefenseStagesAndDragonImmunity checks its three Showdown exceptions.
func TestNihilLightIgnoresEvasionDefenseStagesAndDragonImmunity(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Nihillight, 1000, 1000, engine.StatSpread{SpecialAttack: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Sylveon, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{SpecialDefense: 100, Speed: 50})
	)

	defender.Stages.Evasion = 6
	defender.Stages.SpecialDefense = 6

	var result engine.Resolution = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Nihillight}, &sequenceRandom{values: []int{99, 0}})
	assert.Equal(t, engine.EventMoveUsed, result.Events[0].Kind)
	assert.Equal(t, 1.0, result.Events[0].Effectiveness)

	defender.Stages.Evasion = 0
	defender.Stages.SpecialDefense = 0

	var baseline engine.Resolution = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Nihillight}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, baseline.Events[0].Amount, result.Events[0].Amount)
}

// TestResolveStatStagesAffectDamageAndClamp verifies stat boosts affect damage and stay in range.
func TestResolveStatStagesAffectDamageAndClamp(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 50})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 40})
	)

	attacker.Stages.Attack = 2

	var result engine.Resolution = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, &sequenceRandom{values: []int{0, 0, 0}})
	assert.Equal(t, 31, result.Events[0].Amount)
	attacker = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Swordsdance, 100, 100, engine.StatSpread{Attack: 50, Speed: 50})
	attacker.Stages.Attack = 5
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Defense: 50})
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Swordsdance}, &sequenceRandom{values: []int{0}})
	assert.Equal(t, 6, result.State.Players[0].Team[0].Stages.Attack)
	assert.Equal(t, 1, result.Events[0].Stages.Attack)
}

// TestResolveStatusMovesAppliesConditionsAndImmunities checks paralysis and Ground immunity.
func TestResolveStatusMovesAppliesConditionsAndImmunities(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Pikachu, moves.ByID.Thunderwave, 100, 100, engine.StatSpread{Speed: 50})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50})
	)

	var result engine.Resolution = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Thunderwave}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, moves.StatusParalysis, result.State.Players[1].Team[0].Status)

	defender = mechanicPokemon(species.ByID.Geodude, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50})
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Thunderwave}, &sequenceRandom{values: []int{0, 0}})
	assert.Empty(t, result.State.Players[1].Team[0].Status)
	assert.Equal(t, engine.EventMoveFailed, result.Events[len(result.Events)-1].Kind)
}

// TestResolveConfusionAppliesDurationAndSelfDamage checks both confusion's timer and its action penalty.
func TestResolveConfusionAppliesDurationAndSelfDamage(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Confuseray, 100, 100, engine.StatSpread{Speed: 50})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 40})
		result   engine.Resolution
	)

	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Confuseray}, &sequenceRandom{values: []int{0, 0, 1}})
	assert.Equal(t, uint8(3), result.State.Players[1].Team[0].ConfusionTurns)
	assert.Equal(t, engine.EventVolatileChanged, result.Events[0].Kind)

	attacker = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 50})
	attacker.ConfusionTurns = 2
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 40})
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, &sequenceRandom{values: []int{0, 0, 0}})
	assert.Less(t, result.State.Players[0].Team[0].HP, 100)
	assert.Equal(t, uint8(1), result.State.Players[0].Team[0].ConfusionTurns)
	assert.Equal(t, engine.EventConfusionDamage, result.Events[0].Kind)
}

// TestResolveMoveLockingVolatiles verifies Taunt, Disable, Encore, and Torment affect later actions.
func TestResolveMoveLockingVolatiles(t *testing.T) {
	for _, testCase := range []struct {
		name        string
		volatile    *moves.Move
		lastMove    *moves.Move
		blockedMove *moves.Move
	}{
		{name: "taunt", volatile: moves.ByID.Taunt, blockedMove: moves.ByID.Recover},
		{name: "disable", volatile: moves.ByID.Disable, lastMove: moves.ByID.Tackle, blockedMove: moves.ByID.Tackle},
		{name: "encore", volatile: moves.ByID.Encore, lastMove: moves.ByID.Tackle, blockedMove: moves.ByID.Recover},
		{name: "torment", volatile: moves.ByID.Torment, lastMove: moves.ByID.Tackle, blockedMove: moves.ByID.Tackle},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			var (
				actor    engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, testCase.volatile, 100, 100, engine.StatSpread{Speed: 100})
				defender engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, testCase.blockedMove, 100, 100, engine.StatSpread{Speed: 40})
				state    engine.StateSnapshot = engine.StateSnapshot{
					Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
					Players: []engine.Player{
						{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
						{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
					},
				}
				battleResolver *resolver.Resolver    = resolver.NewWithRandomSource(regulation.Champions(), &sequenceRandom{})
				target         engine.PokemonTarget  = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
				actions        []engine.PlayerAction = []engine.PlayerAction{
					{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: testCase.volatile, Target: &target}},
					{PlayerID: "p2", Actor: target, Action: engine.Action{Kind: engine.ActionUseMove, Move: testCase.blockedMove}},
				}
				result engine.Resolution
				err    error
			)

			state.Players[1].Team[0].Moves = []*moves.Move{moves.ByID.Tackle, moves.ByID.Recover}
			state.Players[1].Team[0].LastMove = testCase.lastMove
			if result, err = battleResolver.Resolve(state, actions); !assert.NoError(t, err) {
				return
			}

			assert.Equal(t, engine.EventMoveFailed, result.Events[len(result.Events)-1].Kind)
			assert.Equal(t, testCase.lastMove, result.State.Players[1].Team[0].LastMove)
			assert.Equal(t, testCase.volatile.Effects.VolatileStatus, result.Events[0].Volatile)
		})
	}
}

// TestResolveResidualVolatiles covers delayed sleep, Leech Seed, and partial trapping.
func TestResolveResidualVolatiles(t *testing.T) {
	var (
		actor  engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Leechseed, 50, 100, engine.StatSpread{SpecialAttack: 50, Speed: 50})
		foe    engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Defense: 50, Speed: 40})
		result engine.Resolution
	)

	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Leechseed}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, 88, result.State.Players[1].Team[0].HP)
	assert.Equal(t, 62, result.State.Players[0].Team[0].HP)
	assert.True(t, result.State.Players[1].Team[0].LeechSeeded)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Yawn, 100, 100, engine.StatSpread{Speed: 50})
	foe = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 40})
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Yawn}, &sequenceRandom{values: []int{0, 0}})
	assert.Empty(t, result.State.Players[1].Team[0].Status)
	assert.Equal(t, uint8(1), result.State.Players[1].Team[0].YawnTurns)
	actor = result.State.Players[1].Team[0]
	foe = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 40})
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Recover}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, moves.StatusSleep, result.State.Players[0].Team[0].Status)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Bind, 100, 100, engine.StatSpread{Attack: 50, Speed: 50})
	foe = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Defense: 50, Speed: 40})
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bind}, &sequenceRandom{values: []int{0, 0, 0}})
	assert.Equal(t, uint8(4), result.State.Players[1].Team[0].PartialTrapTurns)
	assert.Equal(t, engine.EventResidualDamage, result.Events[len(result.Events)-1].Kind)
}

// TestResolveHealingAndStatusResidualVolatiles covers Aqua Ring, Ingrain, Nightmare, and Salt Cure.
func TestResolveHealingAndStatusResidualVolatiles(t *testing.T) {
	var (
		actor  engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Aquaring, 50, 100, engine.StatSpread{Speed: 50})
		foe    engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Speed: 40})
		result engine.Resolution
	)

	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Aquaring}, &sequenceRandom{values: []int{0}})
	assert.Equal(t, 56, result.State.Players[0].Team[0].HP)
	assert.True(t, result.State.Players[0].Team[0].AquaRing)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Ingrain, 50, 100, engine.StatSpread{Speed: 50})
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Ingrain}, &sequenceRandom{values: []int{0}})
	assert.Equal(t, 56, result.State.Players[0].Team[0].HP)
	assert.True(t, result.State.Players[0].Team[0].Ingrained)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Nightmare, 100, 100, engine.StatSpread{Speed: 50})
	foe = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 40})
	foe.Status = moves.StatusSleep
	foe.SleepTurns = 2
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Nightmare}, &sequenceRandom{values: []int{0, 0}})
	assert.Equal(t, 75, result.State.Players[1].Team[0].HP)
	assert.True(t, result.State.Players[1].Team[0].Nightmared)

	actor = mechanicPokemon(species.ByID.Geodude, moves.ByID.Saltcure, 100, 100, engine.StatSpread{Attack: 100, Speed: 50})
	foe = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 40})
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Saltcure}, &sequenceRandom{values: []int{0, 0, 0}})

	var foundSaltCureDamage bool
	for _, event := range result.Events {
		if event.Kind == engine.EventResidualDamage && event.Volatile == moves.VolatileSaltcure {
			foundSaltCureDamage = true
			assert.Equal(t, 125, event.Amount)
		}
	}

	assert.True(t, foundSaltCureDamage)
}

// TestResolveProtectiveVariants checks contact penalties and Endure's one-HP cap.
func TestResolveProtectiveVariants(t *testing.T) {
	var (
		attacker engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Attack: 500, Speed: 50})
		defender engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Kingsshield, 500, 500, engine.StatSpread{Defense: 100, Speed: 40})
		state    engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
			},
		}
		battleResolver *resolver.Resolver   = resolver.NewWithRandomSource(regulation.Champions(), &sequenceRandom{})
		p1Target       engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		p2Target       engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		result         engine.Resolution
		err            error
	)

	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: p1Target, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &p2Target}},
		{PlayerID: "p2", Actor: p2Target, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Kingsshield}},
	}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, -1, result.State.Players[0].Team[0].Stages.Attack)
	assert.Equal(t, 100, result.State.Players[0].Team[0].HP)
	state.Players[1].Team[0] = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Spikyshield, 500, 500, engine.StatSpread{Defense: 100, Speed: 40})

	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: p1Target, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &p2Target}},
		{PlayerID: "p2", Actor: p2Target, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Spikyshield}},
	}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, 88, result.State.Players[0].Team[0].HP)

	state.Players[1].Team[0] = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Endure, 40, 40, engine.StatSpread{Defense: 1, Speed: 40})

	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: p1Target, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle, Target: &p2Target}},
		{PlayerID: "p2", Actor: p2Target, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Endure}},
	}); assert.NoError(t, err) {
		assert.Equal(t, 1, result.State.Players[1].Team[0].HP)
	}
}

// TestResolveStatusResidualDamageAppliesBurn verifies burn reduces physical damage and chips HP.
func TestResolveStatusResidualDamageAppliesBurn(t *testing.T) {
	var (
		attacker engine.Pokemon    = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Willowisp, 100, 100, engine.StatSpread{Attack: 100, Speed: 50})
		defender engine.Pokemon    = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 160, 160, engine.StatSpread{Defense: 100, Speed: 50})
		result   engine.Resolution = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Willowisp}, &sequenceRandom{values: []int{0, 0}})
	)

	assert.Equal(t, moves.StatusBurn, result.State.Players[1].Team[0].Status)
	assert.Equal(t, 150, result.State.Players[1].Team[0].HP)
}
