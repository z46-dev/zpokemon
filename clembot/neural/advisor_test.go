package neural

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/clembot/network"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

// TestAdvisorRanksOnlyProvidedCandidates verifies model scoring preserves action payloads.
func TestAdvisorRanksOnlyProvidedCandidates(t *testing.T) {
	var (
		model   *network.Model
		advisor *Advisor
		err     error
	)

	if model, err = network.New(network.Config{Inputs: 1, Outputs: 1, Activation: network.ActivationTanh}); !assert.NoError(t, err) {
		return
	}

	assert.NoError(t, model.SetLayerWeights(0, []float64{1}, []float64{0}))
	if advisor, err = NewAdvisor(model, FeatureEncoderFunc(func(_ clembot.Decision, action engine.Action) (features []float64, err error) {
		if action.Move == nil {
			err = assert.AnError
			return
		}

		features = []float64{float64(action.Move.BasePower) / 100}
		return
	})); !assert.NoError(t, err) {
		return
	}

	var (
		lowPower  engine.Action    = engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}
		highPower engine.Action    = engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Hyperbeam}
		decision  clembot.Decision = clembot.Decision{Candidates: []engine.Action{lowPower, highPower}}
		ranked    []clembot.Suggestion
	)

	if ranked, err = advisor.Rank(context.Background(), decision); !assert.NoError(t, err) {
		return
	}

	assert.Len(t, ranked, 2)
	assert.Same(t, highPower.Move, ranked[0].Action.Move)
	assert.Same(t, lowPower.Move, ranked[1].Action.Move)
	assert.Greater(t, ranked[0].Score, ranked[1].Score)
}

// TestAdvisorReturnsContextCancellationWithoutPartialSuggestions checks cancellation behavior.
func TestAdvisorReturnsContextCancellationWithoutPartialSuggestions(t *testing.T) {
	var (
		model   *network.Model
		advisor *Advisor
		ctx     context.Context
		cancel  context.CancelFunc
		err     error
	)

	if model, err = network.New(network.Config{Inputs: 1, Outputs: 1, Activation: network.ActivationTanh}); !assert.NoError(t, err) {
		return
	}

	if advisor, err = NewAdvisor(model, FeatureEncoderFunc(func(clembot.Decision, engine.Action) (features []float64, err error) {
		features = []float64{0}
		return
	})); !assert.NoError(t, err) {
		return
	}

	ctx, cancel = context.WithCancel(context.Background())
	cancel()

	var suggestions []clembot.Suggestion
	suggestions, err = advisor.Rank(ctx, clembot.Decision{Candidates: []engine.Action{{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}}})
	assert.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, suggestions)
}

// TestBattleEncoderUsesTypedFeaturesAndIgnoresSpeciesNamesAndHiddenMoves checks the default schema.
func TestBattleEncoderUsesTypedFeaturesAndIgnoresSpeciesNamesAndHiddenMoves(t *testing.T) {
	var (
		ownSpecies *species.Species = species.ByID.Meowscarada
		foeSpecies *species.Species = species.ByID.Charizard
		actor      engine.Pokemon   = engine.Pokemon{
			Species: ownSpecies, Types: ownSpecies.Types, Moves: []*moves.Move{moves.ByID.Flamethrower, moves.ByID.Knockoff},
			Level: 50, Stats: engine.StatSpread{HP: 150, Attack: 180, Defense: 100, SpecialAttack: 100, SpecialDefense: 110, Speed: 190}, HP: 120, MaxHP: 150,
		}
		decision clembot.Decision = clembot.Decision{
			View: engine.PlayerView{
				Player:    engine.ParticipantView{ID: "one", Team: []engine.PokemonView{{Species: ownSpecies, Level: 50, Health: engine.HealthReading{Value: 120, Maximum: 150, Unit: engine.HealthPoints}, Active: true}}},
				Opponents: []engine.ParticipantView{{ID: "two", Team: []engine.PokemonView{{Species: foeSpecies, Level: 50, Health: engine.HealthReading{Value: 64, Maximum: 100, Unit: engine.HealthPercentage}, Active: true}}}},
				Field:     engine.FieldView{Weather: moves.WeatherRain, Terrain: moves.TerrainElectric},
			},
			Request: engine.ActionRequest{Actor: engine.PokemonTarget{SideID: "one", PlayerID: "one", TeamIndex: 0}, Active: actor, Options: []engine.MoveOption{{Move: moves.ByID.Flamethrower, PP: engine.MovePP{Current: 8, Maximum: 12}}}},
		}
		action   engine.Action = engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}
		features []float64
		err      error
	)

	if features, err = (BattleEncoder{}).Encode(decision, action); !assert.NoError(t, err) {
		return
	}

	assert.Len(t, features, BattleFeatureCount)
	assert.Len(t, BattleFeatureNames(), BattleFeatureCount)
	assert.Equal(t, 1.0, features[77+typeIndex(types.Fire)])
	assert.Equal(t, 1.0, features[0])

	var (
		renamedOwn species.Species = *ownSpecies
		renamedFoe species.Species = *foeSpecies
	)

	renamedOwn.Name, renamedFoe.Name = "unseen-name-a", "unseen-name-b"
	decision.Request.Active.Species = &renamedOwn
	decision.View.Player.Team[0].Species = &renamedOwn
	decision.View.Opponents[0].Team[0].Species = &renamedFoe
	decision.View.Opponents[0].Team[0].Moves = []*moves.Move{moves.ByID.Hyperbeam}

	var changed []float64
	changed, err = (BattleEncoder{}).Encode(decision, action)
	assert.NoError(t, err)
	assert.Equal(t, features, changed)
}

// TestDefaultBattleModelCanRankEncodedSuggestions exercises the built-in model and feature schema.
func TestDefaultBattleModelCanRankEncodedSuggestions(t *testing.T) {
	var (
		model       *network.Model
		unversioned *network.Model
		advisor     *Advisor
		decision    clembot.Decision = clembot.Decision{
			Request:    engine.ActionRequest{Active: engine.Pokemon{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Tackle}, HP: 100, MaxHP: 100}},
			View:       engine.PlayerView{Player: engine.ParticipantView{Team: []engine.PokemonView{{Species: species.ByID.Bulbasaur, Active: true, Health: engine.HealthReading{Value: 100, Maximum: 100, Unit: engine.HealthPoints}}}}},
			Candidates: []engine.Action{{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}},
		}
		suggestions []clembot.Suggestion
		err         error
	)

	if model, err = NewBattleModel(17); !assert.NoError(t, err) {
		return
	}

	if unversioned, err = network.New(network.Config{Inputs: BattleFeatureCount, Outputs: 1, Activation: network.ActivationTanh}); !assert.NoError(t, err) {
		return
	}

	_, err = NewBattleAdvisor(unversioned)
	assert.Error(t, err)
	if advisor, err = NewBattleAdvisor(model); !assert.NoError(t, err) {
		return
	}

	if suggestions, err = advisor.Rank(context.Background(), decision); !assert.NoError(t, err) {
		return
	}

	assert.Len(t, suggestions, 1)
	assert.Same(t, moves.ByID.Tackle, suggestions[0].Action.Move)
}

// typeIndex returns the schema position for one canonical dex type.
func typeIndex(wanted types.Type) (index int) {
	for current, element := range types.All() {
		if element == wanted {
			index = current
			return
		}
	}

	return
}
