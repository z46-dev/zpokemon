package resolver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/species"
	"github.com/z46-dev/zpokemon/engine"
)

// TestCovertCloakSuppressesMoveSecondaryEffects checks the item blocks only secondary move effects.
func TestCovertCloakSuppressesMoveSecondaryEffects(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Sludgebomb, 500, 500, engine.StatSpread{SpecialAttack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	defender.Item = items.ByID.Covertcloak
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Sludgebomb}, fixedRandom{value: 0})
	assert.Empty(t, result.State.Players[1].Team[0].Status)
	assert.Equal(t, items.ByID.Covertcloak, result.State.Players[1].Team[0].Item)
}

// TestProtectivePadsSuppressContactReactions checks item protection from contact abilities.
func TestProtectivePadsSuppressContactReactions(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 150, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Item = items.ByID.Protectivepads
	defender.Ability = abilities.ByID.Roughskin
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{})
	assert.Equal(t, 500, result.State.Players[0].Team[0].HP)
}

// TestLoadedDiceRestrictsStandardMultiHitMovesToFourOrFiveHits checks its shared hit-range modifier.
func TestLoadedDiceRestrictsStandardMultiHitMovesToFourOrFiveHits(t *testing.T) {
	var (
		attacker engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Bulletseed, 500, 500, engine.StatSpread{Attack: 150, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Tackle, 1000, 1000, engine.StatSpread{Attack: 100, Defense: 100, SpecialAttack: 100, SpecialDefense: 100, Speed: 50})
		result   engine.Resolution
	)

	attacker.Item = items.ByID.Loadeddice
	result = resolveOneMove(t, attacker, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Bulletseed}, fixedRandom{value: 1})
	assert.Equal(t, 5, result.Events[0].HitCount)
}
