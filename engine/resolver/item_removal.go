package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// removeHeldItem clears a held item and records Unburden activation when applicable.
func removeHeldItem(pokemon *engine.Pokemon) (item *items.Item) {
	if pokemon == nil || pokemon.Item == nil {
		return
	}

	item = pokemon.Item
	pokemon.Item = nil
	if pokemon.Ability == abilities.ByID.Multitype && pokemon.Species != nil && pokemon.Species.BaseSpecies != nil {
		pokemon.Species = pokemon.Species.BaseSpecies
		pokemon.Types = append(pokemon.Types[:0], pokemon.Species.Types...)
	}

	if pokemon.Ability == abilities.ByID.Unburden && !abilitySuppressed(pokemon) {
		pokemon.UnburdenActive = true
	}

	return
}

// eatHeldBerry records a berry for Harvest and removes it from its holder.
func eatHeldBerry(pokemon *engine.Pokemon) (item *items.Item) {
	if pokemon != nil && pokemon.Item != nil && pokemon.Item.IsBerry {
		pokemon.LastEatenBerry = pokemon.Item
	}

	item = removeHeldItem(pokemon)
	return
}

// heldItemCanBeRemoved checks whether a move may remove a held item.
func heldItemCanBeRemoved(holder, attacker *engine.Pokemon) (removable bool) {
	if holder == nil || holder.Item == nil || holder.Item.CannotBeRemoved {
		return
	}

	if attacker != nil && (engine.MegaFormFor(holder.Species, holder.Item) != nil || engine.MegaFormFor(attacker.Species, holder.Item) != nil) {
		return
	}

	removable = holder.Ability != abilities.ByID.Stickyhold || abilitySuppressed(holder)
	return
}

// applyKnockOff removes a target's item after Knock Off deals direct HP damage.
func applyKnockOff(attacker, defender *engine.Pokemon, action engine.PlayerAction, target engine.PokemonTarget, events *[]engine.Event) {
	if action.Action.Move != moves.ByID.Knockoff || attacker.HP <= 0 || defender.HP <= 0 || !heldItemCanBeRemoved(defender, attacker) {
		return
	}

	var removed *items.Item = removeHeldItem(defender)
	*events = append(*events, engine.Event{Kind: engine.EventItemRemoved, Actor: target, Target: &target, Move: action.Action.Move, Item: removed})
}
