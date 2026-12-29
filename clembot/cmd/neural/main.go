// Package main provides neural battle training and evaluation commands.
package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/alexflint/go-arg"
)

type arguments struct {
	Mode              string  `arg:"--mode" default:"train" help:"train from heuristic examples, evolve weights, test, or benchmark"`
	Model             string  `arg:"--model" default:"models/neural.json" help:"model path to load for test mode"`
	Output            string  `arg:"--output" default:"models/neural.json" help:"best model checkpoint path"`
	Battles           int     `arg:"--battles" default:"100" help:"teacher battles for train, or evaluation matches"`
	Workers           int     `arg:"--workers" help:"parallel battle workers (defaults to CPU count)"`
	MaxTurns          int     `arg:"--max-turns" default:"200" help:"maximum turns per match; reaching the limit scores a draw"`
	Epochs            int     `arg:"--epochs" default:"20" help:"supervised gradient-training passes over teacher examples"`
	BatchSize         int     `arg:"--batch-size" default:"64" help:"supervised examples per gradient update"`
	LearningRate      float64 `arg:"--learning-rate" default:"0.01" help:"gradient-training step size"`
	Population        int     `arg:"--population" default:"8" help:"candidate count for --mode evolve"`
	Generations       int     `arg:"--generations" default:"10" help:"evolutionary generations for --mode evolve"`
	Seed              uint64  `arg:"--seed" default:"1" help:"root seed for reproducible teams and battles"`
	MutationDeviation float64 `arg:"--mutation" default:"0.08" help:"weight mutation standard deviation for --mode evolve"`
}

// main parses command options and executes the selected training workflow.
func main() {
	var (
		options arguments
		err     error
	)
	arg.MustParse(&options)

	if options.Workers <= 0 {
		options.Workers = runtime.NumCPU()
	}

	if err = run(options); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
