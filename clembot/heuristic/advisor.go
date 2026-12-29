// Package heuristic provides a transparent action-ranking advisor for battles.
package heuristic

import (
	"context"
	"fmt"

	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// Advisor ranks legal move and switch candidates using readable battle heuristics.
type Advisor struct{}

// New creates a stateless heuristic advisor.
func New() (advisor *Advisor) {
	advisor = &Advisor{}
	return
}

// Rank scores only caller-provided legal actions and returns the strongest first.
func (advisor *Advisor) Rank(ctx context.Context, decision clembot.Decision) (suggestions []clembot.Suggestion, err error) {
	if advisor == nil {
		err = fmt.Errorf("heuristic advisor is nil")
		return
	}

	if ctx == nil {
		err = fmt.Errorf("context is required")
		return
	}

	if len(decision.Candidates) == 0 {
		err = fmt.Errorf("decision has no candidate actions")
		return
	}

	suggestions = make([]clembot.Suggestion, 0, len(decision.Candidates))
	for _, action := range decision.Candidates {
		if err = ctx.Err(); err != nil {
			suggestions = nil
			return
		}

		var score float64
		var reason string
		if score, reason, err = scoreAction(decision, action); err != nil {
			suggestions = nil
			return
		}
		suggestions = append(suggestions, clembot.Suggestion{Action: action, Score: score, Reason: reason})
	}

	sortSuggestions(suggestions)
	return
}

// scoreAction estimates immediate value for one caller-approved candidate.
func scoreAction(decision clembot.Decision, action engine.Action) (score float64, reason string, err error) {
	if action.Kind == engine.ActionSwitch {
		score, reason, err = scoreSwitch(decision, action)
		return
	}

	if action.Kind != engine.ActionUseMove || action.Move == nil {
		err = fmt.Errorf("candidate action is not a supported move or switch")
		return
	}

	if action.Move.Category == moves.CategoryStatus {
		score, reason = scoreStatusMove(decision, action)
		return
	}

	score, reason = scoreDamagingMove(decision, action)
	return
}

var _ clembot.Advisor = (*Advisor)(nil)
