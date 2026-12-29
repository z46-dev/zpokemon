package heuristic

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/clembot"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestRankPrefersEffectiveMovesAndReturnsOnlyProvidedCandidates checks basic move valuation.
func TestRankPrefersEffectiveMovesAndReturnsOnlyProvidedCandidates(t *testing.T) {
	var (
		actor engine.Pokemon = engine.Pokemon{
			Species: species.ByID.Bulbasaur, Types: species.ByID.Bulbasaur.Types,
			Stats: engine.StatSpread{Attack: 100, SpecialAttack: 120}, HP: 100, MaxHP: 100,
		}
		target engine.PokemonView = engine.PokemonView{
			Species: species.ByID.Squirtle, Health: engine.HealthReading{Value: 100, Maximum: 100}, Active: true,
		}
		effective engine.Action    = engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Energyball}
		weak      engine.Action    = engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}
		decision  clembot.Decision = clembot.Decision{
			View:    engine.PlayerView{Opponents: []engine.ParticipantView{{ID: "p2", Team: []engine.PokemonView{target}}}},
			Request: engine.ActionRequest{Active: actor}, Candidates: []engine.Action{weak, effective},
		}
		advisor     *Advisor = New()
		suggestions []clembot.Suggestion
		err         error
	)

	if suggestions, err = advisor.Rank(context.Background(), decision); !assert.NoError(t, err) {
		return
	}
	if assert.Len(t, suggestions, 2) {
		assert.Same(t, effective.Move, suggestions[0].Action.Move)
		assert.Contains(t, decision.Candidates, suggestions[0].Action)
		assert.Contains(t, decision.Candidates, suggestions[1].Action)
	}
}

// TestRankSwitchesWhenTheActiveCombatantIsNearFainting checks emergency switch valuation.
func TestRankSwitchesWhenTheActiveCombatantIsNearFainting(t *testing.T) {
	var (
		actor engine.Pokemon = engine.Pokemon{
			Species: species.ByID.Bulbasaur, Types: species.ByID.Bulbasaur.Types,
			Stats: engine.StatSpread{Attack: 100, SpecialAttack: 100}, HP: 5, MaxHP: 150,
		}
		incoming engine.PokemonView = engine.PokemonView{
			Species: species.ByID.Squirtle, Health: engine.HealthReading{Value: 100, Maximum: 100},
		}
		attack       engine.Action    = engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}
		switchAction engine.Action    = engine.Action{Kind: engine.ActionSwitch, SwitchTo: 1}
		decision     clembot.Decision = clembot.Decision{
			View:    engine.PlayerView{Player: engine.ParticipantView{Team: []engine.PokemonView{{Species: species.ByID.Bulbasaur}, incoming}}},
			Request: engine.ActionRequest{Active: actor}, Candidates: []engine.Action{attack, switchAction},
		}
		advisor     *Advisor = New()
		suggestions []clembot.Suggestion
		err         error
	)

	if suggestions, err = advisor.Rank(context.Background(), decision); !assert.NoError(t, err) {
		return
	}
	if assert.NotEmpty(t, suggestions) {
		assert.Equal(t, switchAction, suggestions[0].Action)
	}
}
