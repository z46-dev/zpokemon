package main

import (
	"fmt"
	"sync"

	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/clembot/heuristic"
	"github.com/z46-dev/zpokemon/regulation"
)

type benchmarkJob struct {
	advisor clembot.Advisor
	seed    uint64
	policy  bool
}

type benchmarkResult struct {
	policy bool
	won    bool
	draw   bool
	err    error
}

type benchmarkScore struct {
	wins   int
	draws  int
	losses int
}

// runBenchmark compares the heuristic with random play and measures the random mirror baseline.
func runBenchmark(options arguments) (err error) {
	var available []speciesBuild
	if available, err = availableSpecies(regulation.Champions()); err != nil {
		return
	}

	var (
		jobs    chan benchmarkJob    = make(chan benchmarkJob)
		results chan benchmarkResult = make(chan benchmarkResult, options.Workers)
		workers int                  = min(options.Workers, options.Battles*2)
		done    sync.WaitGroup
	)
	for workerIndex := 0; workerIndex < workers; workerIndex++ {
		done.Add(1)
		go func() {
			defer done.Done()
			for job := range jobs {
				var won, draw bool
				var battleErr error
				won, draw, battleErr = playBattle(job.advisor, job.seed, options.MaxTurns, available)
				results <- benchmarkResult{policy: job.policy, won: won, draw: draw, err: battleErr}
			}
		}()
	}

	go func() {
		for battleIndex := 0; battleIndex < options.Battles; battleIndex++ {
			var seed uint64 = matchSeed(options.Seed, 0, battleIndex)
			jobs <- benchmarkJob{advisor: heuristic.New(), seed: seed, policy: true}
			jobs <- benchmarkJob{seed: seed, policy: false}
		}
		close(jobs)
		done.Wait()
		close(results)
	}()

	var (
		policyScore benchmarkScore
		randomScore benchmarkScore
	)
	for result := range results {
		if result.err != nil {
			err = result.err
			continue
		}

		var score *benchmarkScore = &randomScore
		if result.policy {
			score = &policyScore
		}
		if result.won {
			score.wins++
		} else if result.draw {
			score.draws++
		} else {
			score.losses++
		}
	}
	if err != nil {
		return
	}

	fmt.Printf("Heuristic vs random: ")
	printBenchmarkScore(policyScore)
	fmt.Printf("Random vs random:   ")
	printBenchmarkScore(randomScore)
	return
}

// printBenchmarkScore displays the win/draw/loss record and draw-adjusted score.
func printBenchmarkScore(score benchmarkScore) {
	var total int = score.wins + score.draws + score.losses
	var rate float64 = (float64(score.wins) + float64(score.draws)*0.5) / float64(total)
	fmt.Printf("score %.1f%%  W:%d D:%d L:%d\n", rate*100, score.wins, score.draws, score.losses)
}
