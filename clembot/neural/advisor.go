// Package neural adapts a pure-Go network to the clembot advice interface.
package neural

import (
	"context"
	"fmt"
	"sort"

	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/clembot/network"
	"github.com/z46-dev/zpokemon/engine"
)

// FeatureEncoder converts one state/action pair into a stable numeric feature vector.
type FeatureEncoder interface {
	Encode(clembot.Decision, engine.Action) (features []float64, err error)
}

// FeatureEncoderFunc adapts a function into a FeatureEncoder.
type FeatureEncoderFunc func(clembot.Decision, engine.Action) (features []float64, err error)

// Encode creates features for one state/action pair.
func (encoder FeatureEncoderFunc) Encode(decision clembot.Decision, action engine.Action) (features []float64, err error) {
	features, err = encoder(decision, action)
	return
}

// Advisor scores caller-validated candidate actions with a one-output model.
type Advisor struct {
	model   *network.Model
	encoder FeatureEncoder
}

// NewBattleAdvisor binds the stable default battle feature schema to a one-score model.
func NewBattleAdvisor(model *network.Model) (advisor *Advisor, err error) {
	if model == nil {
		err = fmt.Errorf("model is required")
		return
	}

	if model.Configuration().Inputs != BattleFeatureCount {
		err = fmt.Errorf("battle model must accept %d features", BattleFeatureCount)
		return
	}

	if model.Configuration().InputSchema != BattleFeatureSchema {
		err = fmt.Errorf("battle model must use feature schema %q", BattleFeatureSchema)
		return
	}

	advisor, err = NewAdvisor(model, BattleEncoder{})
	return
}

// NewBattleModel creates an untrained seeded model sized for the default battle feature schema.
func NewBattleModel(seed uint64) (model *network.Model, err error) {
	model, err = network.New(network.Config{
		Inputs: BattleFeatureCount, Hidden: []int{64, 32}, Outputs: 1,
		Activation: network.ActivationTanh, InputSchema: BattleFeatureSchema, Seed: seed,
	})

	return
}

// NewAdvisor binds a feature encoder to a model that produces one score per candidate.
func NewAdvisor(model *network.Model, encoder FeatureEncoder) (advisor *Advisor, err error) {
	if model == nil || encoder == nil {
		err = fmt.Errorf("model and feature encoder are required")
		return
	}

	if model.Configuration().Outputs != 1 {
		err = fmt.Errorf("advisor model must have exactly one output")
		return
	}

	advisor = &Advisor{model: model, encoder: encoder}
	return
}

// Rank scores each candidate independently and returns the highest score first.
func (advisor *Advisor) Rank(ctx context.Context, decision clembot.Decision) (suggestions []clembot.Suggestion, err error) {
	if advisor == nil || advisor.model == nil || advisor.encoder == nil {
		err = fmt.Errorf("advisor is not initialized")
		return
	}

	if ctx == nil {
		err = fmt.Errorf("context is required")
		return
	}

	if len(decision.Candidates) == 0 {
		err = fmt.Errorf("decision has no candidate actions")
		return
	}

	suggestions = make([]clembot.Suggestion, 0, len(decision.Candidates))
	for _, action := range decision.Candidates {
		if err = ctx.Err(); err != nil {
			suggestions = nil
			return
		}

		var features []float64
		if features, err = advisor.encoder.Encode(decision, action); err != nil {
			suggestions = nil
			return
		}

		var scores []float64
		if scores, err = advisor.model.Predict(features); err != nil {
			suggestions = nil
			return
		}

		suggestions = append(suggestions, clembot.Suggestion{Action: action, Score: scores[0]})
	}

	sort.SliceStable(suggestions, func(first, second int) bool {
		return suggestions[first].Score > suggestions[second].Score
	})

	return
}
