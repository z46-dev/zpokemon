package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"

	"github.com/z46-dev/zpokemon/clembot/network"
	"github.com/z46-dev/zpokemon/clembot/neural"
)

// run validates options and dispatches to training or held-out evaluation.
func run(options arguments) (err error) {
	if options.Battles <= 0 || options.Workers <= 0 || options.MaxTurns <= 0 || options.MaxTurns > 10_000 {
		err = fmt.Errorf("battles and workers must be positive; max turns must be between 1 and 10000")
		return
	}

	switch options.Mode {
	case "train":
		if options.Epochs < 1 || options.BatchSize < 1 || math.IsNaN(options.LearningRate) || math.IsInf(options.LearningRate, 0) || options.LearningRate <= 0 {
			err = fmt.Errorf("training requires positive epochs, batch size, and learning rate")
			return
		}
		err = trainImitation(options)
	case "evolve":
		if options.Population < 2 || options.Generations < 1 || options.MutationDeviation < 0 {
			err = fmt.Errorf("evolution requires population >= 2, generations >= 1, and mutation >= 0")
			return
		}
		err = evolve(options)
	case "test":
		err = testModel(options)
	case "benchmark":
		err = runBenchmark(options)
	default:
		err = fmt.Errorf("mode must be train, test, or benchmark")
	}
	return
}

// evolve preserves the earlier mutation-only experiment for comparison.
func evolve(options arguments) (err error) {
	var population []*network.Model = make([]*network.Model, options.Population)
	for index := range population {
		if population[index], err = neural.NewBattleModel(matchSeed(options.Seed, index, 0)); err != nil {
			return
		}
	}

	for generation := 1; generation <= options.Generations; generation++ {
		var scores []modelScore
		if scores, err = evaluatePopulation(population, options.Battles, options.Workers, options.MaxTurns, matchSeed(options.Seed, generation, 1)); err != nil {
			return
		}

		var ranked []modelScore = printScores(generation, scores)
		if err = saveModel(options.Output, ranked[0].model); err != nil {
			return
		}
		fmt.Printf("Saved best model to %s\n", options.Output)

		if generation < options.Generations {
			if population, err = nextPopulation(ranked, options.Population, options.MutationDeviation, matchSeed(options.Seed, generation, 2)); err != nil {
				return
			}
		}
	}
	return
}

// nextPopulation preserves leaders and mutates parents from the leading quartile.
func nextPopulation(ranked []modelScore, size int, deviation float64, seed uint64) (population []*network.Model, err error) {
	var eliteCount int = 2
	if eliteCount > size {
		eliteCount = size
	}
	population = make([]*network.Model, 0, size)
	for index := 0; index < eliteCount; index++ {
		population = append(population, ranked[index].model.Clone())
	}

	var parentCount int = (len(ranked) + 3) / 4
	if parentCount < 1 {
		parentCount = 1
	}
	var random *randomSource = &randomSource{state: seed}
	for len(population) < size {
		var parentIndex int
		if parentIndex, err = random.Intn(parentCount); err != nil {
			return
		}
		var mutationSeed uint64 = random.next()
		var child *network.Model
		if child, err = ranked[parentIndex].model.Mutate(mutationSeed, deviation); err != nil {
			return
		}
		population = append(population, child)
	}
	return
}

// testModel measures a saved model on fresh reproducible teams against the random baseline.
func testModel(options arguments) (err error) {
	var file *os.File
	if file, err = os.Open(options.Model); err != nil {
		return
	}
	var model *network.Model
	model, err = network.Load(file)
	var closeErr error = file.Close()
	if err != nil {
		return
	}
	if closeErr != nil {
		err = closeErr
		return
	}

	var scores []modelScore
	if scores, err = evaluatePopulation([]*network.Model{model}, options.Battles, options.Workers, options.MaxTurns, options.Seed); err != nil {
		return
	}
	printScores(0, scores)
	fmt.Printf("Model: %s\n", options.Model)
	return
}

// saveModel writes a checkpoint using the network package's versioned JSON format.
func saveModel(path string, model *network.Model) (err error) {
	if path == "" {
		err = fmt.Errorf("output path is required")
		return
	}
	if err = os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	var file *os.File
	if file, err = os.Create(path); err != nil { // #nosec G304 -- the CLI user explicitly selects the model output path.
		return
	}
	err = model.Save(file)
	var closeErr error = file.Close()
	if err == nil {
		err = closeErr
	}
	return
}

// sortScores orders fitness values with stable ordering for ties.
func sortScores(scores []modelScore) (sorted []modelScore) {
	sorted = append([]modelScore(nil), scores...)
	sort.SliceStable(sorted, func(first, second int) bool {
		return sorted[first].rate > sorted[second].rate
	})
	return
}
