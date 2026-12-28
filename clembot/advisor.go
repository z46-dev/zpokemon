package clembot

import (
	"context"

	"github.com/z46-dev/zpokemon/engine"
)

// Decision gives an advisor the current public view and one private action request.
type Decision struct {
	View       engine.PlayerView
	Request    engine.ActionRequest
	Candidates []engine.Action
}

// Suggestion is one candidate action and its advisor-assigned value.
type Suggestion struct {
	Action engine.Action
	Score  float64
	Reason string
}

// Advisor ranks caller-validated candidate actions without submitting them to a battle.
type Advisor interface {
	Rank(context.Context, Decision) (suggestions []Suggestion, err error)
}
