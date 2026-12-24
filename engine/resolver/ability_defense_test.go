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

// TestDamageDefensesCoverUnawareWonderGuardAndScrappy checks stage and type immunity families.
func TestDamageDefensesCoverUnawareWonderGuardAndScrappy(t *testing.T) {
	var (
		actor    engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Flamethrower, 500, 500, engine.StatSpread{Attack: 150, SpecialAttack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, SpecialDefense: 100, Speed: 50})
		base     engine.Resolution
		modified engine.Resolution
	)

	actor.Stages.SpecialAttack = 6
	base = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}, fixedRandom{value: 1})
	defender.Ability = abilities.ByID.Unaware
	modified = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}, fixedRandom{value: 1})
	assert.Less(t, damageByPlayer(modified.Events, "p1"), damageByPlayer(base.Events, "p1"))

	defender.Ability = abilities.ByID.Wonderguard
	modified = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Flamethrower}, fixedRandom{value: 1})
	assert.Greater(t, damageByPlayer(modified.Events, "p1"), 0)

	actor = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Brickbreak, 500, 500, engine.StatSpread{Attack: 150, Speed: 100})
	defender = mechanicPokemon(species.ByID.Gengar, moves.ByID.Tackle, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	base = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Brickbreak}, fixedRandom{value: 1})
	actor.Ability = abilities.ByID.Scrappy
	modified = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Brickbreak}, fixedRandom{value: 1})
	assert.Zero(t, damageByPlayer(base.Events, "p1"))
	assert.Greater(t, damageByPlayer(modified.Events, "p1"), 0)
}

// TestMagicGuardRockHeadLiquidOozeAndLifeOrb checks indirect damage and drain interactions.
func TestMagicGuardRockHeadLiquidOozeAndLifeOrb(t *testing.T) {
	var (
		actor    engine.Pokemon = mechanicPokemon(species.ByID.Charmander, moves.ByID.Doubleedge, 300, 500, engine.StatSpread{Attack: 150, Speed: 100})
		defender engine.Pokemon = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	)

	actor.Ability = abilities.ByID.Rockhead

	var result engine.Resolution = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Doubleedge}, fixedRandom{value: 1})
	assert.Equal(t, 300, result.State.Players[0].Team[0].HP)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Speed: 100})
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Speed: 50})
	defender.Status = moves.StatusPoison
	defender.Ability = abilities.ByID.Magicguard
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Swordsdance}, fixedRandom{value: 1})
	assert.Equal(t, 500, result.State.Players[1].Team[0].HP)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Gigadrain, 200, 500, engine.StatSpread{SpecialAttack: 150, Speed: 100})
	defender = mechanicPokemon(species.ByID.Tentacool, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{SpecialDefense: 100, Speed: 50})
	defender.Ability = abilities.ByID.Liquidooze
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Gigadrain}, fixedRandom{value: 1})
	assert.Less(t, result.State.Players[0].Team[0].HP, 200)

	actor = mechanicPokemon(species.ByID.Bulbasaur, moves.ByID.Tackle, 500, 500, engine.StatSpread{Attack: 100, Speed: 100})
	actor.Item = items.ByID.Lifeorb
	actor.Ability = abilities.ByID.Magicguard
	defender = mechanicPokemon(species.ByID.Squirtle, moves.ByID.Swordsdance, 500, 500, engine.StatSpread{Defense: 100, Speed: 50})
	result = resolveOneMove(t, actor, defender, engine.Action{Kind: engine.ActionUseMove, Move: moves.ByID.Tackle}, fixedRandom{value: 1})
	assert.Equal(t, 500, result.State.Players[0].Team[0].HP)
}
