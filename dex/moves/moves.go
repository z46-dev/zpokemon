// Package moves provides the full Showdown move catalog and generated battle constants.
package moves

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/z46-dev/zpokemon/dex/types"
)

type (
	// Category classifies a move as physical, special, or status.
	Category string

	// Target describes which battle entities a move may target.
	Target string

	// Move contains commonly used battle data and the complete Showdown source record.
	Move struct {
		ID            string          `json:"id"`
		Number        int             `json:"number"`
		Name          string          `json:"name"`
		Type          types.Type      `json:"type"`
		Category      Category        `json:"category"`
		BasePower     int             `json:"basePower"`
		Accuracy      int             `json:"accuracy"`
		AlwaysHits    bool            `json:"alwaysHits,omitempty"`
		PP            int             `json:"pp"`
		Priority      int             `json:"priority"`
		Target        Target          `json:"target"`
		Flags         Flags           `json:"flags"`
		IsNonstandard string          `json:"isNonstandard,omitempty"`
		ShowdownData  json.RawMessage `json:"showdownData,omitempty"`
	}

	// Catalog stores moves with indexes for iteration and lookup.
	Catalog struct {
		moves  []*Move
		byID   map[string]*Move
		byName map[string]*Move
	}

	// Flags is the bitset of a move's generated interaction properties.
	Flags uint64
)

// Has reports whether all requested properties are set.
func (flags Flags) Has(requested Flags) (has bool) {
	has = flags&requested == requested
	return
}

// NewCatalog creates an empty move catalog.
func NewCatalog() (catalog *Catalog) {
	catalog = &Catalog{
		byID:   make(map[string]*Move),
		byName: make(map[string]*Move),
	}

	return
}

// Add stores a move pointer in the catalog and both indexes.
func (catalog *Catalog) Add(move *Move) (err error) {
	if catalog == nil {
		err = fmt.Errorf("cannot add a move to a nil catalog")
		return
	}

	if move == nil || strings.TrimSpace(move.Name) == "" || !move.Type.IsValid() {
		err = fmt.Errorf("move must have a name and valid type")
		return
	}

	var (
		id   string = strings.ToLower(strings.TrimSpace(move.ID))
		name string = normalizeName(move.Name)
	)

	if id == "" {
		id = name
	}

	if _, exists := catalog.byID[id]; exists {
		err = fmt.Errorf("move ID %q already exists", id)
		return
	}

	if _, exists := catalog.byName[name]; exists {
		err = fmt.Errorf("move name %q already exists", move.Name)
		return
	}

	if catalog.byID == nil {
		catalog.byID = make(map[string]*Move)
	}

	if catalog.byName == nil {
		catalog.byName = make(map[string]*Move)
	}

	catalog.moves = append(catalog.moves, move)
	catalog.byID[id] = move
	catalog.byName[name] = move
	return
}

// All returns the catalog's moves in insertion order.
func (catalog *Catalog) All() (moves []*Move) {
	moves = append([]*Move(nil), catalog.moves...)
	return
}

// ByID finds a move by its Showdown ID.
func (catalog *Catalog) ByID(id string) (move *Move, found bool) {
	if catalog == nil {
		return
	}

	move, found = catalog.byID[strings.ToLower(strings.TrimSpace(id))]
	return
}

// ByName finds a move by name, ignoring surrounding whitespace and case.
func (catalog *Catalog) ByName(name string) (move *Move, found bool) {
	if catalog == nil {
		return
	}

	move, found = catalog.byName[normalizeName(name)]
	return
}

// Creates a catalog for the checked-in generated move data.
func newCatalog(moves ...*Move) (catalog *Catalog) {
	catalog = NewCatalog()
	for _, move := range moves {
		var err error
		if err = catalog.Add(move); err != nil {
			panic(err)
		}
	}

	return
}

// Normalizes move names without changing their display form.
func normalizeName(name string) (normalized string) {
	normalized = strings.ToLower(strings.TrimSpace(name))
	return
}
