package resolver

import (
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/types"
)

type heldTypeEffect struct {
	element types.Type
	gem     bool
}

var heldTypeEffects = map[*items.Item]heldTypeEffect{
	items.ByID.Blankplate:     {element: types.Normal},
	items.ByID.Buggem:         {element: types.Bug, gem: true},
	items.ByID.Bugmemory:      {element: types.Bug},
	items.ByID.Darkgem:        {element: types.Dark, gem: true},
	items.ByID.Darkmemory:     {element: types.Dark},
	items.ByID.Dracoplate:     {element: types.Dragon},
	items.ByID.Dragongem:      {element: types.Dragon, gem: true},
	items.ByID.Dragonmemory:   {element: types.Dragon},
	items.ByID.Dreadplate:     {element: types.Dark},
	items.ByID.Earthplate:     {element: types.Ground},
	items.ByID.Electricgem:    {element: types.Electric, gem: true},
	items.ByID.Electricmemory: {element: types.Electric},
	items.ByID.Fairygem:       {element: types.Fairy, gem: true},
	items.ByID.Fairymemory:    {element: types.Fairy},
	items.ByID.Fightinggem:    {element: types.Fighting, gem: true},
	items.ByID.Fightingmemory: {element: types.Fighting},
	items.ByID.Firegem:        {element: types.Fire, gem: true},
	items.ByID.Firememory:     {element: types.Fire},
	items.ByID.Fistplate:      {element: types.Fighting},
	items.ByID.Flameplate:     {element: types.Fire},
	items.ByID.Flyinggem:      {element: types.Flying, gem: true},
	items.ByID.Flyingmemory:   {element: types.Flying},
	items.ByID.Ghostgem:       {element: types.Ghost, gem: true},
	items.ByID.Ghostmemory:    {element: types.Ghost},
	items.ByID.Grassgem:       {element: types.Grass, gem: true},
	items.ByID.Grassmemory:    {element: types.Grass},
	items.ByID.Groundgem:      {element: types.Ground, gem: true},
	items.ByID.Groundmemory:   {element: types.Ground},
	items.ByID.Icegem:         {element: types.Ice, gem: true},
	items.ByID.Icememory:      {element: types.Ice},
	items.ByID.Icicleplate:    {element: types.Ice},
	items.ByID.Insectplate:    {element: types.Bug},
	items.ByID.Ironplate:      {element: types.Steel},
	items.ByID.Meadowplate:    {element: types.Grass},
	items.ByID.Mindplate:      {element: types.Psychic},
	items.ByID.Normalgem:      {element: types.Normal, gem: true},
	items.ByID.Pixieplate:     {element: types.Fairy},
	items.ByID.Pinkbow:        {element: types.Normal},
	items.ByID.Polkadotbow:    {element: types.Normal},
	items.ByID.Poisongem:      {element: types.Poison, gem: true},
	items.ByID.Poisonmemory:   {element: types.Poison},
	items.ByID.Psychicgem:     {element: types.Psychic, gem: true},
	items.ByID.Psychicmemory:  {element: types.Psychic},
	items.ByID.Rockgem:        {element: types.Rock, gem: true},
	items.ByID.Rockmemory:     {element: types.Rock},
	items.ByID.Skyplate:       {element: types.Flying},
	items.ByID.Splashplate:    {element: types.Water},
	items.ByID.Spookyplate:    {element: types.Ghost},
	items.ByID.Steelgem:       {element: types.Steel, gem: true},
	items.ByID.Steelmemory:    {element: types.Steel},
	items.ByID.Stoneplate:     {element: types.Rock},
	items.ByID.Toxicplate:     {element: types.Poison},
	items.ByID.Watergem:       {element: types.Water, gem: true},
	items.ByID.Watermemory:    {element: types.Water},
	items.ByID.Zapplate:       {element: types.Electric},
	items.ByID.Blackbelt:      {element: types.Fighting},
	items.ByID.Blackglasses:   {element: types.Dark},
	items.ByID.Charcoal:       {element: types.Fire},
	items.ByID.Dragonfang:     {element: types.Dragon},
	items.ByID.Fairyfeather:   {element: types.Fairy},
	items.ByID.Hardstone:      {element: types.Rock},
	items.ByID.Magnet:         {element: types.Electric},
	items.ByID.Metalcoat:      {element: types.Steel},
	items.ByID.Miracleseed:    {element: types.Grass},
	items.ByID.Mysticwater:    {element: types.Water},
	items.ByID.Nevermeltice:   {element: types.Ice},
	items.ByID.Poisonbarb:     {element: types.Poison},
	items.ByID.Sharpbeak:      {element: types.Flying},
	items.ByID.Silkscarf:      {element: types.Normal},
	items.ByID.Silverpowder:   {element: types.Bug},
	items.ByID.Softsand:       {element: types.Ground},
	items.ByID.Spelltag:       {element: types.Ghost},
	items.ByID.Twistedspoon:   {element: types.Psychic},
}

var resistanceBerryTypes = map[*items.Item]types.Type{
	items.ByID.Occaberry:   types.Fire,
	items.ByID.Passhoberry: types.Water,
	items.ByID.Wacanberry:  types.Electric,
	items.ByID.Rindoberry:  types.Grass,
	items.ByID.Yacheberry:  types.Ice,
	items.ByID.Chopleberry: types.Fighting,
	items.ByID.Kebiaberry:  types.Poison,
	items.ByID.Shucaberry:  types.Ground,
	items.ByID.Cobaberry:   types.Flying,
	items.ByID.Payapaberry: types.Psychic,
	items.ByID.Tangaberry:  types.Bug,
	items.ByID.Chartiberry: types.Rock,
	items.ByID.Kasibberry:  types.Ghost,
	items.ByID.Habanberry:  types.Dragon,
	items.ByID.Colburberry: types.Dark,
	items.ByID.Babiriberry: types.Steel,
	items.ByID.Roseliberry: types.Fairy,
	items.ByID.Chilanberry: types.Normal,
}

// heldTypeBoost resolves a held type enhancer to its typed move category.
func heldTypeBoost(item *items.Item) (element types.Type, found bool) {
	var effect heldTypeEffect
	if effect, found = heldTypeEffects[item]; found {
		element = effect.element
	}

	return
}

// isGem reports whether an item is one of the catalog's elemental gems.
func isGem(item *items.Item) (gem bool) {
	var effect heldTypeEffect
	if effect, gem = heldTypeEffects[item]; gem {
		gem = effect.gem
	}

	return
}

// gemBoostsType reports whether an elemental gem matches a move's type.
func gemBoostsType(item *items.Item, element types.Type) (matches bool) {
	var effect heldTypeEffect
	if effect, matches = heldTypeEffects[item]; matches {
		matches = effect.gem && effect.element == element
	}

	return
}

// resistanceBerryMatches maps each type-resist berry to the attack it weakens.
func resistanceBerryMatches(item *items.Item, element types.Type) (matches bool) {
	var resistedType types.Type
	if resistedType, matches = resistanceBerryTypes[item]; matches {
		matches = resistedType == element
	}

	return
}
