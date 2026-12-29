package network

import (
	"fmt"
	"math"
)

// validateConfig rejects architectures that cannot produce well-shaped layers.
func validateConfig(config Config) (err error) {
	if config.Inputs < 1 || config.Outputs < 1 {
		err = fmt.Errorf("model inputs and outputs must be positive")
		return
	}

	for _, width := range config.Hidden {
		if width < 1 {
			err = fmt.Errorf("hidden layer widths must be positive")
			return
		}
	}

	switch config.Activation {
	case ActivationReLU, ActivationSigmoid, ActivationTanh:
	default:
		err = fmt.Errorf("unsupported activation %q", config.Activation)
	}

	return
}

// activate evaluates one supported hidden-layer activation.
func activate(activation Activation, value float64) (result float64) {
	switch activation {
	case ActivationReLU:
		result = max(0, value)
	case ActivationSigmoid:
		if value >= 0 {
			result = 1 / (1 + math.Exp(-value))
		} else {
			var exponential float64 = math.Exp(value)
			result = exponential / (1 + exponential)
		}
	case ActivationTanh:
		result = math.Tanh(value)
	}

	return
}

// activationDerivative returns a supported hidden activation's derivative from its forward values.
func activationDerivative(activation Activation, preValue, activatedValue float64) (derivative float64) {
	switch activation {
	case ActivationReLU:
		if preValue > 0 {
			derivative = 1
		}
	case ActivationSigmoid:
		derivative = activatedValue * (1 - activatedValue)
	case ActivationTanh:
		derivative = 1 - activatedValue*activatedValue
	}
	return
}

// nextRandom produces a deterministic unit interval value for weight initialization.
func nextRandom(state *uint64) (value float64) {
	*state += 0x9e3779b97f4a7c15

	var mixed uint64 = *state
	mixed = (mixed ^ (mixed >> 30)) * 0xbf58476d1ce4e5b9
	mixed = (mixed ^ (mixed >> 27)) * 0x94d049bb133111eb
	mixed ^= mixed >> 31
	value = float64(mixed>>11) / float64(uint64(1)<<53)
	return
}

// normalRandom returns a standard normal sample using deterministic model-local randomness.
func normalRandom(state *uint64) (value float64) {
	var first float64 = nextRandom(state)
	if first == 0 {
		first = 1 / float64(uint64(1)<<53)
	}

	var second float64 = nextRandom(state)
	value = math.Sqrt(-2*math.Log(first)) * math.Cos(2*math.Pi*second)
	return
}

// cloneConfig detaches slice-backed options from their caller.
func cloneConfig(config Config) (copyOfConfig Config) {
	copyOfConfig = config
	copyOfConfig.Hidden = append([]int(nil), config.Hidden...)
	return
}

// cloneLayer detaches parameters from their owner.
func cloneLayer(layer Layer) (copyOfLayer Layer) {
	copyOfLayer = Layer{
		Inputs: layer.Inputs, Outputs: layer.Outputs,
		Weights: append([]float64(nil), layer.Weights...),
		Biases:  append([]float64(nil), layer.Biases...),
	}

	return
}

// isFinite rejects NaN and either infinity.
func isFinite(value float64) (finite bool) {
	finite = !math.IsNaN(value) && !math.IsInf(value, 0)
	return
}
