package network

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestModelPredictionAndJSONRoundTripKeepsConfiguredWeights exercises model setup and persistence.
func TestModelPredictionAndJSONRoundTripKeepsConfiguredWeights(t *testing.T) {
	var (
		model *Model
		err   error
	)

	if model, err = New(Config{Inputs: 2, Hidden: []int{2}, Outputs: 1, Activation: ActivationTanh, Seed: 12}); !assert.NoError(t, err) {
		return
	}

	assert.NoError(t, model.SetLayerWeights(0, []float64{0.5, -0.25, 0.75, 0.5}, []float64{0.1, -0.2}))
	assert.NoError(t, model.SetLayerWeights(1, []float64{0.8, -0.4}, []float64{0.05}))

	var before []float64
	if before, err = model.Predict([]float64{0.4, 0.8}); !assert.NoError(t, err) {
		return
	}

	var serialized bytes.Buffer
	assert.NoError(t, model.Save(&serialized))

	var restored *Model
	if restored, err = Load(&serialized); !assert.NoError(t, err) {
		return
	}

	var after []float64
	after, err = restored.Predict([]float64{0.4, 0.8})
	assert.NoError(t, err)
	assert.Equal(t, before, after)
	assert.Equal(t, model.Configuration(), restored.Configuration())

	var detached Layer
	if detached, err = model.LayerWeights(0); !assert.NoError(t, err) {
		return
	}

	detached.Weights[0] = 100

	var unchanged []float64
	unchanged, err = model.Predict([]float64{0.4, 0.8})
	assert.NoError(t, err)
	assert.Equal(t, before, unchanged)
}

// TestModelMutationIsDeterministicAndLeavesParentIndependent checks evolutionary model copies.
func TestModelMutationIsDeterministicAndLeavesParentIndependent(t *testing.T) {
	var (
		parent *Model
		first  *Model
		second *Model
		err    error
	)

	if parent, err = New(Config{Inputs: 2, Outputs: 1, Activation: ActivationReLU, Seed: 7}); !assert.NoError(t, err) {
		return
	}

	if first, err = parent.Mutate(55, 0.1); !assert.NoError(t, err) {
		return
	}

	if second, err = parent.Mutate(55, 0.1); !assert.NoError(t, err) {
		return
	}

	var parentLayer, firstLayer, secondLayer Layer
	parentLayer, err = parent.LayerWeights(0)
	assert.NoError(t, err)
	firstLayer, err = first.LayerWeights(0)
	assert.NoError(t, err)
	secondLayer, err = second.LayerWeights(0)
	assert.NoError(t, err)
	assert.NotEqual(t, parentLayer.Weights, firstLayer.Weights)
	assert.Equal(t, firstLayer, secondLayer)
}

// TestModelRejectsInvalidInputsAndWeightShapes checks errors at the public model boundary.
func TestModelRejectsInvalidInputsAndWeightShapes(t *testing.T) {
	var (
		model *Model
		err   error
	)

	if model, err = New(Config{Inputs: 2, Outputs: 1, Activation: ActivationTanh}); !assert.NoError(t, err) {
		return
	}

	_, err = model.Predict([]float64{1})
	assert.Error(t, err)
	err = model.SetLayerWeights(0, []float64{1}, []float64{0})
	assert.Error(t, err)

	_, err = Load(bytes.NewBufferString(`{"version":99,"config":{},"layers":[]}`))
	assert.Error(t, err)
}
