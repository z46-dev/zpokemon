package resolver

import (
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// resolveBide handles Bide's charge turns and its typeless doubled-damage release.
func resolveBide(state *engine.StateSnapshot, pokemon *engine.Pokemon, action engine.PlayerAction, events *[]engine.Event) (handled bool, err error) {
	if action.Action.Move != moves.ByID.Bide {
		return
	}

	handled = true
	if pokemon.Volatile.BideTurns == 0 {
		pokemon.Volatile.BideTurns = 2
		pokemon.Volatile.BideDamage = 0
		pokemon.Volatile.BideSource = engine.PokemonTarget{}
		*events = append(*events, eventFor(engine.EventMoveUsed, action, &action.Actor, 0))
		return
	}

	if pokemon.Volatile.BideTurns > 1 {
		pokemon.Volatile.BideTurns--
		*events = append(*events, eventFor(engine.EventMoveUsed, action, &action.Actor, 0))
		return
	}

	var (
		target   engine.PokemonTarget = pokemon.Volatile.BideSource
		amount   int                  = pokemon.Volatile.BideDamage * 2
		defender *engine.Pokemon
	)

	pokemon.Volatile.BideTurns = 0
	pokemon.Volatile.BideDamage = 0
	pokemon.Volatile.BideSource = engine.PokemonTarget{}
	if amount == 0 || target == (engine.PokemonTarget{}) {
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}

	if defender, err = activePokemon(state, target); err != nil || defender.HP <= 0 {
		err = nil
		*events = append(*events, eventFor(engine.EventMoveFailed, action, nil, 0))
		return
	}

	if defender.Protecting {
		*events = append(*events, eventFor(engine.EventMoveBlocked, action, &target, 0))
		return
	}

	amount = min(amount, defender.HP)
	defender.HP -= amount
	*events = append(*events, engine.Event{Kind: engine.EventMoveUsed, PlayerID: action.PlayerID, PokemonIndex: action.Actor.TeamIndex, Actor: action.Actor, Move: action.Action.Move, Target: &target, Amount: amount, HitCount: 1})
	if defender.HP == 0 {
		*events = append(*events, eventFor(engine.EventPokemonFainted, action, &target, 0))
	}

	return
}
