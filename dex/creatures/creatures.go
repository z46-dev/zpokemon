// Package creatures provides static data, iteration, and lookups for Pokémon species.
//
// Iterate over the built-in catalog with Pokedex.All, or create a separate
// catalog with NewCatalog and add creatures to it.
package creatures

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/z46-dev/zpokemon/dex/abilities"
	"github.com/z46-dev/zpokemon/dex/items"
	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
)

type (
	// Type aliases dex.Type for convenience when working with creature records.
	Type = types.Type

	// BaseStats contains a creature's six base stats.
	BaseStats struct {
		HP             int `json:"hp"`
		Attack         int `json:"attack"`
		Defense        int `json:"defense"`
		SpecialAttack  int `json:"specialAttack"`
		SpecialDefense int `json:"specialDefense"`
		Speed          int `json:"speed"`
	}

	// AbilitySlots contains the abilities assigned to a creature by Showdown.
	AbilitySlots struct {
		Primary   *abilities.Ability `json:"primary,omitempty"`
		Secondary *abilities.Ability `json:"secondary,omitempty"`
		Hidden    *abilities.Ability `json:"hidden,omitempty"`
		Special   *abilities.Ability `json:"special,omitempty"`
	}

	// GenderRatio stores the fraction of female and male creatures.
	GenderRatio struct {
		Female float64 `json:"female"`
		Male   float64 `json:"male"`
	}

	// Creature contains the battle-relevant data currently tracked for a species.
	Creature struct {
		ID               string             `json:"id"`
		Number           int                `json:"number"`
		Name             string             `json:"name"`
		Types            []types.Type       `json:"types"`
		Abilities        AbilitySlots       `json:"-"`
		BaseStats        BaseStats          `json:"baseStats"`
		GenderRatio      GenderRatio        `json:"genderRatio,omitempty"`
		HeightM          float64            `json:"heightm,omitempty"`
		WeightKG         float64            `json:"weightkg,omitempty"`
		Color            string             `json:"color,omitempty"`
		EggGroups        []string           `json:"eggGroups,omitempty"`
		BaseSpecies      *Creature          `json:"-"`
		Forme            string             `json:"forme,omitempty"`
		BaseForme        string             `json:"baseForme,omitempty"`
		OtherFormes      []*Creature        `json:"-"`
		FormeOrder       []*Creature        `json:"-"`
		CosmeticFormes   []*Creature        `json:"-"`
		Prevo            *Creature          `json:"-"`
		Evos             []*Creature        `json:"-"`
		EvoLevel         int                `json:"evoLevel,omitempty"`
		EvoType          string             `json:"evoType,omitempty"`
		EvoItem          *items.Item        `json:"-"`
		EvoMove          *moves.Move        `json:"-"`
		EvoCondition     string             `json:"evoCondition,omitempty"`
		EvoRegion        string             `json:"evoRegion,omitempty"`
		Gender           string             `json:"gender,omitempty"`
		Gen              int                `json:"gen,omitempty"`
		Tier             string             `json:"tier,omitempty"`
		RequiredItem     *items.Item        `json:"-"`
		RequiredItems    []*items.Item      `json:"-"`
		RequiredAbility  *abilities.Ability `json:"-"`
		RequiredMove     *moves.Move        `json:"-"`
		ChangesFrom      *Creature          `json:"-"`
		BattleOnly       json.RawMessage    `json:"battleOnly,omitempty"`
		IsNonstandard    json.RawMessage    `json:"isNonstandard,omitempty"`
		CanGigantamax    json.RawMessage    `json:"canGigantamax,omitempty"`
		PlaceholderFor   string             `json:"placeholderFor,omitempty"`
		Tags             []string           `json:"tags,omitempty"`
		Mother           string             `json:"mother,omitempty"`
		CanHatch         bool               `json:"canHatch,omitempty"`
		MaxHP            int                `json:"maxHP,omitempty"`
		IsCosmeticForme  bool               `json:"isCosmeticForme,omitempty"`
		CannotDynamax    bool               `json:"cannotDynamax,omitempty"`
		RequiredTeraType string             `json:"requiredTeraType,omitempty"`
		ShowdownData     json.RawMessage    `json:"showdownData,omitempty"`
	}

	// Catalog stores creatures with indexes for iteration and lookup.
	Catalog struct {
		creatures []*Creature
		byNumber  map[int]*Creature
		byID      map[string]*Creature
		byName    map[string]*Creature
	}
)

type creatureRecord Creature

// MarshalJSON writes direct references as their stable Showdown names and IDs.
func (creature *Creature) MarshalJSON() (data []byte, err error) {
	type encodedCreature struct {
		*creatureRecord
		Abilities       map[string]string `json:"abilities"`
		BaseSpecies     string            `json:"baseSpecies,omitempty"`
		OtherFormes     []string          `json:"otherFormes,omitempty"`
		FormeOrder      []string          `json:"formeOrder,omitempty"`
		CosmeticFormes  []string          `json:"cosmeticFormes,omitempty"`
		Prevo           string            `json:"prevo,omitempty"`
		Evos            []string          `json:"evos,omitempty"`
		EvoItem         string            `json:"evoItem,omitempty"`
		EvoMove         string            `json:"evoMove,omitempty"`
		RequiredItem    string            `json:"requiredItem,omitempty"`
		RequiredItems   []string          `json:"requiredItems,omitempty"`
		RequiredAbility string            `json:"requiredAbility,omitempty"`
		RequiredMove    string            `json:"requiredMove,omitempty"`
		ChangesFrom     string            `json:"changesFrom,omitempty"`
	}
	if creature == nil {
		err = fmt.Errorf("cannot marshal a nil creature")
		return
	}
	data, err = json.Marshal(encodedCreature{
		creatureRecord:  (*creatureRecord)(creature),
		Abilities:       abilityNames(creature.Abilities),
		BaseSpecies:     creatureName(creature.BaseSpecies),
		OtherFormes:     creatureNames(creature.OtherFormes),
		FormeOrder:      creatureNames(creature.FormeOrder),
		CosmeticFormes:  creatureNames(creature.CosmeticFormes),
		Prevo:           creatureID(creature.Prevo),
		Evos:            creatureIDs(creature.Evos),
		EvoItem:         itemName(creature.EvoItem),
		EvoMove:         moveName(creature.EvoMove),
		RequiredItem:    itemName(creature.RequiredItem),
		RequiredItems:   itemNames(creature.RequiredItems),
		RequiredAbility: abilityName(creature.RequiredAbility),
		RequiredMove:    moveName(creature.RequiredMove),
		ChangesFrom:     creatureName(creature.ChangesFrom),
	})
	return
}

// UnmarshalJSON resolves serialized relationships to generated catalog pointers.
func (creature *Creature) UnmarshalJSON(data []byte) (err error) {
	type relationships struct {
		Abilities       map[string]string `json:"abilities"`
		BaseSpecies     string            `json:"baseSpecies"`
		OtherFormes     []string          `json:"otherFormes"`
		FormeOrder      []string          `json:"formeOrder"`
		CosmeticFormes  []string          `json:"cosmeticFormes"`
		Prevo           string            `json:"prevo"`
		Evos            []string          `json:"evos"`
		EvoItem         string            `json:"evoItem"`
		EvoMove         string            `json:"evoMove"`
		RequiredItem    string            `json:"requiredItem"`
		RequiredItems   []string          `json:"requiredItems"`
		RequiredAbility string            `json:"requiredAbility"`
		RequiredMove    string            `json:"requiredMove"`
		ChangesFrom     string            `json:"changesFrom"`
	}

	var (
		record creatureRecord
		refs   relationships
	)

	if err = json.Unmarshal(data, &record); err != nil {
		return
	}

	if err = json.Unmarshal(data, &refs); err != nil {
		return
	}

	*creature = Creature(record)
	creature.Abilities = resolveAbilitySlots(refs.Abilities)
	creature.BaseSpecies = findCreature(refs.BaseSpecies)
	creature.OtherFormes = findCreatures(refs.OtherFormes)
	creature.FormeOrder = findCreatures(refs.FormeOrder)
	creature.CosmeticFormes = findCreatures(refs.CosmeticFormes)
	creature.Prevo = findCreature(refs.Prevo)
	creature.Evos = findCreatures(refs.Evos)
	creature.EvoItem = findItem(refs.EvoItem)
	creature.EvoMove = findMove(refs.EvoMove)
	creature.RequiredItem = findItem(refs.RequiredItem)
	creature.RequiredItems = findItems(refs.RequiredItems)
	creature.RequiredAbility = findAbility(refs.RequiredAbility)
	creature.RequiredMove = findMove(refs.RequiredMove)
	creature.ChangesFrom = findCreature(refs.ChangesFrom)
	return
}

// NewCatalog creates an empty creature catalog.
func NewCatalog() (catalog *Catalog) {
	catalog = &Catalog{
		byNumber: make(map[int]*Creature),
		byID:     make(map[string]*Creature),
		byName:   make(map[string]*Creature),
	}

	return
}

// Add stores a creature pointer in the catalog and both indexes.
func (catalog *Catalog) Add(creature *Creature) (err error) {
	if catalog == nil {
		err = fmt.Errorf("cannot add a creature to a nil catalog")
		return
	}

	if creature == nil {
		err = fmt.Errorf("cannot add a nil creature")
		return
	}

	if strings.TrimSpace(creature.Name) == "" {
		err = fmt.Errorf("creature must have a name")
		return
	}

	var (
		id     string = creature.ID
		name   string = normalizeName(creature.Name)
		exists bool
	)

	if id == "" {
		id = name
	}

	if _, exists = catalog.byID[id]; exists {
		err = fmt.Errorf("creature ID %q already exists", id)
		return
	}

	if _, exists = catalog.byName[name]; exists {
		err = fmt.Errorf("creature name %q already exists", creature.Name)
		return
	}

	if isBaseForm(creature) && creature.Number > 0 {
		if _, exists = catalog.byNumber[creature.Number]; exists {
			err = fmt.Errorf("base creature number %d already exists", creature.Number)
			return
		}
	}

	if catalog.byNumber == nil {
		catalog.byNumber = make(map[int]*Creature)
	}

	if catalog.byID == nil {
		catalog.byID = make(map[string]*Creature)
	}

	if catalog.byName == nil {
		catalog.byName = make(map[string]*Creature)
	}

	catalog.creatures = append(catalog.creatures, creature)
	if isBaseForm(creature) && creature.Number > 0 {
		catalog.byNumber[creature.Number] = creature
	}

	catalog.byID[id] = creature
	catalog.byName[name] = creature
	return
}

// ByID finds a creature by its Showdown ID.
func (catalog *Catalog) ByID(id string) (creature *Creature, found bool) {
	if catalog == nil {
		return
	}

	creature, found = catalog.byID[normalizeName(id)]
	return
}

// FormsByNumber returns all base and alternate forms with a National Pokédex number.
func (catalog *Catalog) FormsByNumber(number int) (creatures []*Creature) {
	for _, creature := range catalog.creatures {
		if creature.Number == number {
			creatures = append(creatures, creature)
		}
	}

	return
}

// All returns the catalog's creatures in insertion order.
func (catalog *Catalog) All() (creatures []*Creature) {
	creatures = append([]*Creature(nil), catalog.creatures...)
	return
}

// ByName finds a creature by its name, ignoring surrounding whitespace and case.
func (catalog *Catalog) ByName(name string) (creature *Creature, found bool) {
	if catalog == nil {
		return
	}

	creature, found = catalog.byName[normalizeName(name)]
	return
}

// ByNumber finds a creature by its National Pokédex number.
func (catalog *Catalog) ByNumber(number int) (creature *Creature, found bool) {
	if catalog == nil {
		return
	}

	creature, found = catalog.byNumber[number]
	return
}

// Creates a catalog for the checked-in generated species data.
func newCatalog(creatures ...*Creature) (catalog *Catalog) {
	catalog = NewCatalog()
	for _, creature := range creatures {
		var err error
		if err = catalog.Add(creature); err != nil {
			panic(err)
		}
	}

	return
}

// Normalizes lookup names without changing the display name stored on a creature.
func normalizeName(name string) (normalized string) {
	normalized = strings.ToLower(strings.TrimSpace(name))
	return
}

// Serializes ability pointers using Showdown's ability slot keys and display names.
func abilityNames(slots AbilitySlots) (names map[string]string) {
	names = make(map[string]string)
	if slots.Primary != nil {
		names["0"] = slots.Primary.Name
	}

	if slots.Secondary != nil {
		names["1"] = slots.Secondary.Name
	}

	if slots.Hidden != nil {
		names["H"] = slots.Hidden.Name
	}

	if slots.Special != nil {
		names["S"] = slots.Special.Name
	}

	return
}

// Resolves serialized ability slot names to ability pointers.
func resolveAbilitySlots(names map[string]string) (slots AbilitySlots) {
	for slot, name := range names {
		ability, _ := abilities.AbilityDex.ByName(name)
		switch slot {
		case "0":
			slots.Primary = ability
		case "1":
			slots.Secondary = ability
		case "H":
			slots.Hidden = ability
		case "S":
			slots.Special = ability
		}
	}

	return
}

// Returns a creature's stable display name when a reference is present.
func creatureName(creature *Creature) (name string) {
	if creature != nil {
		name = creature.Name
	}

	return
}

// Returns a creature's stable Showdown ID when a reference is present.
func creatureID(creature *Creature) (id string) {
	if creature != nil {
		id = creature.ID
	}

	return
}

// Converts creature references to display names.
func creatureNames(creatures []*Creature) (names []string) {
	for _, creature := range creatures {
		if creature != nil {
			names = append(names, creature.Name)
		}
	}

	return
}

// Converts creature references to Showdown IDs.
func creatureIDs(creatures []*Creature) (ids []string) {
	for _, creature := range creatures {
		if creature != nil {
			ids = append(ids, creature.ID)
		}
	}

	return
}

// Resolves a creature name or ID to a generated record pointer.
func findCreature(reference string) (creature *Creature) {
	if creature, _ = Pokedex.ByID(reference); creature != nil {
		return
	}

	creature, _ = Pokedex.ByName(reference)
	return
}

// Resolves a list of creature names or IDs.
func findCreatures(references []string) (creatures []*Creature) {
	for _, reference := range references {
		if creature := findCreature(reference); creature != nil {
			creatures = append(creatures, creature)
		}
	}

	return
}

// Returns an ability's display name when a reference is present.
func abilityName(ability *abilities.Ability) (name string) {
	if ability != nil {
		name = ability.Name
	}

	return
}

// Resolves an ability display name.
func findAbility(reference string) (ability *abilities.Ability) {
	ability, _ = abilities.AbilityDex.ByName(reference)
	return
}

// Returns an item's display name when a reference is present.
func itemName(item *items.Item) (name string) {
	if item != nil {
		name = item.Name
	}

	return
}

// Resolves an item display name.
func findItem(reference string) (item *items.Item) {
	item, _ = items.ItemDex.ByName(reference)
	return
}

// Converts item references to display names.
func itemNames(itemsList []*items.Item) (names []string) {
	for _, item := range itemsList {
		if item != nil {
			names = append(names, item.Name)
		}
	}

	return
}

// Resolves item display names.
func findItems(references []string) (foundItems []*items.Item) {
	for _, reference := range references {
		if item := findItem(reference); item != nil {
			foundItems = append(foundItems, item)
		}
	}

	return
}

// Returns a move's display name when a reference is present.
func moveName(move *moves.Move) (name string) {
	if move != nil {
		name = move.Name
	}

	return
}

// Resolves a move display name.
func findMove(reference string) (move *moves.Move) {
	move, _ = moves.MoveDex.ByName(reference)
	return
}

// Identifies the base form used by number-based lookup.
func isBaseForm(creature *Creature) (baseForm bool) {
	baseForm = creature.Forme == "" || (creature.BaseSpecies != nil && creature.Name == creature.BaseSpecies.Name)
	return
}
