package main

import (
	"fmt"
	"sync"

	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/clembot/heuristic"
	"github.com/z46-dev/zpokemon/clembot/network"
	"github.com/z46-dev/zpokemon/clembot/neural"
	"github.com/z46-dev/zpokemon/regulation"
)

type teacherJob struct {
	index int
	seed  uint64
}

type teacherResult struct {
	index    int
	examples []network.Example
	err      error
}

// trainImitation learns to rank battle choices like the transparent heuristic teacher.
func trainImitation(options arguments) (err error) {
	var examples []network.Example
	if examples, err = collectTeacherExamples(options); err != nil {
		return
	}
	if len(examples) < 2 {
		err = fmt.Errorf("teacher battles produced only %d training examples", len(examples))
		return
	}

	var model *network.Model
	if model, err = neural.NewBattleModel(matchSeed(options.Seed, 0, 0)); err != nil {
		return
	}

	var evaluationSeed uint64 = matchSeed(options.Seed, 2, 0)
	var evaluationBattles int = min(options.Battles, 500)
	var scores []modelScore
	if scores, err = evaluatePopulation([]*network.Model{model}, evaluationBattles, options.Workers, options.MaxTurns, evaluationSeed); err != nil {
		return
	}
	fmt.Println("Held-out baseline before teacher training:")
	printScores(0, scores)

	var random *randomSource = &randomSource{state: matchSeed(options.Seed, 1, 0)}
	for epoch := 1; epoch <= options.Epochs; epoch++ {
		if err = shuffleExamples(examples, random); err != nil {
			return
		}
		var totalLoss float64
		for start := 0; start < len(examples); start += options.BatchSize {
			var end int = min(start+options.BatchSize, len(examples))
			var batchLoss float64
			if batchLoss, err = model.TrainBatch(examples[start:end], options.LearningRate); err != nil {
				return
			}
			totalLoss += batchLoss * float64(end-start)
		}
		totalLoss /= float64(len(examples))
		fmt.Printf("Epoch %d/%d · imitation loss %.5f\n", epoch, options.Epochs, totalLoss)
	}

	if err = saveModel(options.Output, model); err != nil {
		return
	}
	fmt.Printf("Saved trained model to %s (%d ranked action examples)\n", options.Output, len(examples))

	if scores, err = evaluatePopulation([]*network.Model{model}, evaluationBattles, options.Workers, options.MaxTurns, evaluationSeed); err != nil {
		return
	}
	fmt.Println("Held-out baseline after teacher training:")
	printScores(0, scores)
	return
}

// collectTeacherExamples records ranked legal choices from parallel heuristic-led battles.
func collectTeacherExamples(options arguments) (examples []network.Example, err error) {
	var available []speciesBuild
	if available, err = availableSpecies(regulation.Champions()); err != nil {
		return
	}

	var (
		jobs       chan teacherJob    = make(chan teacherJob)
		results    chan teacherResult = make(chan teacherResult, options.Workers)
		workers    int                = min(options.Workers, options.Battles)
		workerDone sync.WaitGroup
	)
	for workerIndex := 0; workerIndex < workers; workerIndex++ {
		workerDone.Add(1)
		go func() {
			defer workerDone.Done()
			for job := range jobs {
				var localExamples []network.Example
				var observer battleObserver = func(decision clembot.Decision, ranked []clembot.Suggestion) (observeErr error) {
					localExamples, observeErr = encodeTeacherDecision(decision, ranked, localExamples)
					return
				}
				_, _, battleErr := playBattleObserved(heuristic.New(), job.seed, options.MaxTurns, available, observer)
				if battleErr != nil {
					battleErr = fmt.Errorf("teacher battle %d seed %d: %w", job.index, job.seed, battleErr)
				}
				results <- teacherResult{index: job.index, examples: localExamples, err: battleErr}
			}
		}()
	}

	go func() {
		for battleIndex := 0; battleIndex < options.Battles; battleIndex++ {
			jobs <- teacherJob{index: battleIndex, seed: matchSeed(options.Seed, 0, battleIndex)}
		}
		close(jobs)
		workerDone.Wait()
		close(results)
	}()

	var examplesByBattle [][]network.Example = make([][]network.Example, options.Battles)
	for result := range results {
		if result.err != nil {
			err = result.err
			continue
		}
		examplesByBattle[result.index] = result.examples
	}
	if err != nil {
		return
	}
	for _, battleExamples := range examplesByBattle {
		examples = append(examples, battleExamples...)
	}
	return
}

// encodeTeacherDecision converts heuristic order into normalized candidate-score targets.
func encodeTeacherDecision(decision clembot.Decision, ranked []clembot.Suggestion, examples []network.Example) (updated []network.Example, err error) {
	updated = examples
	if len(ranked) < 2 {
		return
	}

	var encoder neural.BattleEncoder
	for rank, suggestion := range ranked {
		var features []float64
		if features, err = encoder.Encode(decision, suggestion.Action); err != nil {
			updated = nil
			return
		}
		var target float64 = 1 - float64(rank)/float64(len(ranked)-1)
		updated = append(updated, network.Example{Input: features, Target: []float64{target}})
	}
	return
}

// shuffleExamples applies an in-place seeded Fisher-Yates shuffle.
func shuffleExamples(examples []network.Example, random *randomSource) (err error) {
	for index := len(examples) - 1; index > 0; index-- {
		var swapIndex int
		if swapIndex, err = random.Intn(index + 1); err != nil {
			return
		}
		if swapIndex != index {
			examples[index], examples[swapIndex] = examples[swapIndex], examples[index]
		}
	}
	return
}
