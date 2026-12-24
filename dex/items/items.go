// Package items provides the generated Pokémon Showdown item catalog.
package items

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/z46-dev/zpokemon/dex/moves"
	"github.com/z46-dev/zpokemon/dex/types"
)

// Item contains searchable item metadata and the full serialized source record.
type Item struct {
	ID              string               `json:"id"`
	Number          int                  `json:"number"`
	Name            string               `json:"name"`
	Generation      int                  `json:"generation"`
	IsNonstandard   string               `json:"isNonstandard,omitempty"`
	ShowdownData    json.RawMessage      `json:"showdownData,omitempty"`
	ZMoveType       types.Type           `json:"-"`
	ZMove           *moves.Move          `json:"-"`
	ZMoveFrom       *moves.Move          `json:"-"`
	FlingPower      int                  `json:"-"`
	FlingStatus     moves.Status         `json:"-"`
	FlingVolatile   moves.VolatileStatus `json:"-"`
	CannotBeFling   bool                 `json:"-"`
	CannotBeRemoved bool                 `json:"-"`
	IsBerry         bool                 `json:"-"`
}

// Catalog stores items for iteration and normalized lookup.
type Catalog struct {
	items  []*Item
	byID   map[string]*Item
	byName map[string]*Item
}

// NewCatalog creates an empty item catalog.
func NewCatalog() (catalog *Catalog) {
	catalog = &Catalog{byID: make(map[string]*Item), byName: make(map[string]*Item)}
	return
}

// Add stores an item in the catalog and lookup indexes.
func (catalog *Catalog) Add(item *Item) (err error) {
	if catalog == nil || item == nil || strings.TrimSpace(item.Name) == "" {
		err = fmt.Errorf("catalog and item name must be present")
		return
	}

	var id, name string = normalize(item.ID), normalize(item.Name)
	if id == "" {
		id = name
	}

	if _, exists := catalog.byID[id]; exists {
		err = fmt.Errorf("item ID %q already exists", id)
		return
	}

	if _, exists := catalog.byName[name]; exists {
		err = fmt.Errorf("item name %q already exists", item.Name)
		return
	}

	if catalog.byID == nil {
		catalog.byID = make(map[string]*Item)
	}

	if catalog.byName == nil {
		catalog.byName = make(map[string]*Item)
	}

	catalog.items = append(catalog.items, item)
	catalog.byID[id], catalog.byName[name] = item, item
	return
}

// All returns items in catalog insertion order.
func (catalog *Catalog) All() (items []*Item) {
	if catalog != nil {
		items = append([]*Item(nil), catalog.items...)
	}

	return
}

// ByID finds an item by its Showdown ID.
func (catalog *Catalog) ByID(id string) (item *Item, found bool) {
	if catalog != nil {
		item, found = catalog.byID[normalize(id)]
	}

	return
}

// ByName finds an item by display name.
func (catalog *Catalog) ByName(name string) (item *Item, found bool) {
	if catalog != nil {
		item, found = catalog.byName[normalize(name)]
	}

	return
}

// Creates a catalog for generated item data.
func newCatalog(items ...*Item) (catalog *Catalog) {
	catalog = NewCatalog()
	for _, item := range items {
		var err error
		if err = catalog.Add(item); err != nil {
			panic(err)
		}
	}

	return
}

// Normalizes identifiers and display names for case-insensitive lookup.
func normalize(value string) (normalized string) {
	normalized = strings.ToLower(strings.TrimSpace(value))
	return
}
