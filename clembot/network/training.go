package network

import "fmt"

// TrainBatch applies one mean-squared-error gradient step to a supervised batch.
func (model *Model) TrainBatch(examples []Example, learningRate float64) (loss float64, err error) {
	if model == nil {
		err = fmt.Errorf("cannot train a nil model")
		return
	}
	if len(examples) == 0 {
		err = fmt.Errorf("training batch must not be empty")
		return
	}
	if !isFinite(learningRate) || learningRate <= 0 {
		err = fmt.Errorf("learning rate must be finite and positive")
		return
	}

	var gradients []Layer = make([]Layer, len(model.layers))
	for layerIndex, layer := range model.layers {
		gradients[layerIndex] = Layer{Inputs: layer.Inputs, Outputs: layer.Outputs, Weights: make([]float64, len(layer.Weights)), Biases: make([]float64, len(layer.Biases))}
	}

	for _, example := range examples {
		if len(example.Input) != model.config.Inputs || len(example.Target) != model.config.Outputs {
			err = fmt.Errorf("training example has input/target dimensions %d/%d; model expects %d/%d", len(example.Input), len(example.Target), model.config.Inputs, model.config.Outputs)
			return
		}
		for _, value := range example.Input {
			if !isFinite(value) {
				err = fmt.Errorf("training inputs must be finite")
				return
			}
		}
		for _, value := range example.Target {
			if !isFinite(value) {
				err = fmt.Errorf("training targets must be finite")
				return
			}
		}

		var (
			activations [][]float64 = make([][]float64, len(model.layers)+1)
			preValues   [][]float64 = make([][]float64, len(model.layers))
			deltas      [][]float64 = make([][]float64, len(model.layers))
		)
		activations[0] = example.Input
		for layerIndex, layer := range model.layers {
			preValues[layerIndex] = make([]float64, layer.Outputs)
			activations[layerIndex+1] = make([]float64, layer.Outputs)
			for outputIndex := 0; outputIndex < layer.Outputs; outputIndex++ {
				var value float64 = layer.Biases[outputIndex]
				for inputIndex, inputValue := range activations[layerIndex] {
					value += layer.Weights[outputIndex*layer.Inputs+inputIndex] * inputValue
				}
				preValues[layerIndex][outputIndex] = value
				if layerIndex < len(model.layers)-1 {
					value = activate(model.config.Activation, value)
				}
				if !isFinite(value) {
					err = fmt.Errorf("training forward pass produced a non-finite value")
					return
				}
				activations[layerIndex+1][outputIndex] = value
			}
		}

		var lastLayer int = len(model.layers) - 1
		deltas[lastLayer] = make([]float64, model.config.Outputs)
		for outputIndex, prediction := range activations[lastLayer+1] {
			var difference float64 = prediction - example.Target[outputIndex]
			loss += difference * difference / (2 * float64(len(examples)*model.config.Outputs))
			if !isFinite(loss) {
				err = fmt.Errorf("training loss became non-finite")
				return
			}
			deltas[lastLayer][outputIndex] = difference / float64(len(examples)*model.config.Outputs)
		}

		for layerIndex := lastLayer; layerIndex >= 0; layerIndex-- {
			var layer Layer = model.layers[layerIndex]
			for outputIndex, delta := range deltas[layerIndex] {
				gradients[layerIndex].Biases[outputIndex] += delta
				for inputIndex, inputValue := range activations[layerIndex] {
					gradients[layerIndex].Weights[outputIndex*layer.Inputs+inputIndex] += delta * inputValue
				}
			}

			if layerIndex == 0 {
				continue
			}
			deltas[layerIndex-1] = make([]float64, layer.Inputs)
			for inputIndex := range deltas[layerIndex-1] {
				for outputIndex, delta := range deltas[layerIndex] {
					deltas[layerIndex-1][inputIndex] += layer.Weights[outputIndex*layer.Inputs+inputIndex] * delta
				}
				deltas[layerIndex-1][inputIndex] *= activationDerivative(model.config.Activation, preValues[layerIndex-1][inputIndex], activations[layerIndex][inputIndex])
			}
		}
	}

	for layerIndex := range model.layers {
		for weightIndex, gradient := range gradients[layerIndex].Weights {
			if !isFinite(model.layers[layerIndex].Weights[weightIndex] - learningRate*gradient) {
				err = fmt.Errorf("training update produced a non-finite weight")
				return
			}
		}
		for biasIndex, gradient := range gradients[layerIndex].Biases {
			if !isFinite(model.layers[layerIndex].Biases[biasIndex] - learningRate*gradient) {
				err = fmt.Errorf("training update produced a non-finite bias")
				return
			}
		}
	}

	for layerIndex := range model.layers {
		for weightIndex, gradient := range gradients[layerIndex].Weights {
			model.layers[layerIndex].Weights[weightIndex] -= learningRate * gradient
		}
		for biasIndex, gradient := range gradients[layerIndex].Biases {
			model.layers[layerIndex].Biases[biasIndex] -= learningRate * gradient
		}
	}
	return
}
