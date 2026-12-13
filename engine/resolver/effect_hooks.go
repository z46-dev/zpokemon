package resolver

import (
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
	"github.com/z46-dev/zpokemon/engine"
)

type effectPhase uint8

const (
	effectSwitchIn effectPhase = iota
	effectTypeImmunity
	effectResidual
	effectPPCost
	effectPPRecovery
)

type effectContext struct {
	state    *engine.StateSnapshot
	pokemon  *engine.Pokemon
	target   engine.PokemonTarget
	source   engine.PokemonTarget
	events   *[]engine.Event
	move     *moves.Move
	immune   bool
	ppCost   int
	restored int
	itemUsed *items.Item
}

type effectHandler func(*effectContext)

type registeredEffect struct {
	phase   effectPhase
	ability *abilities.Ability
	item    *items.Item
	handler effectHandler
}

var effectRegistry = [...]registeredEffect{
	{phase: effectSwitchIn, ability: abilities.ByID.Intimidate, handler: applyIntimidate},
	{phase: effectTypeImmunity, ability: abilities.ByID.Levitate, handler: applyLevitate},
	{phase: effectResidual, item: items.ByID.Leftovers, handler: applyLeftovers},
	{phase: effectPPCost, ability: abilities.ByID.Pressure, handler: applyPressure},
	{phase: effectPPRecovery, item: items.ByID.Leppaberry, handler: applyLeppaBerry},
	{phase: effectPPRecovery, item: items.ByID.Mysteryberry, handler: applyMysteryBerry},
}

// dispatchEffects runs registered effects for a phase while respecting suppression state.
func dispatchEffects(phase effectPhase, context *effectContext) {
	for _, effect := range effectRegistry {
		if effect.phase != phase {
			continue
		}

		if effect.ability != nil && context.pokemon.Ability == effect.ability && !abilitySuppressed(context.pokemon) {
			effect.handler(context)
		}

		if effect.item != nil && context.pokemon.Item == effect.item && !itemSuppressed(context.pokemon) {
			effect.handler(context)
		}
	}
}

// abilitySuppressed reports whether a volatile effect disables the Pokémon's ability.
func abilitySuppressed(pokemon *engine.Pokemon) (suppressed bool) {
	suppressed = pokemon == nil || pokemon.Volatile.GastroAcid
	return
}

// itemSuppressed reports whether Embargo prevents the held item's effect.
func itemSuppressed(pokemon *engine.Pokemon) (suppressed bool) {
	suppressed = pokemon == nil || pokemon.Volatile.EmbargoTurns > 0
	return
}

// applyIntimidate lowers the Attack of each opposing active Pokémon on entry.
func applyIntimidate(context *effectContext) {
	for playerIndex := range context.state.Players {
		var player *engine.Player = &context.state.Players[playerIndex]
		if player.SideID == context.target.SideID {
			continue
		}

		for _, teamIndex := range player.ActiveIndices {
			var (
				target  engine.PokemonTarget = engine.PokemonTarget{SideID: player.SideID, PlayerID: player.ID, TeamIndex: teamIndex}
				applied moves.StatStages     = applyStatStages(&player.Team[teamIndex], moves.StatStages{Attack: -1})
			)

			if applied.Attack != 0 {
				*context.events = append(*context.events, engine.Event{Kind: engine.EventStatStagesChanged, Actor: context.target, Target: &target, Stages: applied})
			}
		}
	}
}

// applyLevitate grants immunity to Ground-type damaging moves.
func applyLevitate(context *effectContext) {
	if context.move.Type == types.Ground {
		context.immune = true
	}
}

// applyLeftovers restores one sixteenth of maximum HP at the end of the turn.
func applyLeftovers(context *effectContext) {
	if healPokemon(context.pokemon, moves.EffectRatio{Numerator: 1, Denominator: 16}) > 0 {
		*context.events = append(*context.events, engine.Event{Kind: engine.EventHealed, Actor: context.target, Target: &context.target})
	}
}

// applyPressure adds one PP cost when an opponent targets its holder.
func applyPressure(context *effectContext) {
	if context.target.SideID != context.source.SideID {
		context.ppCost++
	}
}

// applyLeppaBerry restores up to ten PP after one of the holder's moves is depleted.
func applyLeppaBerry(context *effectContext) {
	context.restored = context.pokemon.RestorePP(context.move, 10)
	if context.restored > 0 {
		context.itemUsed = context.pokemon.Item
		context.pokemon.Item = nil
	}
}

// applyMysteryBerry restores up to five PP for its historical generation-two effect.
func applyMysteryBerry(context *effectContext) {
	context.restored = context.pokemon.RestorePP(context.move, 5)
	if context.restored > 0 {
		context.itemUsed = context.pokemon.Item
		context.pokemon.Item = nil
	}
}
