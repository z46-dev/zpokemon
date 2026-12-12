package engine

import (
	"testing"
	"time"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
)

type fakeClock struct {
	now time.Time
}

// Now returns the clock's current test time.
func (clock *fakeClock) Now() (now time.Time) {
	now = clock.now
	return
}

// Advance moves the test clock forward without waiting.
func (clock *fakeClock) Advance(duration time.Duration) {
	clock.now = clock.now.Add(duration)
}

// testConfig creates a valid two-player battle configuration.
func testConfig(clock Clock, resolver TurnResolver) (config Config) {
	config = Config{
		ActionTimeLimit:       time.Minute,
		PresentationTimeLimit: 30 * time.Second,
		Clock:                 clock,
		Resolver:              resolver,
		Players: []PlayerConfig{
			{
				ID: "player-one",
				Team: []PokemonConfig{
					{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50},
					{Species: species.ByID.Ivysaur, Moves: []*moves.Move{moves.ByID.Growl}, Level: 50},
				},
			},
			{
				ID:   "player-two",
				Team: []PokemonConfig{{Species: species.ByID.Charmander, Moves: []*moves.Move{moves.ByID.Ember}, Level: 50}},
			},
		},
	}

	return
}

// noOpResolver returns the state without applying battle effects.
func noOpResolver(state StateSnapshot, actions []PlayerAction) (resolution Resolution, err error) {
	resolution.State = state
	return
}

// requestFor returns the current request for a player.
func requestFor(t *testing.T, battle *Battle, playerID string) (request ActionRequest, found bool) {
	t.Helper()
	for _, candidate := range battle.requestsSnapshot() {
		if candidate.PlayerID == playerID {
			request, found = candidate, true
			return
		}
	}

	t.Fatalf("request for %q was not found", playerID)
	return
}

// submitMove submits one move for a player using that player's current request.
func submitMove(t *testing.T, battle *Battle, playerID string, move *moves.Move, target *PokemonTarget) (ready bool) {
	t.Helper()

	var request ActionRequest
	request, _ = requestFor(t, battle, playerID)

	var err error
	if ready, err = battle.SubmitAction(ActionResponse{
		RequestID: request.RequestID,
		PlayerID:  playerID,
		Action:    Action{Kind: ActionUseMove, Move: move, Target: target},
	}); err != nil {
		t.Fatalf("submit move for %q: %v", playerID, err)
	}

	return
}
