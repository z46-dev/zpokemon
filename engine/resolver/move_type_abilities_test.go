package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
	"github.com/z46-dev/zpokemon/engine/resolver"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestTypeConversionAbilitiesChangeDamageTypeAndPower checks the shared -ate conversion path.
func TestTypeConversionAbilitiesChangeDamageTypeAndPower(t *testing.T) {
	var (
		attacker  engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 250, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender  engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Attack: 100, Defense: 30, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		base      engine.Resolution
		converted engine.Resolution
	)

	base = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 1})
	attacker.Ability = abilities.ByID.Aerilate
	converted = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 1})
	assert.Equal(t, moves.ByID.Tackle.Type, base.Events[0].Move.Type)
	assert.Equal(t, "Flying", string(converted.Events[0].Move.Type))
	assert.Greater(t, converted.Events[0].Amount, base.Events[0].Amount)
}

// TestProteanChangesBattleTypingAndResetsOnSwitch checks temporary type state across switching.
func TestProteanChangesBattleTypingAndResetsOnSwitch(t *testing.T) {
	var (
		actor  engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		bench  engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		foe    engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		active engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		state  engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor, bench}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
		}
		battleResolver *resolver.Resolver = resolver.NewSeeded(regulation.Champions(), 1)
		result         engine.Resolution
		err            error
	)

	state.Players[0].Team[0].Ability = abilities.ByID.Protean
	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: active, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}}}); err != nil {
		t.Fatalf("resolve Protean move: %v", err)
	}

	assert.Equal(t, []types.Type{types.Normal}, result.State.Players[0].Team[0].Types)
	assert.True(t, result.State.Players[0].Team[0].ProteanUsed)

	result, err = battleResolver.Resolve(result.State, []engine.PlayerAction{{PlayerID: "p1", Actor: active, Action: engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1}}})
	assert.NoError(t, err)
	assert.Equal(t, []types.Type{types.Grass, types.Poison}, result.State.Players[0].Team[0].Types)
	assert.False(t, result.State.Players[0].Team[0].ProteanUsed)
}
