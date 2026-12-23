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
	effectStatusImmunity
	effectVolatileImmunity
	effectStatusApplied
	effectVolatileApplied
	effectWeatherSet
	effectTerrainSet
)

type effectContext struct {
	state    *engine.StateSnapshot
	pokemon  *engine.Pokemon
	target   engine.PokemonTarget
	source   engine.PokemonTarget
	events   *[]engine.Event
	move     *moves.Move
	status   moves.Status
	volatile moves.VolatileStatus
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
	{phase: effectStatusImmunity, ability: abilities.ByID.Limber, handler: applyStatusImmunity},
	{phase: effectStatusImmunity, ability: abilities.ByID.Insomnia, handler: applyStatusImmunity},
	{phase: effectStatusImmunity, ability: abilities.ByID.Vitalspirit, handler: applyStatusImmunity},
	{phase: effectStatusImmunity, ability: abilities.ByID.Immunity, handler: applyStatusImmunity},
	{phase: effectStatusImmunity, ability: abilities.ByID.Waterveil, handler: applyStatusImmunity},
	{phase: effectStatusImmunity, ability: abilities.ByID.Magmaarmor, handler: applyStatusImmunity},
	{phase: effectVolatileImmunity, ability: abilities.ByID.Owntempo, handler: applyConfusionImmunity},
	{phase: effectStatusApplied, item: items.ByID.Cheriberry, handler: applyStatusBerry},
	{phase: effectStatusApplied, item: items.ByID.Chestoberry, handler: applyStatusBerry},
	{phase: effectStatusApplied, item: items.ByID.Pechaberry, handler: applyStatusBerry},
	{phase: effectStatusApplied, item: items.ByID.Rawstberry, handler: applyStatusBerry},
	{phase: effectStatusApplied, item: items.ByID.Aspearberry, handler: applyStatusBerry},
	{phase: effectStatusApplied, item: items.ByID.Lumberry, handler: applyStatusBerry},
	{phase: effectVolatileApplied, item: items.ByID.Lumberry, handler: applyConfusionBerry},
	{phase: effectVolatileApplied, item: items.ByID.Persimberry, handler: applyConfusionBerry},
	{phase: effectWeatherSet, ability: abilities.ByID.Drizzle, handler: applyWeatherSetter},
	{phase: effectWeatherSet, ability: abilities.ByID.Drought, handler: applyWeatherSetter},
	{phase: effectWeatherSet, ability: abilities.ByID.Sandstream, handler: applyWeatherSetter},
	{phase: effectWeatherSet, ability: abilities.ByID.Snowwarning, handler: applyWeatherSetter},
	{phase: effectWeatherSet, ability: abilities.ByID.Desolateland, handler: applyWeatherSetter},
	{phase: effectWeatherSet, ability: abilities.ByID.Primordialsea, handler: applyWeatherSetter},
	{phase: effectWeatherSet, ability: abilities.ByID.Deltastream, handler: applyWeatherSetter},
	{phase: effectTerrainSet, ability: abilities.ByID.Electricsurge, handler: applyTerrainSetter},
	{phase: effectTerrainSet, ability: abilities.ByID.Grassysurge, handler: applyTerrainSetter},
	{phase: effectTerrainSet, ability: abilities.ByID.Mistysurge, handler: applyTerrainSetter},
	{phase: effectTerrainSet, ability: abilities.ByID.Psychicsurge, handler: applyTerrainSetter},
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

// applyStatusImmunity blocks the major status matched by a defensive ability.
func applyStatusImmunity(context *effectContext) {
	switch context.pokemon.Ability {
	case abilities.ByID.Limber:
		context.immune = context.status == moves.StatusParalysis
	case abilities.ByID.Insomnia, abilities.ByID.Vitalspirit:
		context.immune = context.status == moves.StatusSleep
	case abilities.ByID.Immunity:
		context.immune = context.status == moves.StatusPoison || context.status == moves.StatusToxic
	case abilities.ByID.Waterveil:
		context.immune = context.status == moves.StatusBurn
	case abilities.ByID.Magmaarmor:
		context.immune = context.status == moves.StatusFreeze
	}
}

// applyConfusionImmunity blocks confusion for a holder with Own Tempo.
func applyConfusionImmunity(context *effectContext) {
	context.immune = context.volatile == moves.VolatileConfusion
}

// applyStatusBerry cures the major status assigned to its matching held berry.
func applyStatusBerry(context *effectContext) {
	if context.status == "" || !statusBerryMatches(context.pokemon.Item, context.status) {
		return
	}

	var consumed *items.Item = context.pokemon.Item
	context.pokemon.Status = ""
	context.pokemon.SleepTurns = 0
	context.pokemon.ToxicTurns = 0
	context.pokemon.Item = nil
	*context.events = append(*context.events,
		engine.Event{Kind: engine.EventStatusChanged, Actor: context.target, Target: &context.target},
		engine.Event{Kind: engine.EventItemConsumed, Actor: context.target, Target: &context.target, Item: consumed},
	)
}

// statusBerryMatches reports whether a status berry cures the applied condition.
func statusBerryMatches(item *items.Item, status moves.Status) (matches bool) {
	switch item {
	case items.ByID.Cheriberry:
		matches = status == moves.StatusParalysis
	case items.ByID.Chestoberry:
		matches = status == moves.StatusSleep
	case items.ByID.Pechaberry:
		matches = status == moves.StatusPoison || status == moves.StatusToxic
	case items.ByID.Rawstberry:
		matches = status == moves.StatusBurn
	case items.ByID.Aspearberry:
		matches = status == moves.StatusFreeze
	case items.ByID.Lumberry:
		matches = status != ""
	}

	return
}

// applyConfusionBerry cures confusion and consumes Lum or Persim Berry.
func applyConfusionBerry(context *effectContext) {
	if context.volatile != moves.VolatileConfusion || context.pokemon.ConfusionTurns == 0 {
		return
	}

	var consumed *items.Item = context.pokemon.Item
	context.pokemon.ConfusionTurns = 0
	context.pokemon.Item = nil
	*context.events = append(*context.events,
		engine.Event{Kind: engine.EventVolatileChanged, Actor: context.target, Target: &context.target, Volatile: moves.VolatileConfusion},
		engine.Event{Kind: engine.EventItemConsumed, Actor: context.target, Target: &context.target, Item: consumed},
	)
}

// applyWeatherSetter runs a weather-setting ability when its holder enters battle.
func applyWeatherSetter(context *effectContext) {
	applyWeatherAbility(context.state, context.pokemon, context.target, context.events)
}

// applyTerrainSetter runs a terrain-setting ability when its holder enters battle.
func applyTerrainSetter(context *effectContext) {
	applyTerrainAbility(context.state, context.pokemon, context.target, context.events)
}
