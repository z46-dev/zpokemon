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

// TestTypeAndGenderDamageAbilities checks Rock, slicing, and Rivalry modifiers.
func TestTypeAndGenderDamageAbilities(t *testing.T) {
	var (
		actor    engine.Pokemon    = mechanicPokemon(species.ByID.Charmander, moves.ByID.Rockslide, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
		defender engine.Pokemon    = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		base     engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Rockslide}, fixedRandom{value: 1})
	)

	actor.Ability = abilities.ByID.Rockypayload

	var boosted engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Rockslide}, fixedRandom{value: 1})
	assert.Greater(t, damageByPlayer(boosted.Events, "p1"), damageByPlayer(base.Events, "p1"))

	actor = mechanicPokemon(species.ByID.Charmander, moves.ByID.Slash, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	base = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Slash}, fixedRandom{value: 1})
	actor.Ability = abilities.ByID.Sharpness
	boosted = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Slash}, fixedRandom{value: 1})
	assert.Greater(t, damageByPlayer(boosted.Events, "p1"), damageByPlayer(base.Events, "p1"))

	actor = mechanicPokemon(species.ByID.Charmander, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	actor.Gender, defender.Gender = engine.GenderMale, engine.GenderMale
	base = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 1})
	actor.Ability = abilities.ByID.Rivalry
	boosted = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 1})
	assert.Greater(t, damageByPlayer(boosted.Events, "p1"), damageByPlayer(base.Events, "p1"))
	defender.Gender = engine.GenderFemale

	var weakened engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 1})
	assert.Less(t, damageByPlayer(weakened.Events, "p1"), damageByPlayer(base.Events, "p1"))
}

// TestFieldAndTeamDamageAbilitiesChecksSharedBattleContext covers weather, terrain, ally, and fainted-team modifiers.
func TestFieldAndTeamDamageAbilitiesChecksSharedBattleContext(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Rockslide, 500, 500, engine.StatSpread{Attack: 150, SpecialAttack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 50})
		base     int            = resolveContextDamage(t, attacker, defender, moves.ByID.Rockslide, nil, 0, engine.FieldState{})
	)

	attacker.Ability = abilities.ByID.Sandforce

	var boosted int = resolveContextDamage(t, attacker, defender, moves.ByID.Rockslide, nil, 0, engine.FieldState{Weather: engine.WeatherState{Kind: moves.WeatherSandstorm}})
	assert.Greater(t, boosted, base)

	attacker.Ability = abilities.ByID.Plus
	base = resolveContextDamage(t, attacker, defender, moves.ByID.Rockslide, nil, 0, engine.FieldState{})
	boosted = resolveContextDamage(t, attacker, defender, moves.ByID.Rockslide, abilities.ByID.Minus, 0, engine.FieldState{})
	assert.Greater(t, boosted, base)

	attacker.Ability = abilities.ByID.Supremeoverlord
	base = resolveContextDamage(t, attacker, defender, moves.ByID.Rockslide, nil, 0, engine.FieldState{})
	boosted = resolveContextDamage(t, attacker, defender, moves.ByID.Rockslide, nil, 3, engine.FieldState{})
	assert.Greater(t, boosted, base)
}

// TestDefensiveFieldAbilitiesBoostTheirMatchingDefense checks status and terrain-specific defenses.
func TestDefensiveFieldAbilitiesBoostTheirMatchingDefense(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Flamethrower, 500, 500, engine.StatSpread{SpecialAttack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
		base     int            = resolveContextDamage(t, attacker, defender, moves.ByID.Flamethrower, nil, 0, engine.FieldState{})
	)

	defender.Status = moves.StatusBurn
	base = resolveContextDamage(t, attacker, defender, moves.ByID.Flamethrower, nil, 0, engine.FieldState{})
	defender.Ability = abilities.ByID.Marvelscale

	var reduced int = resolveContextDamage(t, attacker, defender, moves.ByID.Flamethrower, nil, 0, engine.FieldState{})
	assert.Less(t, reduced, base)

	defender.Status = ""
	defender.Ability = abilities.ByID.Grasspelt
	base = resolveContextDamage(t, attacker, defender, moves.ByID.Flamethrower, nil, 0, engine.FieldState{})
	reduced = resolveContextDamage(t, attacker, defender, moves.ByID.Flamethrower, nil, 0, engine.FieldState{Terrain: engine.TerrainState{Kind: moves.TerrainGrassy}})
	assert.Less(t, reduced, base)
}

// resolveContextDamage returns deterministic move damage under an optional team and field context.
func resolveContextDamage(t *testing.T, actor, defender engine.Pokemon, move *moves.Move, allyAbility *abilities.Ability, faintedTeammates int, field engine.FieldState) (damage int) {
	var (
		actorTarget    engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}
		allyTarget     engine.PokemonTarget = engine.PokemonTarget{SideID: "red", PlayerID: "p3", TeamIndex: 0}
		defenderTarget engine.PokemonTarget = engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}
		team           []engine.Pokemon     = []engine.Pokemon{actor}
		ally           engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Speed: 90})
		foe            engine.Pokemon       = defender
	)

	ally.Ability = allyAbility
	for index := 0; index < faintedTeammates; index++ {
		team = append(team, engine.Pokemon{Species: species.ByID.Bulbasaur, HP: 0, MaxHP: 500})
	}

	var (
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red", PlayerIDs: []string{"p1", "p3"}, ActiveSlots: 2}, {ID: "blue", PlayerIDs: []string{"p2"}, ActiveSlots: 1}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: team},
				{ID: "p3", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{ally}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
			Field: field,
		}
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{value: 1})
		result         engine.Resolution
		err            error
	)

	if result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: actorTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: move, Target: &defenderTarget}},
		{PlayerID: "p3", Actor: allyTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Swordsdance}},
		{PlayerID: "p2", Actor: defenderTarget, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Swordsdance}},
	}); err != nil {
		t.Fatalf("resolve context damage: %v", err)
	}

	damage = damageByPlayer(result.Events, "p1")
	return
}
