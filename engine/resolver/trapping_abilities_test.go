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

// TestTrappingAbilitiesBlockVoluntarySwitching checks Arena Trap, Shadow Tag, and Magnet Pull.
func TestTrappingAbilitiesBlockVoluntarySwitching(t *testing.T) {
	type trappingCase struct {
		name    string
		ability *abilities.Ability
		species *species.Species
	}

	var cases []trappingCase = []trappingCase{
		{name: "arena trap", ability: abilities.ByID.Arenatrap, species: species.ByID.Bulbasaur},
		{name: "shadow tag", ability: abilities.ByID.Shadowtag, species: species.ByID.Bulbasaur},
		{name: "magnet pull", ability: abilities.ByID.Magnetpull, species: species.ByID.Magnemite},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var (
				actor engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
				state engine.StateSnapshot = engine.StateSnapshot{
					Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
					Players: []engine.Player{
						{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(testCase.species, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100}), mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})}},
						{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Diglett, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})}},
					},
				}
				result engine.Resolution
				err    error
			)
			state.Players[1].Team[0].Ability = testCase.ability
			result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{
				{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1}},
				{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
			})
			if !assert.NoError(t, err) {
				return
			}
			assert.Equal(t, 0, result.State.Players[0].ActiveIndices[0])
			if assert.GreaterOrEqual(t, len(result.Events), 2) {
				assert.Equal(t, engine.EventMoveFailed, result.Events[0].Kind)
				assert.Equal(t, engine.EventMoveUsed, result.Events[len(result.Events)-1].Kind)
			}
		})
	}
}

// TestShedshellBypassesAbilityTrapping checks the item exception to opponent traps.
func TestShedshellBypassesAbilityTrapping(t *testing.T) {
	var (
		actor engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1"}, ActiveSlots: 1}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100}), mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Diglett, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})}},
			},
		}
		result engine.Resolution
		err    error
	)

	state.Players[0].Team[0].Item = items.ByID.Shedshell
	state.Players[0].Team[0].Ingrained = true
	state.Players[1].Team[0].Ability = abilities.ByID.Arenatrap
	result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{{PlayerID: "p1", Actor: actor, Action: engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1}}})
	assert.NoError(t, err)
	assert.Equal(t, 1, result.State.Players[0].ActiveIndices[0])
}
