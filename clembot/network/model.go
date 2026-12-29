// Package network implements a small pure-Go dense neural network for battle-action scoring.
package network

import (
	"fmt"
	"math"
)

// Activation selects the function used between hidden layers.
type Activation string

const (
	ActivationReLU    Activation = "relu"
	ActivationSigmoid Activation = "sigmoid"
	ActivationTanh    Activation = "tanh"
)

// Config describes a model's input, hidden, and output layers.
type Config struct {
	Inputs      int        `json:"inputs"`
	Hidden      []int      `json:"hidden"`
	Outputs     int        `json:"outputs"`
	Activation  Activation `json:"activation"`
	InputSchema string     `json:"input_schema,omitempty"`
	Seed        uint64     `json:"seed"`
}

// Layer stores dense weights in output-major row order and one bias per output.
type Layer struct {
	Inputs  int       `json:"inputs"`
	Outputs int       `json:"outputs"`
	Weights []float64 `json:"weights"`
	Biases  []float64 `json:"biases"`
}

// Example is one supervised input and its desired network output.
type Example struct {
	Input  []float64
	Target []float64
}

// Model stores an immutable architecture and mutable, private layer parameters.
type Model struct {
	config Config
	layers []Layer
}

// New creates a reproducible dense network using Xavier uniform weight initialization.
func New(config Config) (model *Model, err error) {
	if err = validateConfig(config); err != nil {
		return
	}

	model = &Model{config: cloneConfig(config)}

	var (
		widths      []int  = append(append([]int{config.Inputs}, config.Hidden...), config.Outputs)
		randomState uint64 = config.Seed
	)

	if randomState == 0 {
		randomState = 0x9e3779b97f4a7c15
	}

	for index := 0; index < len(widths)-1; index++ {
		var (
			layer Layer = Layer{
				Inputs: widths[index], Outputs: widths[index+1],
				Weights: make([]float64, widths[index]*widths[index+1]),
				Biases:  make([]float64, widths[index+1]),
			}
			limit float64 = math.Sqrt(6 / float64(layer.Inputs+layer.Outputs))
		)

		for weightIndex := range layer.Weights {
			layer.Weights[weightIndex] = (nextRandom(&randomState)*2 - 1) * limit
		}

		model.layers = append(model.layers, layer)
	}

	return
}

// Configuration returns a copy of the network architecture and options.
func (model *Model) Configuration() (config Config) {
	if model == nil {
		return
	}

	config = cloneConfig(model.config)
	return
}

// LayerCount returns the number of dense layers in the model.
func (model *Model) LayerCount() (count int) {
	if model != nil {
		count = len(model.layers)
	}

	return
}

// Clone creates an independent copy suitable for parallel evaluation or mutation.
func (model *Model) Clone() (copyOfModel *Model) {
	if model == nil {
		return
	}

	copyOfModel = &Model{config: cloneConfig(model.config), layers: make([]Layer, len(model.layers))}
	for index, layer := range model.layers {
		copyOfModel.layers[index] = cloneLayer(layer)
	}

	return
}

// Mutate returns a child model with deterministic Gaussian noise applied to each parameter.
func (model *Model) Mutate(seed uint64, standardDeviation float64) (child *Model, err error) {
	if model == nil {
		err = fmt.Errorf("cannot mutate a nil model")
		return
	}

	if !isFinite(standardDeviation) || standardDeviation < 0 {
		err = fmt.Errorf("mutation standard deviation must be finite and non-negative")
		return
	}

	child = model.Clone()
	if standardDeviation == 0 {
		return
	}

	if seed == 0 {
		seed = 0x243f6a8885a308d3
	}

	for layerIndex := range child.layers {
		for weightIndex := range child.layers[layerIndex].Weights {
			child.layers[layerIndex].Weights[weightIndex] += normalRandom(&seed) * standardDeviation
			if !isFinite(child.layers[layerIndex].Weights[weightIndex]) {
				err = fmt.Errorf("mutation produced a non-finite weight")
				child = nil
				return
			}
		}

		for biasIndex := range child.layers[layerIndex].Biases {
			child.layers[layerIndex].Biases[biasIndex] += normalRandom(&seed) * standardDeviation
			if !isFinite(child.layers[layerIndex].Biases[biasIndex]) {
				err = fmt.Errorf("mutation produced a non-finite bias")
				child = nil
				return
			}
		}
	}

	return
}

// LayerWeights returns a detached copy of the requested layer parameters.
func (model *Model) LayerWeights(index int) (layer Layer, err error) {
	if model == nil || index < 0 || index >= len(model.layers) {
		err = fmt.Errorf("layer index %d is out of range", index)
		return
	}

	layer = cloneLayer(model.layers[index])
	return
}

// SetLayerWeights replaces a layer's parameters after checking their shape and values.
func (model *Model) SetLayerWeights(index int, weights, biases []float64) (err error) {
	if model == nil || index < 0 || index >= len(model.layers) {
		err = fmt.Errorf("layer index %d is out of range", index)
		return
	}

	var current Layer = model.layers[index]
	if len(weights) != len(current.Weights) || len(biases) != len(current.Biases) {
		err = fmt.Errorf("layer %d expects %d weights and %d biases", index, len(current.Weights), len(current.Biases))
		return
	}

	for _, value := range weights {
		if !isFinite(value) {
			err = fmt.Errorf("layer %d weights must be finite", index)
			return
		}
	}

	for _, value := range biases {
		if !isFinite(value) {
			err = fmt.Errorf("layer %d biases must be finite", index)
			return
		}
	}

	model.layers[index].Weights = append([]float64(nil), weights...)
	model.layers[index].Biases = append([]float64(nil), biases...)
	return
}

// Predict evaluates the network and returns one raw score per output neuron.
func (model *Model) Predict(input []float64) (output []float64, err error) {
	if model == nil {
		err = fmt.Errorf("cannot evaluate a nil model")
		return
	}

	if len(input) != model.config.Inputs {
		err = fmt.Errorf("model expects %d inputs, got %d", model.config.Inputs, len(input))
		return
	}

	for _, value := range input {
		if !isFinite(value) {
			err = fmt.Errorf("model inputs must be finite")
			return
		}
	}

	var values []float64 = append([]float64(nil), input...)
	for layerIndex, layer := range model.layers {
		var next []float64 = make([]float64, layer.Outputs)
		for outputIndex := range next {
			var value float64 = layer.Biases[outputIndex]
			for inputIndex, inputValue := range values {
				value += layer.Weights[outputIndex*layer.Inputs+inputIndex] * inputValue
			}

			if layerIndex < len(model.layers)-1 {
				value = activate(model.config.Activation, value)
			}

			if !isFinite(value) {
				err = fmt.Errorf("model produced a non-finite output")
				return
			}

			next[outputIndex] = value
		}

		values = next
	}

	output = values
	return
}
