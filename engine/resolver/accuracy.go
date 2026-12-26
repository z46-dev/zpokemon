package resolver

import (
	"fmt"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/engine"
)

// choiceLockActive checks whether a Choice item or Gorilla Tactics locks moves.
func choiceLockActive(pokemon *engine.Pokemon) (active bool) {
	active = pokemon != nil && (!itemSuppressed(pokemon) && (pokemon.Item == items.ByID.Choiceband || pokemon.Item == items.ByID.Choicespecs || pokemon.Item == items.ByID.Choicescarf) || pokemon.Ability == abilities.ByID.Gorillatactics && !abilitySuppressed(pokemon))
	return
}

// moveHits rolls accuracy after applying attacker accuracy and defender evasion stages.
func (resolver *Resolver) moveHits(state *engine.StateSnapshot, attacker, defender *engine.Pokemon, actor, target engine.PokemonTarget, move *moves.Move, events *[]engine.Event) (hit bool, err error) {
	if move.Accuracy < 1 || move.Accuracy > 100 {
		err = fmt.Errorf("move %q has unsupported accuracy %d", move.Name, move.Accuracy)
		return
	}

	if (!abilitySuppressed(attacker) && attacker.Ability == abilities.ByID.Noguard) || (!abilitySuppressed(defender) && defender.Ability == abilities.ByID.Noguard) {
		hit = true
		return
	}

	if defender.TelekinesisTurns > 0 {
		hit = true
		return
	}

	var accuracyRoll int
	if accuracyRoll, err = resolver.randomIntn(100); err != nil {
		return
	}

	var accuracy int = modifiedAccuracy(move.Accuracy, *attacker, *defender, move.IgnoreEvasion)
	if !itemSuppressed(attacker) && attacker.Item == items.ByID.Zoomlens && defender.ActedThisTurn {
		accuracy = min(100, accuracy*120/100)
	}

	if attacker.Item == items.ByID.Micleberry && attacker.HP*4 <= attacker.MaxHP && !itemSuppressed(attacker) {
		accuracy = min(100, accuracy*6/5)

		var consumed *items.Item = removeHeldItem(attacker)
		*events = append(*events, engine.Event{Kind: engine.EventItemConsumed, Actor: actor, Target: &actor, Item: consumed})
	}

	if !abilitySuppressed(defender) && defender.Ability == abilities.ByID.Tangledfeet && defender.ConfusionTurns > 0 {
		accuracy /= 2
	}

	if !abilitySuppressed(defender) && defender.Ability == abilities.ByID.Wonderskin && move.Category == moves.CategoryStatus {
		accuracy = min(accuracy, 50)
	}

	if sideHasAbility(state, actor.SideID, abilities.ByID.Victorystar) {
		accuracy = min(100, accuracy*11/10)
	}

	if !abilitySuppressed(defender) && (defender.Ability == abilities.ByID.Sandveil && effectiveWeather(state) == moves.WeatherSandstorm || defender.Ability == abilities.ByID.Snowcloak && (effectiveWeather(state) == moves.WeatherSnow || effectiveWeather(state) == moves.WeatherHail)) {
		accuracy = accuracy * 4 / 5
	}

	hit = accuracyRoll < accuracy
	return
}
