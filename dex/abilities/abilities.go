// Package abilities provides Pokémon Showdown's full ability catalog.
package abilities

import (
	"fmt"
	"strings"
)

type (
	// Ability contains typed ability metadata used by the library.
	Ability struct {
		ID            string  `json:"id"`
		Number        int     `json:"number"`
		Name          string  `json:"name"`
		Rating        float64 `json:"rating"`
		IsNonstandard string  `json:"isNonstandard,omitempty"`
		Flags         Flags   `json:"flags"`
	}

	// Catalog stores abilities with indexes for iteration and lookup.
	Catalog struct {
		abilities []*Ability
		byNumber  map[int][]*Ability
		byID      map[string]*Ability
		byName    map[string]*Ability
	}
)

// Flags is the bitset of an ability's generated interaction properties.
type Flags uint16

// Has reports whether all requested properties are set.
func (flags Flags) Has(requested Flags) (has bool) {
	has = flags&requested == requested
	return
}

// NewCatalog creates an empty ability catalog.
func NewCatalog() (catalog *Catalog) {
	catalog = &Catalog{
		byNumber: make(map[int][]*Ability),
		byID:     make(map[string]*Ability),
		byName:   make(map[string]*Ability),
	}

	return
}

// Add stores an ability pointer in the catalog and both indexes.
func (catalog *Catalog) Add(ability *Ability) (err error) {
	if catalog == nil {
		err = fmt.Errorf("cannot add an ability to a nil catalog")
		return
	}

	if ability == nil {
		err = fmt.Errorf("cannot add a nil ability")
		return
	}

	if strings.TrimSpace(ability.Name) == "" {
		err = fmt.Errorf("ability must have a name")
		return
	}

	var (
		id     string = strings.ToLower(strings.TrimSpace(ability.ID))
		name   string = normalizeName(ability.Name)
		exists bool
	)

	if id == "" {
		id = name
	}

	if _, exists = catalog.byID[id]; exists {
		err = fmt.Errorf("ability ID %q already exists", id)
		return
	}

	if _, exists = catalog.byName[name]; exists {
		err = fmt.Errorf("ability name %q already exists", ability.Name)
		return
	}

	if catalog.byNumber == nil {
		catalog.byNumber = make(map[int][]*Ability)
	}

	if catalog.byID == nil {
		catalog.byID = make(map[string]*Ability)
	}

	if catalog.byName == nil {
		catalog.byName = make(map[string]*Ability)
	}

	catalog.abilities = append(catalog.abilities, ability)
	catalog.byNumber[ability.Number] = append(catalog.byNumber[ability.Number], ability)
	catalog.byID[id] = ability
	catalog.byName[name] = ability
	return
}

// ByID finds an ability by its Showdown ID.
func (catalog *Catalog) ByID(id string) (ability *Ability, found bool) {
	if catalog == nil {
		return
	}

	ability, found = catalog.byID[strings.ToLower(strings.TrimSpace(id))]
	return
}

// All returns the catalog's abilities in insertion order.
func (catalog *Catalog) All() (abilities []*Ability) {
	abilities = append([]*Ability(nil), catalog.abilities...)
	return
}

// ByName finds an ability by name, ignoring surrounding whitespace and case.
func (catalog *Catalog) ByName(name string) (ability *Ability, found bool) {
	if catalog == nil {
		return
	}

	ability, found = catalog.byName[normalizeName(name)]
	return
}

// ByNumber finds an ability by its catalog number.
func (catalog *Catalog) ByNumber(number int) (ability *Ability, found bool) {
	if catalog == nil {
		return
	}

	if abilities := catalog.byNumber[number]; len(abilities) > 0 {
		ability, found = abilities[0], true
	}

	return
}

// ByNumbers returns all abilities sharing a Showdown catalog number.
func (catalog *Catalog) ByNumbers(number int) (abilities []*Ability) {
	if catalog != nil {
		abilities = append([]*Ability(nil), catalog.byNumber[number]...)
	}

	return
}

// GetByID finds an ability in the generated dex and returns nil when it is unknown.
func GetByID(id string) (entry *Ability) {
	entry, _ = AbilityDex.ByID(id)
	return
}

// GetByName finds an ability in the generated dex and returns nil when it is unknown.
func GetByName(name string) (entry *Ability) {
	entry, _ = AbilityDex.ByName(name)
	return
}

// GetByNumber finds the first ability with a Showdown catalog number.
func GetByNumber(number int) (entry *Ability) {
	entry, _ = AbilityDex.ByNumber(number)
	return
}

// GetAllByNumber finds every ability sharing a Showdown catalog number.
func GetAllByNumber(number int) (entries []*Ability) {
	entries = AbilityDex.ByNumbers(number)
	return
}

// Creates a catalog for the checked-in generated ability data.
func newCatalog(abilities ...*Ability) (catalog *Catalog) {
	catalog = NewCatalog()
	for _, ability := range abilities {
		var err error
		if err = catalog.Add(ability); err != nil {
			panic(err)
		}
	}

	return
}

// Normalizes lookup names without changing the display name stored on an ability.
func normalizeName(name string) (normalized string) {
	normalized = strings.ToLower(strings.TrimSpace(name))
	return
}
