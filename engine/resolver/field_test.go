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

// TestWeatherAndTerrainCanBeActiveTogetherAndExpireTogether checks separate field timers.
func TestWeatherAndTerrainCanBeActiveTogetherAndExpireTogether(t *testing.T) {
	var (
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red"}, {ID: "blue"}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Raindance, 50, 100, engine.StatSpread{Speed: 100})}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Squirtle, moves.ByID.Electricterrain, 50, 100, engine.StatSpread{Speed: 50})}},
			},
		}
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		result         engine.Resolution
		err            error
	)

	result, err = battleResolver.Resolve(state, []engine.PlayerAction{
		{PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Raindance}},
		{PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Electricterrain}},
	})

	assert.NoError(t, err)
	assert.Equal(t, moves.WeatherRain, result.State.Field.Weather.Kind)
	assert.Equal(t, uint8(4), result.State.Field.Weather.Turns)
	assert.Equal(t, moves.TerrainElectric, result.State.Field.Terrain.Kind)
	assert.Equal(t, uint8(4), result.State.Field.Terrain.Turns)
	assert.Equal(t, 50, result.State.Players[0].Team[0].HP)
	assert.Equal(t, 50, result.State.Players[1].Team[0].HP)
}

// TestStartingWeatherAndTerrainAbilitiesRunOnce checks battle initialization for independent field setters.
func TestStartingWeatherAndTerrainAbilitiesRunOnce(t *testing.T) {
	var state engine.StateSnapshot = engine.StateSnapshot{
		Sides: []engine.Side{{ID: "red"}, {ID: "blue"}},
		Players: []engine.Player{
			{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Pelipper, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 100})}},
			{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Rillaboom, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50})}},
		},
	}

	state.Players[0].Team[0].Ability = abilities.ByID.Drizzle
	state.Players[1].Team[0].Ability = abilities.ByID.Grassysurge

	var (
		initialized engine.StateSnapshot
		err         error
	)

	initialized, err = resolver.New(regulation.Champions()).Initialize(state)
	assert.NoError(t, err)
	assert.True(t, initialized.Field.Initialized)
	assert.Equal(t, moves.WeatherRain, initialized.Field.Weather.Kind)
	assert.Equal(t, moves.TerrainGrassy, initialized.Field.Terrain.Kind)
}

// TestBattleViewIncludesStartingAbilityField verifies battle startup applies field setters before choices.
func TestBattleViewIncludesStartingAbilityField(t *testing.T) {
	var (
		config engine.Config = engine.Config{
			Resolver: resolver.New(regulation.Champions()),
			Players: []engine.PlayerConfig{
				{ID: "p1", Team: []engine.PokemonConfig{{Species: species.ByID.Pelipper, Moves: []*moves.Move{moves.ByID.Tackle}, Ability: abilities.ByID.Drizzle, Level: 50}}},
				{ID: "p2", Team: []engine.PokemonConfig{{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50}}},
			},
		}
		battle *engine.Battle
		err    error
	)

	if battle, err = engine.NewBattle(config); !assert.NoError(t, err) {
		return
	}

	var view engine.PlayerView
	view, err = battle.ViewFor("p1")
	assert.NoError(t, err)
	assert.Equal(t, moves.WeatherRain, view.Field.Weather)
}

// TestFieldSettersUsePriorityAndPermanentAbilityLifetime checks primal weather precedence and source expiry.
func TestFieldSettersUsePriorityAndPermanentAbilityLifetime(t *testing.T) {
	var state engine.StateSnapshot = engine.StateSnapshot{
		Sides: []engine.Side{{ID: "red"}, {ID: "blue"}},
		Players: []engine.Player{
			{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{
				mechanicPokemon(species.ByID.Groudon, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 100}),
				mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 90}),
			}},
			{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{mechanicPokemon(species.ByID.Squirtle, moves.ByID.Sunnyday, 100, 100, engine.StatSpread{Speed: 50})}},
		},
	}

	state.Players[0].Team[0].Ability = abilities.ByID.Desolateland

	var (
		battleResolver *resolver.Resolver = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{})
		initialized    engine.StateSnapshot
		err            error
	)

	initialized, err = battleResolver.Initialize(state)
	assert.NoError(t, err)
	assert.Equal(t, moves.WeatherHarshSun, initialized.Field.Weather.Kind)
	assert.Equal(t, 100, initialized.Field.Weather.Priority)
	assert.Equal(t, uint8(0), initialized.Field.Weather.Turns)

	var result engine.Resolution
	result, err = battleResolver.Resolve(initialized, []engine.PlayerAction{{
		PlayerID: "p2", Actor: engine.PokemonTarget{SideID: "blue", PlayerID: "p2", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Sunnyday},
	}})

	assert.NoError(t, err)
	assert.Equal(t, moves.WeatherHarshSun, result.State.Field.Weather.Kind)
	result, err = battleResolver.Resolve(result.State, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1},
	}})

	assert.NoError(t, err)
	assert.Equal(t, moves.WeatherNone, result.State.Field.Weather.Kind)
}

// TestTerrainExtenderAndGrassyResidual verifies item duration and grounded terrain healing.
func TestTerrainExtenderAndGrassyResidual(t *testing.T) {
	var (
		actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Grassyterrain, 50, 100, engine.StatSpread{Speed: 100})
		foe   engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 50, 100, engine.StatSpread{Speed: 50})
	)

	actor.Item = items.ByID.Terrainextender

	var result engine.Resolution = resolveOneMove(t, actor, foe, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Grassyterrain}, fixedRandom{})
	assert.Equal(t, moves.TerrainGrassy, result.State.Field.Terrain.Kind)
	assert.Equal(t, uint8(7), result.State.Field.Terrain.Turns)
	assert.Equal(t, 56, result.State.Players[0].Team[0].HP)
	assert.Equal(t, 56, result.State.Players[1].Team[0].HP)
}

// TestWeatherRocksExtendOnlyTheirMatchingWeather checks held items use the right field timer.
func TestWeatherRocksExtendOnlyTheirMatchingWeather(t *testing.T) {
	type weatherRockCase struct {
		name  string
		item  *items.Item
		turns uint8
	}

	var cases []weatherRockCase = []weatherRockCase{
		{name: "Damp Rock extends rain", item: items.ByID.Damprock, turns: 7},
		{name: "Heat Rock does not extend rain", item: items.ByID.Heatrock, turns: 4},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var actor engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Raindance, 100, 100, engine.StatSpread{Speed: 100})
			actor.Item = testCase.item

			var result engine.Resolution = resolveOneMove(t, actor, mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50}), engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Raindance}, fixedRandom{})
			assert.Equal(t, testCase.turns, result.State.Field.Weather.Turns)
		})
	}
}

// TestWeatherChangesFireDamage checks weather modifiers feed through the shared damage path.
func TestWeatherChangesFireDamage(t *testing.T) {
	var (
		actor    engine.Pokemon       = mechanicPokemon(species.ByID.Charmander, moves.ByID.Ember, 100, 100, engine.StatSpread{SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
		base     engine.Resolution    = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Ember}, fixedRandom{})
		state    engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red"}, {ID: "blue"}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
			},
			Field: engine.FieldState{Weather: engine.WeatherState{Kind: moves.WeatherRain, Turns: 3}, Initialized: true},
		}
		wet engine.Resolution
		err error
	)

	wet, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Ember},
	}})

	assert.NoError(t, err)
	assert.Less(t, wet.Events[0].Amount, base.Events[0].Amount)
}

// TestStrongWindsNeutralizesOnlyTheFlyingWeakness verifies the weather leaves other weaknesses intact.
func TestStrongWindsNeutralizesOnlyTheFlyingWeakness(t *testing.T) {
	var (
		actor    engine.Pokemon       = mechanicPokemon(species.ByID.Rhydon, moves.ByID.Rockslide, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 100})
		defender engine.Pokemon       = mechanicPokemon(species.ByID.Charizard, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
		base     engine.Resolution    = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Rockslide}, fixedRandom{})
		state    engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red"}, {ID: "blue"}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{defender}},
			},
			Field: engine.FieldState{Weather: engine.WeatherState{Kind: moves.WeatherStrongWinds}, Initialized: true},
		}
		windy engine.Resolution
		err   error
	)

	windy, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Rockslide},
	}})

	assert.NoError(t, err)
	assert.Less(t, windy.Events[0].Amount, base.Events[0].Amount)
	assert.Greater(t, windy.Events[0].Amount, base.Events[0].Amount/4)
}

// TestMistyTerrainBlocksMajorStatus checks terrain status immunity for grounded targets.
func TestMistyTerrainBlocksMajorStatus(t *testing.T) {
	var (
		actor engine.Pokemon       = mechanicPokemon(species.ByID.Charmander, moves.ByID.Willowisp, 100, 100, engine.StatSpread{Speed: 100})
		foe   engine.Pokemon       = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 100, 100, engine.StatSpread{Speed: 50})
		state engine.StateSnapshot = engine.StateSnapshot{
			Sides: []engine.Side{{ID: "red"}, {ID: "blue"}},
			Players: []engine.Player{
				{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
				{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
			},
			Field: engine.FieldState{Terrain: engine.TerrainState{Kind: moves.TerrainMisty, Turns: 3}, Initialized: true},
		}
		result engine.Resolution
		err    error
	)

	result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Willowisp},
	}})

	assert.NoError(t, err)
	assert.Empty(t, result.State.Players[1].Team[0].Status)
}

// TestPsychicTerrainBlocksPriorityMovesAgainstGroundedTargets checks the defensive terrain rule.
func TestPsychicTerrainBlocksPriorityMovesAgainstGroundedTargets(t *testing.T) {
	var (
		actor  engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Quickattack, 100, 100, engine.StatSpread{Attack: 100, Defense: 100, Speed: 100})
		foe    engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 100, 100, engine.StatSpread{Defense: 100, Speed: 50})
		state  engine.StateSnapshot
		result engine.Resolution
		err    error
	)

	state.Sides = []engine.Side{{ID: "red"}, {ID: "blue"}}
	state.Players = []engine.Player{
		{ID: "p1", SideID: "red", ActiveIndices: []int{0}, Team: []engine.Pokemon{actor}},
		{ID: "p2", SideID: "blue", ActiveIndices: []int{0}, Team: []engine.Pokemon{foe}},
	}

	state.Field.Terrain = engine.TerrainState{Kind: moves.TerrainPsychic, Turns: 3}
	result, err = resolver.NewWithRandomSource(regulation.Champions(), fixedRandom{}).Resolve(state, []engine.PlayerAction{{
		PlayerID: "p1", Actor: engine.PokemonTarget{SideID: "red", PlayerID: "p1", TeamIndex: 0}, Action: engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Quickattack},
	}})

	assert.NoError(t, err)
	assert.Equal(t, 100, result.State.Players[1].Team[0].HP)
	assert.Equal(t, engine.EventMoveBlocked, result.Events[0].Kind)
}
