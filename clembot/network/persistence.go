package network

import (
	"encoding/json"
	"fmt"
	"io"
)

const formatVersion uint16 = 1

type modelFile struct {
	Version uint16  `json:"version"`
	Config  Config  `json:"config"`
	Layers  []Layer `json:"layers"`
}

// Save writes model options and parameters as versioned JSON.
func (model *Model) Save(writer io.Writer) (err error) {
	if model == nil || writer == nil {
		err = fmt.Errorf("model and writer are required")
		return
	}

	var data modelFile = modelFile{
		Version: formatVersion,
		Config:  cloneConfig(model.config),
		Layers:  make([]Layer, len(model.layers)),
	}

	for index, layer := range model.layers {
		data.Layers[index] = cloneLayer(layer)
	}

	var encoder *json.Encoder = json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(data)
	return
}

// Load reads a versioned JSON model and validates its architecture and parameters.
func Load(reader io.Reader) (model *Model, err error) {
	if reader == nil {
		err = fmt.Errorf("reader is required")
		return
	}

	var (
		decoder *json.Decoder = json.NewDecoder(reader)
		data    modelFile
	)

	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&data); err != nil {
		return
	}

	if data.Version != formatVersion {
		err = fmt.Errorf("unsupported model format version %d", data.Version)
		return
	}

	if model, err = New(data.Config); err != nil {
		return
	}

	if len(data.Layers) != len(model.layers) {
		err = fmt.Errorf("model has %d layers, expected %d", len(data.Layers), len(model.layers))
		model = nil
		return
	}

	for index, layer := range data.Layers {
		if layer.Inputs != model.layers[index].Inputs || layer.Outputs != model.layers[index].Outputs {
			err = fmt.Errorf("layer %d dimensions do not match model configuration", index)
			model = nil
			return
		}

		if err = model.SetLayerWeights(index, layer.Weights, layer.Biases); err != nil {
			model = nil
			return
		}
	}

	var trailing json.RawMessage
	if err = decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			err = fmt.Errorf("model file contains multiple JSON values")
		}

		model = nil
		return
	}

	err = nil
	return
}
