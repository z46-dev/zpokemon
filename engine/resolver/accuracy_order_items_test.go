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

// TestLensItemsImproveAccuracyOnlyInTheirSpecifiedSituations checks accuracy and move-order triggers.
func TestLensItemsImproveAccuracyOnlyInTheirSpecifiedSituations(t *testing.T) {
	var (
		attacker    engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Rockslide, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 10})
		defender    engine.Pokemon       = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 500})
		actorTarget engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		foeTarget   engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		state       engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{attacker}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
			},
		}
		actions []engine.PlayerAction = []engine.PlayerAction{
			{PlayerID: "p1", Actor: actorTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Rockslide}},
			{PlayerID: "p2", Actor: foeTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
		}
		result engine.Resolution
		err    error
	)

	state.Players[0].Team[0].Item = items.ByID.Widelens
	if result, err = resolver.NewWithRandomSource(regulation.Champions(), &sequenceRandom{values: []int{0, 98}}).Resolve(state, actions[:1]); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, engine.EventMoveUsed, result.Events[0].Kind)
	state.Players[0].Team[0].Item = items.ByID.Zoomlens
	if result, err = resolver.NewWithRandomSource(regulation.Champions(), &sequenceRandom{values: []int{0, 0, 0, 98}}).Resolve(state, actions); !assert.NoError(t, err) {
		return
	}

	assert.Equal(t, "p1", result.Events[1].PlayerID)
	assert.Equal(t, engine.EventMoveUsed, result.Events[1].Kind)
}

// TestAccuracyAbilitiesApplyCompoundEyesHustleAndNoGuard checks the main accuracy modifiers.
func TestAccuracyAbilitiesApplyCompoundEyesHustleAndNoGuard(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Fireblast, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 150, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Fireblast}, fixedRandom{value: 99})
	assert.Equal(t, engine.EventMoveMissed, result.Events[0].Kind)

	attacker.Ability = abilities.ByID.Compoundeyes
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Fireblast}, fixedRandom{value: 99})
	assert.Equal(t, engine.EventMoveUsed, result.Events[0].Kind)

	attacker.Ability = abilities.ByID.Noguard
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Fireblast}, fixedRandom{value: 99})
	assert.Equal(t, engine.EventMoveUsed, result.Events[0].Kind)

	attacker = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 150, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
	attacker.Ability = abilities.ByID.Hustle
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 99})
	assert.Equal(t, engine.EventMoveMissed, result.Events[0].Kind)
}

// TestRazorFangAndKingsRockCanFlinchOnlyBeforeTheTargetActs covers the shared chance item effect.
func TestRazorFangAndKingsRockCanFlinchOnlyBeforeTheTargetActs(t *testing.T) {
	var (
		actor  engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 500})
		foe    engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 10})
		result engine.Resolution
	)

	actor.Item = items.ByID.Kingsrock
	result = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Equal(t, engine.EventVolatileChanged, result.Events[len(result.Events)-1].Kind)
	assert.Equal(t, moves.VolatileFlinch, result.Events[len(result.Events)-1].Volatile)
}
