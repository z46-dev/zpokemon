package main

import (
	"fmt"
	"sync"

	"github.com/z46-dev/zpokemon/clembot/network"
	"github.com/z46-dev/zpokemon/clembot/neural"
	"github.com/z46-dev/zpokemon/regulation"
)

type evaluationJob struct {
	modelIndex int
	seed       uint64
}

type evaluationResult struct {
	modelIndex int
	won        bool
	draw       bool
	err        error
}

type modelScore struct {
	model  *network.Model
	wins   int
	draws  int
	losses int
	rate   float64
}

// evaluatePopulation runs seeded model-versus-random battles in a bounded worker pool.
func evaluatePopulation(models []*network.Model, battles, workers, maxTurns int, seed uint64) (scores []modelScore, err error) {
	if battles <= 0 || workers <= 0 || maxTurns <= 0 || maxTurns > 10_000 {
		err = fmt.Errorf("battles and workers must be positive; max turns must be between 1 and 10000")
		return
	}

	var advisors []*neural.Advisor = make([]*neural.Advisor, len(models))
	for index, model := range models {
		if advisors[index], err = neural.NewBattleAdvisor(model); err != nil {
			return
		}
	}
	var available []speciesBuild
	if available, err = availableSpecies(regulation.Champions()); err != nil {
		return
	}

	scores = make([]modelScore, len(models))
	for index, model := range models {
		scores[index].model = model
	}

	var (
		jobs       chan evaluationJob    = make(chan evaluationJob)
		results    chan evaluationResult = make(chan evaluationResult, workers)
		workerDone sync.WaitGroup
	)
	for workerIndex := 0; workerIndex < workers; workerIndex++ {
		workerDone.Add(1)
		go func() {
			defer workerDone.Done()
			for job := range jobs {
				var won, draw bool
				var battleErr error
				won, draw, battleErr = playBattle(advisors[job.modelIndex], job.seed, maxTurns, available)
				if battleErr != nil {
					battleErr = fmt.Errorf("model %d battle seed %d: %w", job.modelIndex, job.seed, battleErr)
				}
				results <- evaluationResult{modelIndex: job.modelIndex, won: won, draw: draw, err: battleErr}
			}
		}()
	}

	go func() {
		for modelIndex := range models {
			for battleIndex := 0; battleIndex < battles; battleIndex++ {
				jobs <- evaluationJob{modelIndex: modelIndex, seed: matchSeed(seed, 0, battleIndex)}
			}
		}
		close(jobs)
		workerDone.Wait()
		close(results)
	}()

	for result := range results {
		if result.err != nil {
			err = result.err
			continue
		}
		if result.won {
			scores[result.modelIndex].wins++
		} else if result.draw {
			scores[result.modelIndex].draws++
		} else {
			scores[result.modelIndex].losses++
		}
	}
	if err != nil {
		scores = nil
		return
	}

	for index := range scores {
		var total int = scores[index].wins + scores[index].draws + scores[index].losses
		scores[index].rate = (float64(scores[index].wins) + float64(scores[index].draws)*0.5) / float64(total)
	}

	return
}

// printScores displays one generation's ordering and battle outcomes.
func printScores(generation int, scores []modelScore) (ordered []modelScore) {
	ordered = sortScores(scores)
	if generation == 0 {
		fmt.Println("Test results:")
	} else {
		fmt.Printf("Generation %d results:\n", generation)
	}
	for rank, score := range ordered {
		fmt.Printf("  #%d score %.1f%%  W:%d D:%d L:%d\n", rank+1, score.rate*100, score.wins, score.draws, score.losses)
	}
	return
}

// matchSeed derives a stable independent seed from the root and matchup indices.
func matchSeed(seed uint64, modelIndex, battleIndex int) (derived uint64) {
	if modelIndex < 0 {
		modelIndex = 0
	}
	if battleIndex < 0 {
		battleIndex = 0
	}
	var (
		modelNumber  uint64 = uint64(modelIndex) + 1
		battleNumber uint64 = uint64(battleIndex) + 1
	)
	derived = seed ^ (modelNumber * 0x9e3779b97f4a7c15) ^ (battleNumber * 0xbf58476d1ce4e5b9)
	if derived == 0 {
		derived = 1
	}
	return
}
