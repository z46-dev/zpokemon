// Package learnsets provides generated species move-learning data.
package learnsets

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/z46-dev/zpokemon/dex/creatures"
	"github.com/z46-dev/zpokemon/dex/moves"
)

type (
	// Learnset contains a species' move sources and additional Showdown metadata.
	Learnset struct {
		Species      *creatures.Creature `json:"species"`
		Moves        []LearnedMove       `json:"moves"`
		ShowdownData json.RawMessage     `json:"showdownData,omitempty"`
	}

	// Catalog stores species learnsets for iteration and lookup.
	Catalog struct {
		entries []*Learnset
		byID    map[string]*Learnset
	}

	// LearnedMove connects a move directly to its acquisition sources.
	LearnedMove struct {
		Move    *moves.Move `json:"move"`
		Sources []string    `json:"sources"`
	}
)

// NewCatalog creates an empty learnset catalog.
func NewCatalog() (catalog *Catalog) {
	catalog = &Catalog{byID: make(map[string]*Learnset)}
	return
}

// Add stores a species learnset in the catalog.
func (catalog *Catalog) Add(learnset *Learnset) (err error) {
	if catalog == nil || learnset == nil || learnset.Species == nil || strings.TrimSpace(learnset.Species.ID) == "" {
		err = fmt.Errorf("catalog and species reference must be present")
		return
	}

	var id string = normalize(learnset.Species.ID)
	if _, exists := catalog.byID[id]; exists {
		err = fmt.Errorf("learnset ID %q already exists", id)
		return
	}

	if catalog.byID == nil {
		catalog.byID = make(map[string]*Learnset)
	}

	catalog.entries = append(catalog.entries, learnset)
	catalog.byID[id] = learnset
	return
}

// All returns learnsets in catalog insertion order.
func (catalog *Catalog) All() (entries []*Learnset) {
	if catalog != nil {
		entries = append([]*Learnset(nil), catalog.entries...)
	}

	return
}

// BySpecies finds a learnset using its creature pointer.
func (catalog *Catalog) BySpecies(species *creatures.Creature) (learnset *Learnset, found bool) {
	if catalog != nil && species != nil {
		learnset, found = catalog.byID[normalize(species.ID)]
	}

	return
}

// CanLearn reports whether the species' learnset contains a move ID.
func (learnset *Learnset) CanLearn(move *moves.Move) (canLearn bool) {
	if learnset != nil {
		for _, learnedMove := range learnset.Moves {
			if learnedMove.Move == move {
				canLearn = true
				return
			}
		}
	}

	return
}

// Creates a catalog for generated learnset data.
func newCatalog(entries ...*Learnset) (catalog *Catalog) {
	catalog = NewCatalog()
	for _, entry := range entries {
		var err error
		if err = catalog.Add(entry); err != nil {
			panic(err)
		}
	}

	return
}

// Normalizes identifiers for case-insensitive lookup.
func normalize(value string) (normalized string) {
	normalized = strings.ToLower(strings.TrimSpace(value))
	return
}
