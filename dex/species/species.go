// Package species provides static data, iteration, and lookups for Pokémon species.
//
// Iterate over the built-in catalog with SpeciesDex.All, or create a separate
// catalog with NewCatalog and add species to it.
package species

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
	// Type aliases dex.Type for convenience when working with species records.
	Type = types.Type

	// BaseStats contains a species' six base stats.
	BaseStats struct {
		HP             int `json:"hp"`
		Attack         int `json:"attack"`
		Defense        int `json:"defense"`
		SpecialAttack  int `json:"specialAttack"`
		SpecialDefense int `json:"specialDefense"`
		Speed          int `json:"speed"`
	}

	// AbilitySlots contains the abilities assigned to a species by Showdown.
	AbilitySlots struct {
		Primary   *abilities.Ability `json:"primary,omitempty"`
		Secondary *abilities.Ability `json:"secondary,omitempty"`
		Hidden    *abilities.Ability `json:"hidden,omitempty"`
		Special   *abilities.Ability `json:"special,omitempty"`
	}

	// GenderRatio stores the fraction of female and male individuals of a species.
	GenderRatio struct {
		Female float64 `json:"female"`
		Male   float64 `json:"male"`
	}

	// Species contains the battle-relevant data currently tracked for a species.
	Species struct {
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
		BaseSpecies      *Species           `json:"-"`
		Forme            string             `json:"forme,omitempty"`
		BaseForme        string             `json:"baseForme,omitempty"`
		OtherFormes      []*Species         `json:"-"`
		FormeOrder       []*Species         `json:"-"`
		CosmeticFormes   []*Species         `json:"-"`
		Prevo            *Species           `json:"-"`
		Evos             []*Species         `json:"-"`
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
		ChangesFrom      *Species           `json:"-"`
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
	}

	// Catalog stores species with indexes for iteration and lookup.
	Catalog struct {
		species  []*Species
		byNumber map[int]*Species
		byID     map[string]*Species
		byName   map[string]*Species
	}
)

type speciesRecord Species

// MarshalJSON writes direct references as their stable Showdown names and IDs.
func (species *Species) MarshalJSON() (data []byte, err error) {
	type encodedSpecies struct {
		*speciesRecord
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
	if species == nil {
		err = fmt.Errorf("cannot marshal a nil species")
		return
	}
	data, err = json.Marshal(encodedSpecies{
		speciesRecord:   (*speciesRecord)(species),
		Abilities:       abilityNames(species.Abilities),
		BaseSpecies:     speciesName(species.BaseSpecies),
		OtherFormes:     speciesNames(species.OtherFormes),
		FormeOrder:      speciesNames(species.FormeOrder),
		CosmeticFormes:  speciesNames(species.CosmeticFormes),
		Prevo:           speciesID(species.Prevo),
		Evos:            speciesIDs(species.Evos),
		EvoItem:         itemName(species.EvoItem),
		EvoMove:         moveName(species.EvoMove),
		RequiredItem:    itemName(species.RequiredItem),
		RequiredItems:   itemNames(species.RequiredItems),
		RequiredAbility: abilityName(species.RequiredAbility),
		RequiredMove:    moveName(species.RequiredMove),
		ChangesFrom:     speciesName(species.ChangesFrom),
	})
	return
}

// UnmarshalJSON resolves serialized relationships to generated catalog pointers.
func (species *Species) UnmarshalJSON(data []byte) (err error) {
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
		record speciesRecord
		refs   relationships
	)

	if err = json.Unmarshal(data, &record); err != nil {
		return
	}

	if err = json.Unmarshal(data, &refs); err != nil {
		return
	}

	*species = Species(record)
	species.Abilities = resolveAbilitySlots(refs.Abilities)
	species.BaseSpecies = findSpecies(refs.BaseSpecies)
	species.OtherFormes = findSpeciesList(refs.OtherFormes)
	species.FormeOrder = findSpeciesList(refs.FormeOrder)
	species.CosmeticFormes = findSpeciesList(refs.CosmeticFormes)
	species.Prevo = findSpecies(refs.Prevo)
	species.Evos = findSpeciesList(refs.Evos)
	species.EvoItem = findItem(refs.EvoItem)
	species.EvoMove = findMove(refs.EvoMove)
	species.RequiredItem = findItem(refs.RequiredItem)
	species.RequiredItems = findItems(refs.RequiredItems)
	species.RequiredAbility = findAbility(refs.RequiredAbility)
	species.RequiredMove = findMove(refs.RequiredMove)
	species.ChangesFrom = findSpecies(refs.ChangesFrom)
	return
}

// NewCatalog creates an empty species catalog.
func NewCatalog() (catalog *Catalog) {
	catalog = &Catalog{
		byNumber: make(map[int]*Species),
		byID:     make(map[string]*Species),
		byName:   make(map[string]*Species),
	}

	return
}

// Add stores a species pointer in the catalog and both indexes.
func (catalog *Catalog) Add(species *Species) (err error) {
	if catalog == nil {
		err = fmt.Errorf("cannot add a species to a nil catalog")
		return
	}

	if species == nil {
		err = fmt.Errorf("cannot add a nil species")
		return
	}

	if strings.TrimSpace(species.Name) == "" {
		err = fmt.Errorf("species must have a name")
		return
	}

	var (
		id     string = species.ID
		name   string = normalizeName(species.Name)
		exists bool
	)

	if id == "" {
		id = name
	}

	if _, exists = catalog.byID[id]; exists {
		err = fmt.Errorf("species ID %q already exists", id)
		return
	}

	if _, exists = catalog.byName[name]; exists {
		err = fmt.Errorf("species name %q already exists", species.Name)
		return
	}

	if isBaseForm(species) && species.Number > 0 {
		if _, exists = catalog.byNumber[species.Number]; exists {
			err = fmt.Errorf("base species number %d already exists", species.Number)
			return
		}
	}

	if catalog.byNumber == nil {
		catalog.byNumber = make(map[int]*Species)
	}

	if catalog.byID == nil {
		catalog.byID = make(map[string]*Species)
	}

	if catalog.byName == nil {
		catalog.byName = make(map[string]*Species)
	}

	catalog.species = append(catalog.species, species)
	if isBaseForm(species) && species.Number > 0 {
		catalog.byNumber[species.Number] = species
	}

	catalog.byID[id] = species
	catalog.byName[name] = species
	return
}

// ByID finds a species by its Showdown ID.
func (catalog *Catalog) ByID(id string) (species *Species, found bool) {
	if catalog == nil {
		return
	}

	species, found = catalog.byID[normalizeName(id)]
	return
}

// FormsByNumber returns all base and alternate forms with a National Pokédex number.
func (catalog *Catalog) FormsByNumber(number int) (species []*Species) {
	for _, entry := range catalog.species {
		if entry.Number == number {
			species = append(species, entry)
		}
	}

	return
}

// All returns the catalog's species in insertion order.
func (catalog *Catalog) All() (species []*Species) {
	species = append([]*Species(nil), catalog.species...)
	return
}

// ByName finds a species by its name, ignoring surrounding whitespace and case.
func (catalog *Catalog) ByName(name string) (species *Species, found bool) {
	if catalog == nil {
		return
	}

	species, found = catalog.byName[normalizeName(name)]
	return
}

// ByNumber finds a species by its National Pokédex number.
func (catalog *Catalog) ByNumber(number int) (species *Species, found bool) {
	if catalog == nil {
		return
	}

	species, found = catalog.byNumber[number]
	return
}

// GetByID finds a species in the generated dex and returns nil when it is unknown.
func GetByID(id string) (entry *Species) {
	entry, _ = SpeciesDex.ByID(id)
	return
}

// GetByName finds a species in the generated dex and returns nil when it is unknown.
func GetByName(name string) (entry *Species) {
	entry, _ = SpeciesDex.ByName(name)
	return
}

// GetByNumber finds the base species for a National Pokédex number.
func GetByNumber(number int) (entry *Species) {
	entry, _ = SpeciesDex.ByNumber(number)
	return
}

// Creates a catalog for the checked-in generated species data.
func newCatalog(species ...*Species) (catalog *Catalog) {
	catalog = NewCatalog()
	for _, species := range species {
		var err error
		if err = catalog.Add(species); err != nil {
			panic(err)
		}
	}

	return
}

// Normalizes lookup names without changing the display name stored on a species.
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

// Returns a species' stable display name when a reference is present.
func speciesName(species *Species) (name string) {
	if species != nil {
		name = species.Name
	}

	return
}

// Returns a species' stable Showdown ID when a reference is present.
func speciesID(species *Species) (id string) {
	if species != nil {
		id = species.ID
	}

	return
}

// Converts species references to display names.
func speciesNames(species []*Species) (names []string) {
	for _, species := range species {
		if species != nil {
			names = append(names, species.Name)
		}
	}

	return
}

// Converts species references to Showdown IDs.
func speciesIDs(species []*Species) (ids []string) {
	for _, species := range species {
		if species != nil {
			ids = append(ids, species.ID)
		}
	}

	return
}

// Resolves a species name or ID to a generated record pointer.
func findSpecies(reference string) (species *Species) {
	if species, _ = SpeciesDex.ByID(reference); species != nil {
		return
	}

	species, _ = SpeciesDex.ByName(reference)
	return
}

// Resolves a list of species names or IDs.
func findSpeciesList(references []string) (species []*Species) {
	for _, reference := range references {
		if entry := findSpecies(reference); entry != nil {
			species = append(species, entry)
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
func isBaseForm(species *Species) (baseForm bool) {
	baseForm = species.Forme == "" || (species.BaseSpecies != nil && species.Name == species.BaseSpecies.Name)
	return
}
