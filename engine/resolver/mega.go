package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/engine"
)

// applyMegaEvolutions resolves every chosen Mega Evolution before move ordering.
func (resolver *Resolver) applyMegaEvolutions(state *engine.StateSnapshot, actions []engine.PlayerAction, events *[]engine.Event) (err error) {
	for _, action := range actions {
		if !action.Action.MegaEvolve {
			continue
		}

		if action.Action.Kind != engine.ActionUseMove || action.Action.Move == nil {
			err = fmt.Errorf("Mega Evolution requires a move action")
			return
		}

		var pokemon *engine.Pokemon
		if pokemon, err = activePokemon(state, action.Actor); err != nil {
			return
		}

		if err = resolver.megaEvolve(state, pokemon, action.Actor, events); err != nil {
			return
		}
	}

	return
}

// megaEvolve changes the combatant to its stone-linked form before the turn's moves.
func (resolver *Resolver) megaEvolve(state *engine.StateSnapshot, pokemon *engine.Pokemon, target engine.PokemonTarget, events *[]engine.Event) (err error) {
	if !resolver.rules.MegaEvolutionEnabled() {
		err = fmt.Errorf("Mega Evolution is disabled by regulation")
		return
	}

	var sideIndex int = -1
	for index := range state.Sides {
		if state.Sides[index].ID == target.SideID {
			sideIndex = index
			break
		}
	}

	if sideIndex < 0 || state.Sides[sideIndex].MegaEvolutionUsed {
		err = fmt.Errorf("side has already used Mega Evolution")
		return
	}

	var form = engine.MegaFormFor(pokemon.Species, pokemon.Item)
	if form == nil {
		err = fmt.Errorf("held item does not enable a Mega form")
		return
	}

	var stats engine.StatSpread
	if stats, err = engine.CalculateStats(form, pokemon.Level, pokemon.StatAlignment, pokemon.EVs, pokemon.IVs, pokemon.StatPoints, resolver.rules.StatMode()); err != nil {
		return
	}

	pokemon.Species = form
	pokemon.Types = append(pokemon.Types[:0], form.Types...)
	pokemon.Stats = stats
	pokemon.MaxHP = stats.HP

	if pokemon.HP > pokemon.MaxHP {
		pokemon.HP = pokemon.MaxHP
	}

	if form.Abilities.Primary != nil {
		pokemon.Ability = form.Abilities.Primary
	}

	state.Sides[sideIndex].MegaEvolutionUsed = true
	*events = append(*events, engine.Event{Kind: engine.EventMegaEvolved, Actor: target, Target: &target})
	return
}
