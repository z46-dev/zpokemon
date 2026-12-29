package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/regulation"
)

// TestNewBattleCreatesSimultaneousRequests checks initial requests and available choices.
func TestNewBattleCreatesSimultaneousRequests(t *testing.T) {
	var (
		clock  *fakeClock = &fakeClock{now: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)}
		config Config     = testConfig(clock, TurnResolverFunc(noOpResolver))
		battle *Battle
		err    error
	)

	if battle, err = NewBattle(config); err != nil {
		t.Fatalf("create battle: %v", err)
	}

	var (
		requests []ActionRequest = battle.requestsSnapshot()
		first    ActionRequest
		second   ActionRequest
	)

	first, _ = requestFor(t, battle, "player-one")
	second, _ = requestFor(t, battle, "player-two")
	assert.Len(t, requests, 2)

	assert.Equal(t, first.Deadline, second.Deadline)
	assert.Equal(t, time.Minute, first.Deadline.Sub(clock.Now()))

	assert.Equal(t, uint64(1), first.Turn)
	assert.Equal(t, uint64(1), second.Turn)

	assert.Equal(t, "Bulbasaur", first.Active.Species.Name)
	assert.Equal(t, []int{1}, first.Switches)

	assert.Equal(t, "Charmander", second.Active.Species.Name)
	assert.Empty(t, second.Switches)
}

// TestSubmitActionRejectsSecondMegaWithoutClosingTheActionWindow checks a recoverable multi-slot choice conflict.
func TestSubmitActionRejectsSecondMegaWithoutClosingTheActionWindow(t *testing.T) {
	var (
		rules         *regulation.Regulation
		config        Config
		battle        *Battle
		requestBySlot map[int]ActionRequest = make(map[int]ActionRequest)
		err           error
	)
	if rules, err = regulation.NewRegulation().SetFormat(regulation.DoublesFormat()).EnableMegaEvolution().Build(); !assert.NoError(t, err) {
		return
	}
	config = Config{
		Clock: &fakeClock{now: time.Now()}, Resolver: TurnResolverFunc(noOpResolver), Regulation: rules,
		Players: []PlayerConfig{
			{ID: "player-one", Team: []PokemonConfig{
				{Species: species.ByID.Charizard, Moves: []*moves.Move{moves.ByID.Flamethrower}, Item: items.ByID.Charizarditey, Level: 50},
				{Species: species.ByID.Metagross, Moves: []*moves.Move{moves.ByID.Meteormash}, Item: items.ByID.Metagrossite, Level: 50},
				{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50},
			}},
			{ID: "player-two", Team: []PokemonConfig{
				{Species: species.ByID.Squirtle, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50},
				{Species: species.ByID.Charmander, Moves: []*moves.Move{moves.ByID.Ember}, Level: 50},
				{Species: species.ByID.Bulbasaur, Moves: []*moves.Move{moves.ByID.Tackle}, Level: 50},
			}},
		},
	}
	if battle, err = NewBattle(config); !assert.NoError(t, err) {
		return
	}
	for _, request := range battle.requestsSnapshot() {
		if request.PlayerID == "player-one" {
			requestBySlot[request.Actor.TeamIndex] = request
		}
	}

	var ready bool
	ready, err = battle.SubmitAction(ActionResponse{
		RequestID: requestBySlot[0].RequestID, PlayerID: "player-one",
		Action: Action{Kind: ActionUseMove, Move: moves.ByID.Flamethrower, MegaEvolve: true},
	})
	if !assert.NoError(t, err) {
		return
	}
	assert.False(t, ready)

	_, err = battle.SubmitAction(ActionResponse{
		RequestID: requestBySlot[1].RequestID, PlayerID: "player-one",
		Action: Action{Kind: ActionUseMove, Move: moves.ByID.Meteormash, MegaEvolve: true},
	})
	assert.ErrorContains(t, err, "already selected Mega Evolution")

	_, err = battle.SubmitAction(ActionResponse{
		RequestID: requestBySlot[1].RequestID, PlayerID: "player-one",
		Action: Action{Kind: ActionUseMove, Move: moves.ByID.Meteormash},
	})
	assert.NoError(t, err)
}

// TestAvailableMovesAppliesVolatileLocks checks request choices for Taunt, Disable, Encore, and Torment.
func TestAvailableMovesAppliesVolatileLocks(t *testing.T) {
	var pokemon Pokemon = Pokemon{Moves: []*moves.Move{moves.ByID.Tackle, moves.ByID.Recover, moves.ByID.Bite}}
	pokemon.Volatile.TauntTurns = 1
	assert.Equal(t, []*moves.Move{moves.ByID.Tackle, moves.ByID.Bite}, availableMoves(pokemon))

	pokemon.Volatile.TauntTurns = 0
	pokemon.Volatile.DisableTurns = 1
	pokemon.Volatile.DisabledMove = moves.ByID.Tackle
	assert.Equal(t, []*moves.Move{moves.ByID.Recover, moves.ByID.Bite}, availableMoves(pokemon))

	pokemon.Volatile.DisableTurns = 0
	pokemon.Volatile.DisabledMove = nil
	pokemon.Volatile.EncoreTurns = 1
	pokemon.Volatile.EncoreMove = moves.ByID.Recover
	assert.Equal(t, []*moves.Move{moves.ByID.Recover}, availableMoves(pokemon))

	pokemon.Volatile.EncoreTurns = 0
	pokemon.Volatile.EncoreMove = nil
	pokemon.Volatile.Tormented = true
	pokemon.LastMove = moves.ByID.Tackle
	assert.Equal(t, []*moves.Move{moves.ByID.Recover, moves.ByID.Bite}, availableMoves(pokemon))
	pokemon.Moves = []*moves.Move{moves.ByID.Tackle}
	assert.Equal(t, []*moves.Move{moves.ByID.Struggle}, availableMoves(pokemon))
}

// TestPartialTrapRemovesSwitchChoicesAndRejectsSwitching checks the binding condition's action restriction.
func TestPartialTrapRemovesSwitchChoicesAndRejectsSwitching(t *testing.T) {
	var (
		clock  *fakeClock = &fakeClock{now: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)}
		battle *Battle
		err    error
	)

	if battle, err = NewBattle(testConfig(clock, TurnResolverFunc(noOpResolver))); err != nil {
		t.Fatalf("create battle: %v", err)
	}

	battle.state.Players[0].Team[0].PartialTrapTurns = 2
	battle.startActionWindow(clock.Now())

	var request ActionRequest
	request, _ = requestFor(t, battle, "player-one")
	assert.Empty(t, request.Switches)
	_, err = battle.SubmitAction(ActionResponse{
		RequestID: request.RequestID, PlayerID: "player-one", Action: Action{Kind: ActionSwitch, SwitchTo: 1},
	})

	assert.ErrorContains(t, err, "trapped")
	battle.state.Players[0].Team[0].PartialTrapTurns = 0
	battle.state.Players[0].Team[0].Ingrained = true
	battle.startActionWindow(clock.Now())
	request, _ = requestFor(t, battle, "player-one")
	assert.Empty(t, request.Switches)
	_, err = battle.SubmitAction(ActionResponse{
		RequestID: request.RequestID, PlayerID: "player-one", Action: Action{Kind: ActionSwitch, SwitchTo: 1},
	})

	assert.ErrorContains(t, err, "rooted")
}

// TestNewBattleRejectsInvalidSetup checks required resolver, player count, and team validation.
func TestNewBattleRejectsInvalidSetup(t *testing.T) {
	var (
		clock  *fakeClock = &fakeClock{now: time.Now()}
		config Config     = testConfig(clock, TurnResolverFunc(noOpResolver))
		err    error
	)

	config.Resolver = nil
	_, err = NewBattle(config)
	assert.Error(t, err)

	config = testConfig(clock, TurnResolverFunc(noOpResolver))
	config.Players = config.Players[:1]
	_, err = NewBattle(config)
	assert.Error(t, err)

	config = testConfig(clock, TurnResolverFunc(noOpResolver))
	config.Players[0].Team[0].Level = 0
	_, err = NewBattle(config)
	assert.Error(t, err)
}

// TestSubmitActionValidatesChoicesAndPreservesPlayerOrder checks action validation and ordering.
func TestSubmitActionValidatesChoicesAndPreservesPlayerOrder(t *testing.T) {
	var (
		battle *Battle
		err    error
	)

	if battle, err = NewBattle(testConfig(&fakeClock{now: time.Now()}, TurnResolverFunc(noOpResolver))); err != nil {
		t.Fatalf("create battle: %v", err)
	}

	var firstRequest ActionRequest
	firstRequest, _ = requestFor(t, battle, "player-one")
	_, err = battle.SubmitAction(ActionResponse{
		RequestID: firstRequest.RequestID,
		PlayerID:  "player-one",
		Action:    Action{Kind: ActionUseMove, Move: moves.ByID.Growl},
	})

	assert.Error(t, err)

	_, err = battle.SubmitAction(ActionResponse{
		RequestID: firstRequest.RequestID + 1,
		PlayerID:  "player-one",
		Action:    Action{Kind: ActionUseMove, Move: moves.ByID.Tackle},
	})

	assert.Error(t, err)

	var ready bool
	ready = submitMove(t, battle, "player-two", moves.ByID.Ember, nil)
	assert.False(t, ready)

	ready, err = battle.SubmitAction(ActionResponse{
		RequestID: firstRequest.RequestID,
		PlayerID:  "player-one",
		Action: Action{
			Kind:   ActionUseMove,
			Move:   moves.ByID.Tackle,
			Target: &PokemonTarget{PlayerID: "player-two", TeamIndex: 0},
		},
	})

	assert.NoError(t, err)
	assert.True(t, ready)

	_, err = battle.SubmitAction(ActionResponse{
		RequestID: firstRequest.RequestID,
		PlayerID:  "player-one",
		Action:    Action{Kind: ActionUseMove, Move: moves.ByID.Tackle},
	})

	assert.Error(t, err)

	var actions []PlayerAction
	if actions, err = battle.pendingActions(); err != nil {
		t.Fatalf("get pending actions: %v", err)
	}

	assert.Len(t, actions, 2)
	assert.Equal(t, "player-one", actions[0].PlayerID)
	assert.Equal(t, "player-two", actions[1].PlayerID)
}

// TestResolveTurnCommitsStateAndWaitsForPresentation checks resolver output and acknowledgements.
func TestResolveTurnCommitsStateAndWaitsForPresentation(t *testing.T) {
	var (
		resolver TurnResolverFunc = func(state StateSnapshot, actions []PlayerAction) (resolution Resolution, err error) {
			state.Players[0].Team[0].HP -= 4
			resolution.State = state
			resolution.Events = []Event{{Kind: EventMoveUsed, PlayerID: "player-two", Move: moves.ByID.Tackle, Amount: 4}}
			return
		}
		battle *Battle
		err    error
	)

	if battle, err = NewBattle(testConfig(&fakeClock{now: time.Now()}, resolver)); err != nil {
		t.Fatalf("create battle: %v", err)
	}

	submitMove(t, battle, "player-one", moves.ByID.Tackle, nil)
	submitMove(t, battle, "player-two", moves.ByID.Ember, nil)

	var result TurnResult
	if result, err = battle.resolveTurn(); err != nil {
		t.Fatalf("resolve turn: %v", err)
	}

	assert.Len(t, result.Events, 1)
	assert.Equal(t, 4, result.Events[0].Amount)

	var (
		state StateSnapshot
		phase Phase
	)

	state, phase, _ = battle.snapshot()
	assert.Equal(t, PhaseAwaitingPresentation, phase)
	assert.Equal(t, 116, state.Players[0].Team[0].HP)

	state.Players[0].Team[0].HP = 1
	var confirmed StateSnapshot
	confirmed, _, _ = battle.snapshot()
	assert.Equal(t, 116, confirmed.Players[0].Team[0].HP)

	var update Update
	update, err = battle.acknowledgePresentation("player-one", 1)
	assert.NoError(t, err)
	assert.Equal(t, PhaseAwaitingPresentation, update.Phase)

	update, err = battle.acknowledgePresentation("player-two", 1)
	assert.NoError(t, err)
	assert.Equal(t, PhaseAwaitingActions, update.Phase)
	assert.Len(t, update.Requests, 2)

	assert.Equal(t, uint64(2), update.Requests[0].Turn)
	assert.Equal(t, uint64(2), update.Requests[1].Turn)
}
