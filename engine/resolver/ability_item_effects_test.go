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

// TestResolveIntimidateAppliesOnSwitchIn checks an entry ability runs after a switch.
func TestResolveIntimidateAppliesOnSwitchIn(t *testing.T) {
	var (
		actor  engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		state  engine.StateSnapshot
		result engine.Resolution
		err    error
	)

	state.Sides = []engine.Side{{ID: "red"}, {ID: "blue"}}
	state.Players = []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{
			{Species: species.ByID.Bulbasaur, HP: 50, MaxHP: 50},
			{Species: species.ByID.Bulbasaur, Ability: abilities.ByID.Intimidate, HP: 50, MaxHP: 50},
		}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Squirtle, HP: 50, MaxHP: 50}}},
	}

	result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1}},
	})

	assert.NoError(t, err)
	assert.Equal(t, -1, result.State.Players[1].Team[0].Stages.Attack)
	assert.Equal(t, engine.EventPokemonSwitched, result.Events[0].Kind)
	assert.Equal(t, engine.EventStatStagesChanged, result.Events[1].Kind)
}

// TestBerserkGeneRaisesAttackAndConfusesItsHolderOnEntry checks the legacy held-item effect.
func TestBerserkGeneRaisesAttackAndConfusesItsHolderOnEntry(t *testing.T) {
	var (
		state  engine.StateSnapshot
		result engine.Resolution
		err    error
	)

	state.Sides = []engine.Side{{ID: "red"}, {ID: "blue"}}
	state.Players = []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{
			{Species: species.ByID.Bulbasaur, HP: 50, MaxHP: 50},
			{Species: species.ByID.Squirtle, Item: items.ByID.Berserkgene, HP: 50, MaxHP: 50},
		}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Charmander, HP: 50, MaxHP: 50}}},
	}

	result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1},
	}})
	if !assert.NoError(t, err) {
		return
	}

	var holder engine.Pokemon = result.State.Players[0].Team[1]
	assert.Equal(t, 2, holder.Stages.Attack)
	assert.GreaterOrEqual(t, holder.ConfusionTurns, uint8(250))
	assert.Nil(t, holder.Item)
	assert.Contains(t, result.Events, engine.Event{Kind: engine.EventItemConsumed, Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 1}, Target: &engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 1}, Item: items.ByID.Berserkgene})
}

// TestAdrenalineOrbTriggersFromIntimidate checks its stat-drop interaction.
func TestAdrenalineOrbTriggersFromIntimidate(t *testing.T) {
	var (
		state  engine.StateSnapshot
		result engine.Resolution
		err    error
	)

	state.Sides = []engine.Side{{ID: "red"}, {ID: "blue"}}
	state.Players = []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{
			{Species: species.ByID.Bulbasaur, HP: 50, MaxHP: 50},
			{Species: species.ByID.Bulbasaur, Ability: abilities.ByID.Intimidate, HP: 50, MaxHP: 50},
		}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Squirtle, Item: items.ByID.Adrenalineorb, HP: 50, MaxHP: 50}}},
	}

	if result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1}},
	}); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, 1, result.State.Players[1].Team[0].Stages.Speed)
	assert.Nil(t, result.State.Players[1].Team[0].Item)
}

// TestResolveLevitateBlocksGroundMoves checks its immunity and Gastro Acid suppression.
func TestResolveLevitateBlocksGroundMoves(t *testing.T) {
	var (
		actor   engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		target  engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		state   engine.StateSnapshot
		result  engine.Resolution
		blocked int
		err     error
	)

	state.Sides = []engine.Side{{ID: "red"}, {ID: "blue"}}
	state.Players = []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Bulbasaur, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100}, HP: 100, MaxHP: 100}}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{{Species: species.ByID.Squirtle, Ability: abilities.ByID.Levitate, Level: 50, Stats: engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50}, HP: 100, MaxHP: 100}}},
	}

	result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Earthquake, Target: &target}},
	})

	assert.NoError(t, err)
	assert.Equal(t, 100, result.State.Players[1].Team[0].HP)

	state.Players[1].Team[0].Volatile.GastroAcid = true
	result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Earthquake, Target: &target}},
	})

	assert.NoError(t, err)
	blocked = result.State.Players[1].Team[0].HP
	assert.Less(t, blocked, 100)
}

// TestBulletproofBlocksProjectileMoves checks the shared move-flag immunity path.
func TestBulletproofBlocksProjectileMoves(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Sludgebomb, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 250, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Bulletproof
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Sludgebomb}, fixedRandom{})
	assert.Equal(t, 500, result.State.Players[1].Team[0].HP)
	assert.Equal(t, engine.EventMoveImmune, result.Events[0].Kind)
}

// TestDampBlocksSelfDestructingMoves checks the shared global active ability path.
func TestDampBlocksSelfDestructingMoves(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Explosion, 500, 500, engine.StatSpread{Attack: 250, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Ability = abilities.ByID.Damp
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Explosion}, fixedRandom{})
	assert.Equal(t, 500, result.State.Players[1].Team[0].HP)
	assert.Equal(t, 500, result.State.Players[0].Team[0].HP)
	assert.Equal(t, engine.EventMoveBlocked, result.Events[0].Kind)
}

// TestResolveLeftoversRecoversAndEmbargoSuppresses checks residual item timing and suppression.
func TestResolveLeftoversRecoversAndEmbargoSuppresses(t *testing.T) {
	var (
		state  engine.StateSnapshot
		result engine.Resolution
		err    error
	)

	state.Sides = []engine.Side{{ID: "red"}}
	state.Players = []engine.Player{{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{{
		Species: species.ByID.Bulbasaur, Item: items.ByID.Leftovers, HP: 50, MaxHP: 100,
	}}}}

	result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, nil)
	assert.NoError(t, err)
	assert.Equal(t, 56, result.State.Players[0].Team[0].HP)
	assert.Equal(t, engine.EventHealed, result.Events[0].Kind)

	state.Players[0].Team[0].Volatile.EmbargoTurns = 2
	state.Players[0].Team[0].HP = 50
	result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, nil)
	assert.NoError(t, err)
	assert.Equal(t, 50, result.State.Players[0].Team[0].HP)
	assert.Empty(t, result.Events)
}
