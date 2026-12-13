package resolver

import (
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// chargeMovePP removes base PP and Pressure's extra cost from the selected move slot.
func chargeMovePP(state *engine.StateSnapshot, pokemon *engine.Pokemon, actor engine.PokemonTarget, moveRef *moves.Move, targets []engine.PokemonTarget, events *[]engine.Event) (canUse bool, err error) {
	if moveRef == moves.ByID.Struggle {
		canUse = true
		return
	}

	if err = pokemon.EnsureMovePP(); err != nil {
		return
	}

	var (
		pp    engine.MovePP
		found bool
	)

	if pp, found = pokemon.MovePPFor(moveRef); !found {
		canUse = true
		return
	}

	if pp.Current <= 0 {
		return
	}

	var context effectContext = effectContext{state: state, pokemon: pokemon, source: actor, move: moveRef, ppCost: 1}
	for _, target := range targets {
		if target.SideID == actor.SideID {
			continue
		}

		var targetPokemon *engine.Pokemon
		if targetPokemon, err = activePokemon(state, target); err != nil {
			return
		}

		context.pokemon, context.target = targetPokemon, target
		dispatchEffects(effectPPCost, &context)
	}

	var depleted bool
	_, depleted = pokemon.DeductPP(moveRef, context.ppCost)
	if depleted {
		recoverDepletedMovePP(pokemon, actor, moveRef, events)
	}

	canUse = true
	return
}

// drainMovePP removes PP through an opponent's move effect and records private PP details.
func drainMovePP(pokemon *engine.Pokemon, target, source engine.PokemonTarget, moveRef *moves.Move, amount int, events *[]engine.Event) (err error) {
	if err = pokemon.EnsureMovePP(); err != nil {
		return
	}

	var (
		drained  int
		depleted bool
	)

	if drained, depleted = pokemon.DeductPP(moveRef, amount); drained == 0 {
		return
	}

	*events = append(*events, engine.Event{Kind: engine.EventPPChanged, Actor: source, Target: &target, Move: moveRef, Amount: -drained})
	if depleted {
		recoverDepletedMovePP(pokemon, target, moveRef, events)
	}

	return
}

// recoverDepletedMovePP dispatches a held PP-restoration berry after a move reaches zero.
func recoverDepletedMovePP(pokemon *engine.Pokemon, target engine.PokemonTarget, moveRef *moves.Move, events *[]engine.Event) {
	if pokemon.HP <= 0 || pokemon.Item == nil || itemSuppressed(pokemon) {
		return
	}

	var context effectContext = effectContext{pokemon: pokemon, target: target, move: moveRef}
	dispatchEffects(effectPPRecovery, &context)
	if context.restored > 0 {
		*events = append(*events, engine.Event{Kind: engine.EventPPChanged, Actor: target, Target: &target, Move: moveRef, Amount: context.restored, Item: context.itemUsed})
		*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: target, Target: &target, Item: context.itemUsed})
	}
}
